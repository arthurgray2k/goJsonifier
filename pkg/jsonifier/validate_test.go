package jsonifier

import (
	"testing"
)

func TestJsonifier_Validate(t *testing.T) {
	j := New()

	tests := []struct {
		name    string
		input   []byte
		wantErr bool
	}{
		{
			name:    "valid",
			input:   []byte(`{"test":true}`),
			wantErr: false,
		},
		{
			name:    "invalid",
			input:   []byte(`{test:true}`),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := j.Validate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Jsonifier.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
