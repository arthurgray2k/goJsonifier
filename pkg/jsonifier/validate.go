package jsonifier

import (
	"bytes"
	"io"

	"github.com/arthurgray2k/goJsonifier/internal/validator"
)

// ValidateStream checks if the data from the reader is valid JSON.
func (j *Jsonifier) ValidateStream(r io.Reader) error {
	return validator.Validate(r)
}

// Validate checks if the provided byte slice is valid JSON.
func (j *Jsonifier) Validate(data []byte) error {
	return j.ValidateStream(bytes.NewReader(data))
}
