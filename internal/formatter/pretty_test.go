package formatter

import (
	"bytes"
	"strings"
	"testing"
)

func TestPretty(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		indentStr string
		want      string
		wantErr   bool
	}{
		{
			name:      "simple object",
			input:     `{"a":1}`,
			indentStr: "  ",
			want:      "{\n  \"a\": 1\n}",
		},
		{
			name:      "nested object",
			input:     `{"list":[1,2]}`,
			indentStr: "  ",
			want:      "{\n  \"list\": [\n    1,\n    2\n  ]\n}",
		},
		{
			name:      "empty array",
			input:     `[]`,
			indentStr: "  ",
			want:      "[]",
		},
		{
			name:      "empty object",
			input:     `{}`,
			indentStr: "  ",
			want:      "{}",
		},
		{
			name:      "complex array",
			input:     `[{"a": 1}]`,
			indentStr: "  ",
			want:      "[\n  {\n    \"a\": 1\n  }\n]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			var w bytes.Buffer
			err := Pretty(r, &w, tt.indentStr)
			if (err != nil) != tt.wantErr {
				t.Errorf("Pretty() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got := w.String(); got != tt.want {
				t.Errorf("Pretty() = \n%v\nwant \n%v", got, tt.want)
			}
		})
	}
}
