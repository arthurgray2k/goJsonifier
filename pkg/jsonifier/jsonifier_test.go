package jsonifier

import (
	"bytes"
	"strings"
	"testing"
)

func TestJsonifier_Streams(t *testing.T) {
	j := New()

	t.Run("PrettyStream", func(t *testing.T) {
		r := strings.NewReader(`{"a":1}`)
		var w bytes.Buffer
		err := j.PrettyStream(r, &w)
		if err != nil {
			t.Errorf("PrettyStream() error = %v", err)
		}
		if got := w.String(); got != "{\n  \"a\": 1\n}" {
			t.Errorf("PrettyStream() = %v", got)
		}
	})

	t.Run("MinifyStream", func(t *testing.T) {
		r := strings.NewReader(`{ "a" : 1 }`)
		var w bytes.Buffer
		err := j.MinifyStream(r, &w)
		if err != nil {
			t.Errorf("MinifyStream() error = %v", err)
		}
		if got := w.String(); got != `{"a":1}` {
			t.Errorf("MinifyStream() = %v", got)
		}
	})

	t.Run("ValidateStream", func(t *testing.T) {
		r := strings.NewReader(`{"a":1}`)
		err := j.ValidateStream(r)
		if err != nil {
			t.Errorf("ValidateStream() error = %v", err)
		}
	})

	t.Run("ToNDJSONStream", func(t *testing.T) {
		r := strings.NewReader(`[{"a":1}]`)
		var w bytes.Buffer
		err := j.ToNDJSONStream(r, &w)
		if err != nil {
			t.Errorf("ToNDJSONStream() error = %v", err)
		}
		if got := w.String(); got != "{\"a\":1}\n" {
			t.Errorf("ToNDJSONStream() = %v", got)
		}
	})

	t.Run("FromNDJSONStream", func(t *testing.T) {
		r := strings.NewReader("{\"a\":1}\n")
		var w bytes.Buffer
		err := j.FromNDJSONStream(r, &w)
		if err != nil {
			t.Errorf("FromNDJSONStream() error = %v", err)
		}
		if got := w.String(); got != "[\n{\"a\":1}\n]\n" {
			t.Errorf("FromNDJSONStream() = %v", got)
		}
	})

	t.Run("ValidateNDJSONStream", func(t *testing.T) {
		r := strings.NewReader("{\"a\":1}\n")
		err := j.ValidateNDJSONStream(r)
		if err != nil {
			t.Errorf("ValidateNDJSONStream() error = %v", err)
		}
	})
}

func TestJsonifier_Minify_Pretty_Bytes(t *testing.T) {
	j := New()
	got, err := j.Minify([]byte(`{ "a" : 1 }`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != `{"a":1}` {
		t.Errorf("got %s", string(got))
	}

	got, err = j.Pretty([]byte(`{"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "{\n  \"a\": 1\n}" {
		t.Errorf("got %s", string(got))
	}
}
