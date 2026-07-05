package ndjson

import (
	"bytes"
	"strings"
	"testing"
)

func TestToNDJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "valid array",
			input:   `[{"a": 1}, {"b": 2}]`,
			want:    "{\"a\":1}\n{\"b\":2}\n",
			wantErr: false,
		},
		{
			name:    "not an array",
			input:   `{"a": 1}`,
			wantErr: true,
		},
		{
			name:    "invalid json array element",
			input:   `[{"a": 1}, invalid]`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			var w bytes.Buffer
			err := ToNDJSON(r, &w)
			if (err != nil) != tt.wantErr {
				t.Errorf("ToNDJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && w.String() != tt.want {
				t.Errorf("ToNDJSON() = %q, want %q", w.String(), tt.want)
			}
		})
	}
}

func TestFromNDJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:    "valid ndjson",
			input:   "{\"a\":1}\n{\"b\":2}\n",
			want:    "[\n{\"a\":1},\n{\"b\":2}\n]\n",
			wantErr: false,
		},
		{
			name:    "invalid ndjson line",
			input:   "{\"a\":1}\ninvalid\n",
			wantErr: true,
		},
		{
			name:    "empty lines ignored",
			input:   "\n{\"a\":1}\n\n{\"b\":2}\n",
			want:    "[\n{\"a\":1},\n{\"b\":2}\n]\n",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			var w bytes.Buffer
			err := FromNDJSON(r, &w)
			if (err != nil) != tt.wantErr {
				t.Errorf("FromNDJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err == nil && w.String() != tt.want {
				t.Errorf("FromNDJSON() = %q, want %q", w.String(), tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid ndjson",
			input:   "{\"a\":1}\n{\"b\":2}\n",
			wantErr: false,
		},
		{
			name:    "invalid ndjson line",
			input:   "{\"a\":1}\ninvalid\n",
			wantErr: true,
		},
		{
			name:    "empty input",
			input:   "",
			wantErr: true,
		},
		{
			name:    "only newlines",
			input:   "\n\n\n",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			err := Validate(r)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
