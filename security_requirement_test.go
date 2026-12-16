package openapi_test

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func TestSecurityRequirement_Validate_Error(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s   openapi.SecurityRequirement
		err string
	}{
		{openapi.SecurityRequirement{"foo": nil}, `["foo"]: list may be empty but must not be nil`},
	} {
		t.Run(tc.err, func(t *testing.T) {
			t.Parallel()

			if err := tc.s.Validate(); err == nil || err.Error() != tc.err {
				t.Fatalf("want: %s, got: %s", tc.err, err)
			}
		})
	}
}

// A map has no order of its own, so the document writes its keys sorted, and a spec written twice comes out the same.
func TestSecurityRequirement_sortedKeys(t *testing.T) {
	t.Parallel()

	req := openapi.SecurityRequirement{}
	for _, name := range []openapi.SecuritySchemeName{"session", "csrfToken", "key", "bearer", "basic", "oauth", "cookie", "query", "header"} {
		req[name] = []string{}
	}

	for range 10 {
		b, err := (&openapi.Document{OpenAPI: "3.1.0", Security: openapi.SecurityRequirements{req}}).ToJSON()
		if err != nil {
			t.Fatal(err)
		}

		var got struct {
			Security []jsontext.Value `json:"security"`
		}
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatal(err)
		}

		var names []string

		dec := jsontext.NewDecoder(bytes.NewReader(got.Security[0]))
		if _, err := dec.ReadToken(); err != nil {
			t.Fatal(err)
		}

		for dec.PeekKind() == '"' {
			tok, err := dec.ReadToken()
			if err != nil {
				t.Fatal(err)
			}

			names = append(names, tok.String())

			if err := dec.SkipValue(); err != nil {
				t.Fatal(err)
			}
		}

		if !slices.IsSorted(names) {
			t.Fatalf("keys not sorted: %v", names)
		}
	}
}
