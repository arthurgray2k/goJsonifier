package fileio

import (
	"errors"
	"io"
	"os"
	"strings"
)

// InputSource resolves the input based on arguments and the --json flag.
// It supports reading from a file path, raw string, or stdin.
func InputSource(args []string, jsonFlag string) (io.ReadCloser, error) {
	if jsonFlag != "" {
		return io.NopCloser(strings.NewReader(jsonFlag)), nil
	}
	if len(args) > 0 && args[0] != "-" {
		file, err := os.Open(args[0])
		if err != nil {
			return nil, err
		}
		return file, nil
	}

	// Check if stdin has data
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return nil, errors.New("no input provided: specify a file, use stdin via pipe, or use the --json flag")
	}
	return os.Stdin, nil
}

// OutputDestination resolves the output destination to a file or stdout.
func OutputDestination(outFile string) (io.WriteCloser, error) {
	if outFile != "" {
		file, err := os.Create(outFile)
		if err != nil {
			return nil, err
		}
		return file, nil
	}
	return os.Stdout, nil
}
