package ndjson

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// ToNDJSON converts a JSON array into Newline-Delimited JSON (NDJSON).
func ToNDJSON(r io.Reader, w io.Writer) error {
	dec := json.NewDecoder(r)

	// Verify the start of the array
	t, err := dec.Token()
	if err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}

	if delim, ok := t.(json.Delim); !ok || delim != '[' {
		return errors.New("expected JSON array at the root")
	}

	var raw json.RawMessage
	var compactBuf bytes.Buffer

	for dec.More() {
		if err := dec.Decode(&raw); err != nil {
			return fmt.Errorf("failed to decode array element: %w", err)
		}

		// Ensure the element is minified (NDJSON elements must be on one line)
		compactBuf.Reset()
		if err := json.Compact(&compactBuf, raw); err != nil {
			return fmt.Errorf("failed to minify element: %w", err)
		}

		if _, err := w.Write(compactBuf.Bytes()); err != nil {
			return err
		}
		if _, err := w.Write([]byte{'\n'}); err != nil {
			return err
		}
	}

	// Verify the end of the array
	t, err = dec.Token()
	if err != nil {
		return fmt.Errorf("invalid JSON at array end: %w", err)
	}
	if delim, ok := t.(json.Delim); !ok || delim != ']' {
		return errors.New("expected end of JSON array")
	}

	return nil
}

// FromNDJSON converts Newline-Delimited JSON (NDJSON) into a JSON array.
func FromNDJSON(r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024*10) // 10MB max line length

	if _, err := w.Write([]byte("[\n")); err != nil {
		return err
	}

	first := true
	var compactBuf bytes.Buffer

	for scanner.Scan() {
		line := scanner.Bytes()
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			continue
		}

		if !first {
			if _, err := w.Write([]byte(",\n")); err != nil {
				return err
			}
		}
		first = false

		compactBuf.Reset()
		if err := json.Compact(&compactBuf, trimmed); err != nil {
			return fmt.Errorf("malformed NDJSON line: %w", err)
		}

		if _, err := w.Write(compactBuf.Bytes()); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read NDJSON: %w", err)
	}

	if _, err := w.Write([]byte("\n]\n")); err != nil {
		return err
	}

	return nil
}

// Validate checks if the input is valid NDJSON.
func Validate(r io.Reader) error {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024*10) // 10MB max line length

	lineNum := 1
	hasContent := false
	for scanner.Scan() {
		line := scanner.Bytes()
		trimmed := bytes.TrimSpace(line)
		if len(trimmed) == 0 {
			lineNum++
			continue
		}

		hasContent = true
		if !json.Valid(trimmed) {
			return fmt.Errorf("invalid NDJSON at line %d", lineNum)
		}
		lineNum++
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to read NDJSON: %w", err)
	}

	if !hasContent {
		return errors.New("empty input")
	}
	return nil
}
