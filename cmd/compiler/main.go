package main

import (
	"fmt"
	"os"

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
		},
	}

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
