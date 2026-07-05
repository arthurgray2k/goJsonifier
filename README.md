# goJsonifier

goJsonifier is a fast, robust, and idiomatic Go project that serves as a reusable Go library and a command-line application for JSON manipulation.

It is designed with streaming and memory efficiency in mind, capable of gracefully handling very large files without pulling the entire dataset into memory.

## Features

- **Pretty Print**: Formats JSON nicely with configurable indentation.
- **Minify**: Compresses JSON by removing all unnecessary whitespace.
- **Validate**: Streams and verifies JSON structures.
- **Configurable Export**: Export JSON strings directly to compact, tab-indented, or space-indented files.
- **NDJSON Conversions**: Translate standard JSON arrays to Newline-Delimited JSON (NDJSON) and vice versa.
- **Streams Everywhere**: Relies heavily on `io.Reader` and `io.Writer` under the hood for lightning-fast speeds and minimal memory allocation.

---

## Installation

### Library
```bash
go get github.com/arthurgray2k/goJsonifier
```

### CLI Application
```bash
go install github.com/arthurgray2k/goJsonifier/cmd/gojsonifier@latest
```
*(Requires Go 1.26 or newer)*

---

## CLI Usage

The command-line interface provides simple subcommands that can read from a file, `stdin`, or raw strings using the `--json` flag. Output can be written directly to a file via `-o` or `--output`.

### Pretty Print
```bash
gojsonifier pretty input.json
gojsonifier pretty --json '{"hello":"world"}'
cat data.json | gojsonifier pretty
```

### Minify
```bash
gojsonifier minify input.json
gojsonifier minify data.json --output minified.json
```

### Validate
```bash
gojsonifier validate input.json
```

### Export
```bash
gojsonifier export input.json --indent 4
gojsonifier export input.json --tabs
gojsonifier export input.json --compact
```

### NDJSON
Convert a standard JSON array into NDJSON:
```bash
gojsonifier ndjson users.json
```

Convert NDJSON back into a JSON array:
```bash
gojsonifier from-ndjson users.ndjson
```

---

## Library Usage

goJsonifier's core logic is cleanly separated in the `pkg/jsonifier` package.

```go
package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/arthurgray2k/goJsonifier/pkg/jsonifier"
)

func main() {
	// Use default options
	j := jsonifier.New()

	// Or use custom options
	opts := jsonifier.Options{
		Indent:     4,
		UseTabs:    false,
		Compact:    false,
	}
	customJ := jsonifier.NewWithOptions(opts)

	data := []byte(`{"message":"hello world"}`)

	// 1. Minify
	compact, err := j.Minify(data)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(compact)) // {"message":"hello world"}

	// 2. Validate
	if err := j.Validate(data); err != nil {
		log.Fatal("Invalid JSON")
	}

	// 3. Streams (Preferred for large files)
	// j.PrettyStream(reader, writer)
	// j.ToNDJSONStream(reader, writer)
}
```

---

## Architecture

This repository strictly separates concerns:

- `cmd/gojsonifier/`: Contains the main entry point for the CLI.
- `internal/cli/`: Implements the Cobra commands and manages configuration flags.
- `internal/formatter/`: Core streaming state-machines for Minifying and Pretty-printing JSON.
- `internal/ndjson/`: Enforces strict Newline-Delimited JSON validation and conversions.
- `internal/validator/`: Streams tokens via `json.Decoder` for memory-safe validation.
- `internal/fileio/`: Helper functions for CLI file I/O operations.
- `pkg/jsonifier/`: The public facade. The library does *not* depend on any CLI or third-party packages, only the Go standard library.

---

## Benchmarks

goJsonifier utilizes custom state machines via `bufio` to provide ultra-fast streaming implementations.

```text
goos: windows
goarch: amd64
cpu: 12th Gen Intel(R) Core(TM) i5-1235U

BenchmarkPrettyStream-12        180403      5563 ns/op    8240 B/op    3 allocs/op
BenchmarkMinifyStream-12        162042      8288 ns/op    8240 B/op    3 allocs/op
BenchmarkToNDJSON-12            273570      5142 ns/op    1264 B/op   17 allocs/op
BenchmarkFromNDJSON-12           76712     17312 ns/op   65942 B/op   12 allocs/op
BenchmarkValidate-12            436444      2647 ns/op    1304 B/op   11 allocs/op
```
*(As seen above, stream validation and formatting allocate fewer than 5 times on average)*

---

## Contributing

1. Fork the project.
2. Create your feature branch (`git checkout -b feature/amazing-feature`).
3. Commit your changes (`git commit -m 'Add amazing feature'`).
4. Ensure tests and benchmarks pass (`go test -bench=. ./...`).
5. Push to the branch (`git push origin feature/amazing-feature`).
6. Open a pull request.
