package jsonifier

import (
	"bytes"
	"io"
	"strings"

	"github.com/arthurgray2k/goJsonifier/internal/formatter"
)

// getIndentString calculates the string used for indentation based on options.
func (j *Jsonifier) getIndentString() string {
	if j.opts.UseTabs {
		return "\t"
	}
	if j.opts.Indent <= 0 {
		return ""
	}
	return strings.Repeat(" ", j.opts.Indent)
}

// PrettyStream reads JSON from io.Reader and writes pretty-printed JSON to io.Writer.
func (j *Jsonifier) PrettyStream(r io.Reader, w io.Writer) error {
	return formatter.Pretty(r, w, j.getIndentString())
}

// Pretty returns a pretty-printed JSON byte slice.
func (j *Jsonifier) Pretty(data []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := j.PrettyStream(bytes.NewReader(data), &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
