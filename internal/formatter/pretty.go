package formatter

import (
	"bufio"
	"io"
)

// Pretty reads JSON from r and writes a beautifully formatted version to w.
// It uses a streaming state machine to support very large files efficiently.
func Pretty(r io.Reader, w io.Writer, indentStr string) error {
	br := bufio.NewReader(r)
	bw := bufio.NewWriter(w)
	defer bw.Flush()

	inString := false
	escape := false
	indentLevel := 0
	var lastNonSpace byte

	printIndent := func(level int) {
		bw.WriteByte('\n')
		for i := 0; i < level; i++ {
			bw.WriteString(indentStr)
		}
	}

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
			lastNonSpace = b
		} else {
			if b == ' ' || b == '\t' || b == '\n' || b == '\r' {
				continue // strip all external whitespace
			}

			switch b {
			case '"':
				inString = true
				if lastNonSpace == '{' || lastNonSpace == '[' {
					printIndent(indentLevel)
				}
				bw.WriteByte(b)
			case '{', '[':
				if lastNonSpace == '{' || lastNonSpace == '[' {
					printIndent(indentLevel)
				}
				bw.WriteByte(b)
				indentLevel++
			case '}', ']':
				indentLevel--
				if lastNonSpace != '{' && lastNonSpace != '[' {
					printIndent(indentLevel)
				}
				bw.WriteByte(b)
			case ',':
				bw.WriteByte(b)
				printIndent(indentLevel)
			case ':':
				bw.WriteByte(b)
				bw.WriteByte(' ')
			default:
				if lastNonSpace == '{' || lastNonSpace == '[' {
					printIndent(indentLevel)
				}
				bw.WriteByte(b)
			}
			lastNonSpace = b
		}
	}
	return nil
}
