package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/arthurgray2k/goJsonifier/internal/fileio"
	"github.com/arthurgray2k/goJsonifier/pkg/jsonifier"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(prettyCmd)
	rootCmd.AddCommand(minifyCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(ndjsonCmd)
	rootCmd.AddCommand(fromNdjsonCmd)
	rootCmd.AddCommand(versionCmd)
}

func withIO(cmd *cobra.Command, args []string, runFunc func(j *jsonifier.Jsonifier, r io.Reader, w io.Writer) error) error {
	in, err := fileio.InputSource(args, jsonInput)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := fileio.OutputDestination(outFile)
	if err != nil {
		return err
	}
	if out != os.Stdout {
		defer out.Close()
	}

	j := jsonifier.New()
	return runFunc(j, in, out)
}

var prettyCmd = &cobra.Command{
	Use:   "pretty [file]",
	Short: "Pretty-print JSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		return withIO(cmd, args, func(j *jsonifier.Jsonifier, r io.Reader, w io.Writer) error {
			return j.PrettyStream(r, w)
		})
	},
}

var minifyCmd = &cobra.Command{
	Use:   "minify [file]",
	Short: "Minify JSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		return withIO(cmd, args, func(j *jsonifier.Jsonifier, r io.Reader, w io.Writer) error {
			return j.MinifyStream(r, w)
		})
	},
}

var validateCmd = &cobra.Command{
	Use:   "validate [file]",
	Short: "Validate JSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		return withIO(cmd, args, func(j *jsonifier.Jsonifier, r io.Reader, w io.Writer) error {
			err := j.ValidateStream(r)
			if err != nil {
				return err
			}
			fmt.Fprintln(w, "JSON is valid")
			return nil
		})
	},
}

var (
	indentOpt  int
	tabsOpt    bool
	compactOpt bool
)

func init() {
	exportCmd.Flags().IntVar(&indentOpt, "indent", 2, "Number of spaces for indentation")
	exportCmd.Flags().BoolVar(&tabsOpt, "tabs", false, "Use tabs for indentation")
	exportCmd.Flags().BoolVar(&compactOpt, "compact", false, "Export as compact/minified JSON")
}

var exportCmd = &cobra.Command{
	Use:   "export [file]",
	Short: "Export JSON with configurable formatting",
	RunE: func(cmd *cobra.Command, args []string) error {
		in, err := fileio.InputSource(args, jsonInput)
		if err != nil {
			return err
		}
		defer in.Close()

		out, err := fileio.OutputDestination(outFile)
		if err != nil {
			return err
		}
		if out != os.Stdout {
			defer out.Close()
		}

		opts := jsonifier.Options{
			Indent:  indentOpt,
			UseTabs: tabsOpt,
			Compact: compactOpt,
		}
		j := jsonifier.NewWithOptions(opts)

		if compactOpt {
			return j.MinifyStream(in, out)
		}
		return j.PrettyStream(in, out)
	},
}

var ndjsonCmd = &cobra.Command{
	Use:   "ndjson [file]",
	Short: "Convert JSON array to NDJSON",
	RunE: func(cmd *cobra.Command, args []string) error {
		return withIO(cmd, args, func(j *jsonifier.Jsonifier, r io.Reader, w io.Writer) error {
			return j.ToNDJSONStream(r, w)
		})
	},
}

var fromNdjsonCmd = &cobra.Command{
	Use:   "from-ndjson [file]",
	Short: "Convert NDJSON back to JSON array",
	RunE: func(cmd *cobra.Command, args []string) error {
		return withIO(cmd, args, func(j *jsonifier.Jsonifier, r io.Reader, w io.Writer) error {
			return j.FromNDJSONStream(r, w)
		})
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of goJsonifier",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("goJsonifier v0.1.0")
		return nil
	},
}
