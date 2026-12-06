package token

type Type int

const (
	Opaque Type = iota
	NumberLiteral
	StringLiteral
	Word
	NonWord
	EndOfFile
	EndOfStream
	Unknown
)

func (t Type) String() string {
	switch t {
	case Opaque:
		return "opaque"
	case NumberLiteral:
		return "numberLiteral"
	case StringLiteral:
		return "stringLiteral"
	case Word:
		return "word"
	case NonWord:
		return "nonWord"
	case EndOfFile:
		return "endOfFile"
	case EndOfStream:
		return "endOfStream"
	case Unknown:
		return "unknown"
	default:
		return ""
	}
}

type Source struct {
	FileName string
	Line     int
	Column   int
}

type Token struct {
	Content string
	Length  int
	Type    Type
	Source  Source
}

func (t Token) IsTypename() bool {
	switch t.Content {
	case "bool", "num", "string":
		return true
	default:
		return false
	}
}
