package cli

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func executeCommandCaptureStdout(args ...string) (string, error) {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	rootCmd.SetArgs(args)

	// Reset persistent flags manually
	jsonInput = ""
	outFile = ""
	indentOpt = 2
	tabsOpt = false
	compactOpt = false

	err := rootCmd.Execute()

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	io.Copy(&buf, r)
	return buf.String(), err
}

func TestCommands(t *testing.T) {
	t.Run("pretty", func(t *testing.T) {
		out, err := executeCommandCaptureStdout("pretty", "--json", `{"a":1}`)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if out != "{\n  \"a\": 1\n}" {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("minify", func(t *testing.T) {
		out, err := executeCommandCaptureStdout("minify", "--json", `{ "a" : 1 }`)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if out != `{"a":1}` {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("validate", func(t *testing.T) {
		out, err := executeCommandCaptureStdout("validate", "--json", `{"a":1}`)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if out != "JSON is valid\n" {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("export compact", func(t *testing.T) {
		out, err := executeCommandCaptureStdout("export", "--compact", "--json", `{ "a" : 1 }`)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if out != `{"a":1}` {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("ndjson", func(t *testing.T) {
		out, err := executeCommandCaptureStdout("ndjson", "--json", `[{"a":1}]`)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if out != "{\"a\":1}\n" {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("from-ndjson", func(t *testing.T) {
		out, err := executeCommandCaptureStdout("from-ndjson", "--json", "{\"a\":1}\n")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if out != "[\n{\"a\":1}\n]\n" {
			t.Errorf("unexpected output: %q", out)
		}
	})

	t.Run("version", func(t *testing.T) {
		out, err := executeCommandCaptureStdout("version")
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if out != "goJsonifier v0.1.0\n" {
			t.Errorf("unexpected output: %q", out)
		}
	})
}
