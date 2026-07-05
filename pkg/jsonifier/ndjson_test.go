package jsonifier

import (
	"testing"
)

func TestJsonifier_NDJSON(t *testing.T) {
	j := New()

	t.Run("ToNDJSON", func(t *testing.T) {
		input := []byte(`[{"id":1},{"id":2}]`)
		want := []byte("{\"id\":1}\n{\"id\":2}\n")

		got, err := j.ToNDJSON(input)
		if err != nil {
			t.Fatalf("ToNDJSON() error = %v", err)
		}
		if string(got) != string(want) {
			t.Errorf("ToNDJSON() = %q, want %q", got, want)
		}
	})

	t.Run("FromNDJSON", func(t *testing.T) {
		input := []byte("{\"id\":1}\n{\"id\":2}\n")
		want := []byte("[\n{\"id\":1},\n{\"id\":2}\n]\n")

		got, err := j.FromNDJSON(input)
		if err != nil {
			t.Fatalf("FromNDJSON() error = %v", err)
		}
		if string(got) != string(want) {
			t.Errorf("FromNDJSON() = %q, want %q", got, want)
		}
	})

	t.Run("ValidateNDJSON", func(t *testing.T) {
		input := []byte("{\"id\":1}\n{\"id\":2}\n")
		err := j.ValidateNDJSON(input)
		if err != nil {
			t.Fatalf("ValidateNDJSON() error = %v", err)
		}
	})
}
