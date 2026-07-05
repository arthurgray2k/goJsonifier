package validator

import (
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid object",
			input:   `{"hello": "world"}`,
			wantErr: false,
		},
		{
			name:    "valid array",
			input:   `[1, 2, 3]`,
			wantErr: false,
		},
		{
			name:    "valid string",
			input:   `"hello"`,
			wantErr: false,
		},
		{
			name:    "invalid missing brace",
			input:   `{"hello": "world"`,
			wantErr: true,
			errMsg:  "invalid JSON",
		},
		{
			name:    "empty input",
			input:   ``,
			wantErr: true,
			errMsg:  "empty input",
		},
		{
			name:    "whitespace only",
			input:   `   `,
			wantErr: true,
			errMsg:  "empty input",
		},
		{
			name:    "multiple root elements",
			input:   `{"a": 1} {"b": 2}`,
			wantErr: true,
			errMsg:  "multiple root elements",
		},
		{
			name:    "trailing garbage",
			input:   `{"a": 1} garbage`,
			wantErr: true,
			errMsg:  "invalid JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			err := Validate(r)
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && tt.errMsg != "" {
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Validate() error msg = %v, want to contain %v", err, tt.errMsg)
				}
			}
		})
	}
}
