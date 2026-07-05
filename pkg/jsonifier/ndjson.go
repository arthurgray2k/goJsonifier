package jsonifier

import (
	"bytes"
	"io"

	"github.com/arthurgray2k/goJsonifier/internal/ndjson"
)

// ToNDJSONStream converts a JSON array from io.Reader into Newline-Delimited JSON and writes to io.Writer.
func (j *Jsonifier) ToNDJSONStream(r io.Reader, w io.Writer) error {
	return ndjson.ToNDJSON(r, w)
}

// ToNDJSON converts a JSON array byte slice into a Newline-Delimited JSON byte slice.
func (j *Jsonifier) ToNDJSON(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := j.ToNDJSONStream(bytes.NewReader(data), &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// FromNDJSONStream converts Newline-Delimited JSON from io.Reader into a JSON array and writes to io.Writer.
func (j *Jsonifier) FromNDJSONStream(r io.Reader, w io.Writer) error {
	return ndjson.FromNDJSON(r, w)
}

// FromNDJSON converts a Newline-Delimited JSON byte slice into a JSON array byte slice.
func (j *Jsonifier) FromNDJSON(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := j.FromNDJSONStream(bytes.NewReader(data), &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ValidateNDJSONStream checks if the data from io.Reader is valid NDJSON.
func (j *Jsonifier) ValidateNDJSONStream(r io.Reader) error {
	return ndjson.Validate(r)
}

// ValidateNDJSON checks if the byte slice is valid NDJSON.
func (j *Jsonifier) ValidateNDJSON(data []byte) error {
	return j.ValidateNDJSONStream(bytes.NewReader(data))
}
