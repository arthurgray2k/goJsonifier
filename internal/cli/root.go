package cli

import (
	"github.com/spf13/cobra"
)

var (
	jsonInput string
	outFile   string
)

var rootCmd = &cobra.Command{
	Use:   "gojsonifier",
	Short: "goJsonifier is a fast JSON manipulation utility",
	Long:  `A fast JSON utility capable of pretty-printing, minifying, validating, and converting between JSON and NDJSON.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&jsonInput, "json", "", "Raw JSON string input")
	rootCmd.PersistentFlags().StringVarP(&outFile, "output", "o", "", "Output file path (default is stdout)")
}
