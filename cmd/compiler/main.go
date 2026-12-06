package main

import (
	"fmt"
	"os"

	"github.com/ma7t3/omscc-go/internal/lexer"
	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:     "omscc [path]",
		Short:   "<TODO: omscc description>",
		Version: "0.1.0-alpha",
		Args:    cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			filePath := "omscc.conf"
			if len(args) > 0 {
				filePath = args[0]
			}
			fmt.Printf("Compiling from: %s\n", filePath)
			res := lexer.Tokenize(filePath)

			for _, iss := range res.Issues {
				fmt.Printf("[%s:%d:%d] %s\n", iss.Source.FileName, iss.Source.Line, iss.Source.Column, iss.Message)
			}

			if res.HasErrors() {
				os.Exit(1)
			}

			for _, tok := range res.Tokens {
				fmt.Printf("%-14s %q (Zeile %d, Spalte %d)\n", tok.Type, tok.Content, tok.Source.Line, tok.Source.Column)
			}
		},
	}

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
