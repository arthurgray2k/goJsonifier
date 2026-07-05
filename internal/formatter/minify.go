package formatter

import (
	"bufio"
	"io"
)

// Minify reads JSON from r and writes a minified (compacted) version to w.
// It uses a streaming state machine to support very large files efficiently.
func Minify(r io.Reader, w io.Writer) error {
	br := bufio.NewReader(r)
	bw := bufio.NewWriter(w)
	defer bw.Flush()

	inString := false
	escape := false

	for {
		b, err := br.ReadByte()
		if err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		if inString {
			if escape {
				escape = false
			} else if b == '\\' {
				escape = true
			} else if b == '"' {
				inString = false
			}
			bw.WriteByte(b)
		} else {
			if b == '"' {
				inString = true
				bw.WriteByte(b)
			} else if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
				// Skip whitespace outside of strings
				continue
			} else {
				bw.WriteByte(b)
			}
		}
	}
	return nil
}
