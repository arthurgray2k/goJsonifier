# goJsonifier Usage Guide

This guide covers common workflows, CLI commands, configuration options, and typical use cases for **goJsonifier**.

---

## 1. CLI Commands & Workflows

The `gojsonifier` CLI tool reads from standard input (via pipes), from a file, or from raw JSON passed through the `--json` flag.

### 1.1 Formatting (Pretty Print & Minify)

**Use Case:** You have an unformatted JSON file and you want to format it nicely for reading, or you want to compress it to save space.

**Pretty Print:**
```bash
# Read from a file and print to stdout
gojsonifier pretty data.json

# Read from a string using the --json flag
gojsonifier pretty --json '{"name":"Alice","age":30}'

# Read from standard input (useful for piping curls)
curl -s https://api.github.com/users/octocat | gojsonifier pretty
```

**Minify (Compact):**
```bash
# Minify a file and save the output
gojsonifier minify data.json -o minified.json
```

### 1.2 Validation

**Use Case:** Ensure a JSON file is syntactically correct before processing it further in a pipeline.

```bash
# If valid, prints "JSON is valid". If invalid, exits with an error code and description.
gojsonifier validate data.json
```

### 1.3 Configurable Export

**Use Case:** You need to export a JSON file using a specific indentation style (e.g., 4 spaces or tabs) to match a team's coding standard.

```bash
# Export with 4 spaces of indentation
gojsonifier export data.json --indent 4 -o formatted.json

# Export using Tab characters for indentation
gojsonifier export data.json --tabs -o tabbed.json

# Export as minified/compact JSON
gojsonifier export data.json --compact -o compact.json
```

### 1.4 NDJSON (Newline-Delimited JSON)

**Use Case:** Processing massive datasets where standard JSON arrays are too large to load into memory. NDJSON stores one JSON object per line.

**Convert JSON Array to NDJSON:**
```bash
gojsonifier ndjson array.json -o stream.ndjson
```

**Convert NDJSON to JSON Array:**
```bash
gojsonifier from-ndjson stream.ndjson -o array.json
```

---

## 2. Library Usage

You can seamlessly integrate `goJsonifier` into your Go applications. The library is located at `pkg/jsonifier` and heavily favors the `io.Reader` and `io.Writer` interfaces to handle large files optimally.

### 2.1 Basic Usage

```go
package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/arthurgray2k/goJsonifier/pkg/jsonifier"
)

func main() {
	// Initialize with default settings (2 spaces indent)
	j := jsonifier.New()

	input := []byte(`{"hello": "world"}`)

	// Minify
	minified, err := j.Minify(input)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Minified: %s\n", minified)

	// Validate
	if err := j.Validate(input); err != nil {
		log.Fatal(err)
	}
}
```

### 2.2 Streaming (Optimal for Large Files)

To avoid high memory allocations, use the `*Stream` variants.

```go
package main

import (
	"log"
	"os"

	"github.com/arthurgray2k/goJsonifier/pkg/jsonifier"
)

func main() {
	inFile, err := os.Open("massive_data.json")
	if err != nil {
		log.Fatal(err)
	}
	defer inFile.Close()

	outFile, err := os.Create("massive_data_pretty.json")
	if err != nil {
		log.Fatal(err)
	}
	defer outFile.Close()

	// Initialize the jsonifier
	j := jsonifier.New()

	// Pretty print directly from disk to disk
	if err := j.PrettyStream(inFile, outFile); err != nil {
		log.Fatal(err)
	}
}
```

### 2.3 Custom Configuration Options

You can configure indentation spaces, tab usage, and compact preferences via `jsonifier.Options`.

```go
opts := jsonifier.Options{
	Indent:  4,     // Use 4 spaces for indentation
	UseTabs: false, // If true, overrides Indent and uses '\t'
	Compact: false,
}

j := jsonifier.NewWithOptions(opts)
```
