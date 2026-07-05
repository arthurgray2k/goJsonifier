package jsonifier

import (
	"bytes"
	"io"

	"github.com/arthurgray2k/goJsonifier/internal/formatter"
)

// MinifyStream reads JSON from io.Reader and writes minified JSON to io.Writer.
func (j *Jsonifier) MinifyStream(r io.Reader, w io.Writer) error {
	return formatter.Minify(r, w)
}

// Minify returns a minified JSON byte slice.
func (j *Jsonifier) Minify(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := j.MinifyStream(bytes.NewReader(data), &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
