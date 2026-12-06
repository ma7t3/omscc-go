package lexer

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ma7t3/omscc-go/internal/token"
)

type Severity int

const (
	SeverityWarning Severity = iota
	SeverityError
)

func (s Severity) String() string {
	if s == SeverityError {
		return "error"
	}
	return "warning"
}

type Issue struct {
	Severity Severity
	Message  string
	Source   token.Source
	Length   int
}

func (i Issue) String() string {
	if i.Source.Line > 0 {
		return fmt.Sprintf("%s:%d:%d: %s: %s", i.Source.FileName, i.Source.Line, i.Source.Column, i.Severity, i.Message)
	}
	return fmt.Sprintf("%s: %s: %s", i.Source.FileName, i.Severity, i.Message)
}

type Result struct {
	Tokens []token.Token
	Issues []Issue
}

func (r Result) HasErrors() bool {
	for _, iss := range r.Issues {
		if iss.Severity == SeverityError {
			return true
		}
	}
	return false
}

func (r Result) Contents() []string {
	out := make([]string, len(r.Tokens))
	for i, tok := range r.Tokens {
		out[i] = tok.Content
	}
	return out
}

type tokenRule struct {
	tokenType token.Type
	regex     *regexp.Regexp
}

var rules = []tokenRule{
	{token.Opaque, regexp.MustCompile(`^\s+|^//[^\n]*|^/\*[\s\S]*?\*/`)},
	{token.NumberLiteral, regexp.MustCompile(`^[0-9]+`)},
	{token.StringLiteral, regexp.MustCompile(`^"(?:\\.|[^"\\])*"`)},
	{token.Word, regexp.MustCompile(`^[_A-Za-z]+[_A-Za-z0-9]*`)},
	{token.NonWord, regexp.MustCompile(`^(==|<=|>=|\|\||&&|\+=|-=|\*=|/=|\+\+|--|[.=+\-*/%!<>{}();,:])`)},
}

type includeParseState int

const (
	incNone includeParseState = iota
	incExpectPath
	incExpectSemicolon
)

type context struct {
	filePath string
	content  string
	line     int
	column   int
}

type state struct {
	includedFiles map[string]bool
	issues        []Issue
}

func Tokenize(entryFile string) Result {
	s := &state{
		includedFiles: make(map[string]bool),
	}

	tokens, ok := s.tokenizeFile(entryFile)
	if ok {
		var endSrc token.Source
		if len(tokens) > 0 {
			endSrc = tokens[len(tokens)-1].Source
		}
		tokens = append(tokens, token.Token{
			Content: "EndOfStream",
			Length:  0,
			Type:    token.EndOfStream,
			Source:  endSrc,
		})
	}

	return Result{
		Tokens: tokens,
		Issues: s.issues,
	}
}

func (s *state) addError(msg string, src token.Source, length int) {
	s.issues = append(s.issues, Issue{
		Severity: SeverityError,
		Message:  msg,
		Source:   src,
		Length:   length,
	})
}

func (s *state) addWarning(msg string, src token.Source, length int) {
	s.issues = append(s.issues, Issue{
		Severity: SeverityWarning,
		Message:  msg,
		Source:   src,
		Length:   length,
	})
}

func (s *state) tokenizeFile(filePath string) ([]token.Token, bool) {
	cleanPath, err := filepath.Abs(filePath)
	if err != nil {
		cleanPath = filepath.Clean(filePath)
	}
	s.includedFiles[cleanPath] = true

	rawBytes, err := os.ReadFile(cleanPath)
	if err != nil {
		s.addError(
			fmt.Sprintf("couldn't read source file: %v", err),
			token.Source{FileName: cleanPath},
			0,
		)
		return nil, false
	}

	ctx := context{
		filePath: cleanPath,
		content:  string(rawBytes),
		line:     1,
		column:   1,
	}

	var list []token.Token
	includeSection := true
	incState := incNone
	var includeFilePath string

	for len(ctx.content) > 0 {
		matchedRule, match := matchNextRule(ctx.content)
		if match == "" {
			s.reportUnmatched(ctx)
			return nil, false
		}

		newCtx := ctx
		tok := processToken(match, &newCtx)
		tok.Type = matchedRule.tokenType

		if tok.Type == token.Opaque {
			ctx = newCtx
			continue
		}

		switch incState {
		case incExpectPath:
			if includeSection {
				if tok.Type != token.StringLiteral {
					s.addError(
						fmt.Sprintf("unexpected %q, expected file path string", tok.Content),
						tok.Source,
						tok.Length,
					)
					return nil, false
				}
				extractedPath := tok.Content[1 : len(tok.Content)-1]
				includeFilePath = filepath.Join(filepath.Dir(cleanPath), extractedPath)
			}
			incState = incExpectSemicolon
			ctx = newCtx

		case incExpectSemicolon:
			if includeSection {
				if tok.Content != ";" {
					s.addError(
						fmt.Sprintf("unexpected %q, expected ';'", tok.Content),
						tok.Source,
						tok.Length,
					)
					return nil, false
				}

				absInclude, err := filepath.Abs(includeFilePath)
				if err != nil {
					absInclude = filepath.Clean(includeFilePath)
				}

				if !s.includedFiles[absInclude] {
					importedList, ok := s.tokenizeFile(absInclude)
					if !ok {
						return nil, false
					}
					list = append(list, importedList...)
				}
			}
			incState = incNone
			ctx = newCtx

		case incNone:
			if tok.Content == "include" {
				if !includeSection {
					s.addWarning(
						"unexpected include: includes are only allowed at the top of an omsc source file",
						tok.Source,
						tok.Length,
					)
				}
				incState = incExpectPath
				ctx = newCtx
				continue
			}

			includeSection = false
			list = append(list, tok)
			ctx = newCtx
		}
	}

	if incState != incNone {
		s.addError(
			"incomplete include directive at end of file",
			token.Source{FileName: ctx.filePath, Line: ctx.line, Column: ctx.column},
			0,
		)
		return nil, false
	}

	list = append(list, token.Token{
		Content: "EndOfFile",
		Length:  0,
		Type:    token.EndOfFile,
		Source:  token.Source{FileName: ctx.filePath, Line: ctx.line, Column: ctx.column},
	})

	return list, true
}

func matchNextRule(input string) (tokenRule, string) {
	for _, rule := range rules {
		if match := rule.regex.FindString(input); match != "" {
			return rule, match
		}
	}
	return tokenRule{}, ""
}

func (s *state) reportUnmatched(ctx context) {
	src := token.Source{FileName: ctx.filePath, Line: ctx.line, Column: ctx.column}

	switch {
	case strings.HasPrefix(ctx.content, `"`):
		s.addError("unterminated string literal", src, 1)
	case strings.HasPrefix(ctx.content, "/*"):
		s.addError("unterminated block comment", src, 2)
	default:
		r, _ := utf8.DecodeRuneInString(ctx.content)
		s.addError(fmt.Sprintf("unrecognized character %q", r), src, 1)
	}
}

func processToken(matched string, ctx *context) token.Token {
	tok := token.Token{
		Content: matched,
		Length:  utf8.RuneCountInString(matched),
		Type:    token.Unknown,
		Source: token.Source{
			FileName: ctx.filePath,
			Line:     ctx.line,
			Column:   ctx.column,
		},
	}

	ctx.content = ctx.content[len(matched):]

	lines := strings.Split(matched, "\n")
	ctx.line += len(lines) - 1
	if len(lines) > 1 {
		ctx.column = 1
	}
	ctx.column += utf8.RuneCountInString(lines[len(lines)-1])

	return tok
}
