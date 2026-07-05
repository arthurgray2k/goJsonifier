package validator

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Validate reads from the provided io.Reader and returns an error if the JSON is invalid.
// It streams the data, making it suitable for very large files.
func Validate(r io.Reader) error {
	if r == nil {
		return errors.New("empty input: reader is nil")
	}

	dec := json.NewDecoder(r)
	var val json.RawMessage

	// Decode the first JSON value
	if err := dec.Decode(&val); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("empty input")
		}
		return fmt.Errorf("invalid JSON: %w", err)
	}

	// Check for trailing non-whitespace characters by attempting to read another token
	_, err := dec.Token()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil // Valid: no trailing data
		}
		return fmt.Errorf("invalid JSON trailing data: %w", err)
	}

	return errors.New("invalid JSON: multiple root elements")
}
