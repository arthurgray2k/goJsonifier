package fileio

import (
	"io"
	"os"
	"testing"
)

func TestInputSource(t *testing.T) {
	// Test --json flag
	rc, err := InputSource(nil, `{"a":1}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer rc.Close()
	b, _ := io.ReadAll(rc)
	if string(b) != `{"a":1}` {
		t.Errorf("expected JSON string, got %s", string(b))
	}

	// Test file input
	tmpFile, err := os.CreateTemp("", "test.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Write([]byte(`{"from":"file"}`))
	tmpFile.Close()

	rc, err = InputSource([]string{tmpFile.Name()}, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer rc.Close()
	b, _ = io.ReadAll(rc)
	if string(b) != `{"from":"file"}` {
		t.Errorf("expected JSON string, got %s", string(b))
	}
}

func TestOutputDestination(t *testing.T) {
	// Test stdout
	wc, err := OutputDestination("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if wc != os.Stdout {
		t.Errorf("expected stdout")
	}

	// Test file output
	tmpFile, err := os.CreateTemp("", "test_out.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	wc, err = OutputDestination(tmpFile.Name())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer wc.Close()
	wc.Write([]byte("test"))

	b, _ := os.ReadFile(tmpFile.Name())
	if string(b) != "test" {
		t.Errorf("expected test, got %s", string(b))
	}
}
