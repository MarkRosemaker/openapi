package openapi_test

import (
	"encoding/json/jsontext"
	"os"
	"path/filepath"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

// A document that cannot be written leaves the file that is there alone.
func TestWriteToFile_KeepsFileOnError(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "openapi.json")
	if err := os.WriteFile(path, exampleJSON, 0o600); err != nil {
		t.Fatal(err)
	}

	doc := &openapi.Document{Extensions: jsontext.Value(`{"x-broken":`)}
	if err := doc.WriteToFile(path); err == nil {
		t.Fatal("expected error")
	}

	if got, err := os.ReadFile(path); err != nil || string(got) != string(exampleJSON) {
		t.Fatalf("the file has %d bytes left of %d, %v", len(got), len(exampleJSON), err)
	}
}
