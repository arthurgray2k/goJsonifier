package formatter

import (
	"bytes"
	"strings"
	"testing"
)

func TestMinify(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "simple object",
			input: "{\n  \"a\": 1\n}",
			want:  `{"a":1}`,
		},
		{
			name:  "string with spaces",
			input: `{ "a" : "hello world" }`,
			want:  `{"a":"hello world"}`,
		},
		{
			name:  "string with escaped quotes",
			input: `{ "a" : "\" hello \"" }`,
			want:  `{"a":"\" hello \""}`,
		},
		{
			name:  "complex nested",
			input: "{\n\t\"list\": [\n\t\t1, \n\t\t2\n\t]\n}",
			want:  `{"list":[1,2]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			var w bytes.Buffer

			err := Minify(r, &w)
			if (err != nil) != tt.wantErr {
				t.Errorf("Minify() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got := w.String(); got != tt.want {
				t.Errorf("Minify() = %v, want %v", got, tt.want)
			}
		})
	}
}
