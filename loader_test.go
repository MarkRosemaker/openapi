package openapi_test

import (
	"bytes"
	_ "embed"
	"encoding/json/jsontext"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

var (
	//go:embed testdata/openapi.json
	exampleJSON []byte
	//go:embed testdata/openapi.yaml
	exampleYAML []byte
)

func TestLoadFromFile(t *testing.T) {
	t.Parallel()

	t.Run("example json file", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromFile("testdata/openapi.json")
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("example yaml file", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromFile("testdata/openapi.yaml")
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestLoadFromFile_Error(t *testing.T) {
	t.Parallel()

	t.Run("missing file", func(t *testing.T) {
		t.Parallel()

		if _, err := openapi.LoadFromFile("missing.yaml"); err == nil {
			t.Fatal("expected error")
		} else if want := "open missing.yaml: no such file or directory"; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})

	t.Run("invalid extension", func(t *testing.T) {
		t.Parallel()

		if _, err := openapi.LoadFromFile("testdata/invalid.txt"); err == nil {
			t.Fatal("expected error")
		} else if want := "unsupported file extension: .txt"; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})
}

// A null in a list is an error, not a crash.
func TestLoad_NullInList(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ field, err string }{
		{`"paths":{"/a":{}},"tags":[null]`, `tags[0]: must not be null`},
		{`"components":{"schemas":{"A":{"allOf":[{},null]}}}`, `components.schemas["A"].allOf[1]: must not be null`},
		{`"components":{"schemas":{"A":{"prefixItems":[null]}}}`, `components.schemas["A"].prefixItems[0]: must not be null`},
		{`"paths":{"/a":{"parameters":[null]}}`, `paths["/a"].parameters[0]: must not be null`},
		{`"paths":{"/a":{"get":{"parameters":[null]}}}`, `paths["/a"].GET.parameters[0]: must not be null`},
	} {
		t.Run(tc.err, func(t *testing.T) {
			t.Parallel()

			doc, err := openapi.LoadFromDataJSON([]byte(
				`{"openapi":"3.1.0","info":{"title":"t","version":"1"},` + tc.field + `}`,
			))
			if err == nil {
				err = doc.Validate()
			}

			if err == nil || err.Error() != tc.err {
				t.Fatalf("got: %v, want: %s", err, tc.err)
			}
		})
	}
}

func TestLoadFromReader(t *testing.T) {
	t.Parallel()

	t.Run("json", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromReader(bytes.NewReader(exampleJSON))
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("yaml", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromReader(bytes.NewReader(exampleYAML))
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestLoadFromReader_Error(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		if _, err := openapi.LoadFromReader(strings.NewReader(``)); err == nil {
			t.Fatal("expected error")
		} else if !errors.Is(err, io.EOF) {
			t.Fatalf("got: %v, want: %v", err, io.EOF)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		_, err := openapi.LoadFromReader(strings.NewReader(`{"openapi":"3.0.`))

		synErr := errAs[jsontext.SyntacticError](t, err)
		if synErr.JSONPointer != "/openapi" || synErr.ByteOffset != 16 ||
			synErr.Err.Error() != "unexpected EOF" {
			t.Fatalf("got: %#v", synErr)
		}
	})

	t.Run("extra field", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromReader(strings.NewReader(`   {
		"openapi":"3.1.0","info":{"title": "My Title","version":"1.2"},
		"paths": {"/":{}},
		"extra":"foo"}`))
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err == nil {
			t.Fatal("expected error")
		} else if want := `extra: unknown field or extension without "x-" prefix`; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})

	t.Run("invalid yaml", func(t *testing.T) {
		t.Parallel()

		if _, err := openapi.LoadFromReader(strings.NewReader(
			`openapi: 3.0.0
			`,
		)); err == nil {
			t.Fatal("expected error")
		} else if want := "yaml: line 2: found a tab character that violates indentation"; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})
}

func TestLoadFromData(t *testing.T) {
	t.Parallel()

	t.Run("json", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromData(exampleJSON)
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("yaml", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromData(exampleYAML)
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestLoadFromData_Error(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		if _, err := openapi.LoadFromData([]byte(``)); err == nil {
			t.Fatal("expected error")
		} else if !errors.Is(err, io.EOF) {
			t.Fatalf("got: %v, want: %v", err, io.EOF)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		if _, err := openapi.LoadFromData([]byte(`{"openapi":"3.0.`)); err == nil {
			t.Fatal("expected error")
		} else if want := "yaml: found unexpected end of stream"; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})

	t.Run("extra field", func(t *testing.T) {
		t.Parallel()

		doc, err := openapi.LoadFromData([]byte(`   {
		"openapi":"3.1.0","info":{"title": "My Title","version":"1.2"},
		"paths": {"/":{}},
		"extra":"foo"}`))
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err == nil {
			t.Fatal("expected error")
		} else if want := `extra: unknown field or extension without "x-" prefix`; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})

	t.Run("invalid yaml", func(t *testing.T) {
		t.Parallel()

		if _, err := openapi.LoadFromData([]byte(
			`openapi: 3.0.0
			`,
		)); err == nil {
			t.Fatal("expected error")
		} else if want := "yaml: line 2: found a tab character that violates indentation"; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})
}
