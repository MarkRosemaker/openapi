package openapi_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func TestDocument_ValidateStrict(t *testing.T) {
	t.Parallel()

	const paths = `{"openapi": "3.1.0", "info": {"title": "t", "version": "1"}, "paths": {"/pets": {"get": {"responses": {"200": `

	for _, tc := range []struct {
		doc, err string
	}{
		{
			paths + `{"description": "d", "content": {"application/json": {"schema": {"type": "array", "items": {"type": "string", "format": "json"}}}}}}}}}}`,
			`paths["/pets"].GET.responses["200"].content["application/json"].schema.items.format ("json") is invalid, must be one of: ` + validFormats,
		},
		{
			paths + `{"description": "d", "content": {"application/json": {"examples": {"Request Example": {"value": 1}}}}}}}}}}`,
			`paths["/pets"].GET.responses["200"].content["application/json"].examples["Request Example"] ("Request Example") is invalid: must match the regular expression "^[a-zA-Z0-9\\.\\-_]+$"`,
		},
		{
			paths + `{"description": "d", "headers": {"X Rate": {"schema": {"type": "integer"}}}}}}}}}`,
			`paths["/pets"].GET.responses["200"].headers["X Rate"] ("X Rate") is invalid: must match the regular expression "^[a-zA-Z0-9\\.\\-_]+$"`,
		},
		{
			paths + `{"description": "d", "content": {"application/json": {"schema": {"type": "string", "enum": []}}}}}}}}}`,
			`paths["/pets"].GET.responses["200"].content["application/json"].schema.enum ("[]") is invalid: allows no value at all: JSON Schema says it SHOULD have at least one element`,
		},
		{
			`{"openapi": "3.1.0", "info": {"title": "t", "version": "1"}, "paths": {"/pets": {"get": {"parameters": [{"name": "limit", "in": "query", "schema": {"type": "integer"}}], "responses": {"204": {"description": "d"}}}}}}`,
			`paths["/pets"].GET.parameters[0].description is required`,
		},
	} {
		doc, err := openapi.LoadFromData([]byte(tc.doc))
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatalf("Validate: %v", err)
		}

		if err := doc.ValidateStrict(); err == nil || err.Error() != tc.err {
			t.Errorf("want: %s, got: %v", tc.err, err)
		}
	}
}

func TestDocument_ValidateStrict_Examples(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		schema, err string
	}{
		// recorded by toggl: a pricing plan of 0 under a minimum of 1
		{`{"type": "integer", "minimum": 1, "example": 0}`, `example (0) is invalid: must be at least 1`},
		{`{"type": "integer", "maximum": 9, "example": 10}`, `example (10) is invalid: must be at most 9`},
		{`{"type": "number", "exclusiveMinimum": 0, "example": 0}`, `example (0) is invalid: must be greater than 0`},
		{`{"type": "number", "exclusiveMaximum": 1, "example": 1}`, `example (1) is invalid: must be less than 1`},
		{`{"type": "number", "multipleOf": 0.5, "example": 0.75}`, `example (0.75) is invalid: must be a multiple of 0.5`},
		{`{"type": "string", "enum": ["a", "b"], "example": "c"}`, `example ("c") is invalid: must be one of the enum's values`},
		{`{"type": "string", "const": "a", "example": "b"}`, `example ("b") is invalid: must be the const "a"`},
		{`{"type": "string", "minLength": 2, "example": "é"}`, `example ("é") is invalid: must be at least 2 characters long`},
		{`{"type": "string", "maxLength": 1, "example": "ab"}`, `example ("ab") is invalid: must be at most 1 characters long`},
		{`{"type": "string", "pattern": "^[a-z]+$", "example": "A"}`, `example ("A") is invalid: must match the pattern "^[a-z]+$"`},
		{`{"type": "integer", "minimum": 1, "examples": [1, 0]}`, `examples[1] (0) is invalid: must be at least 1`},
		// what the schema allows passes, the same number written another way and an object of members in another order
		{`{"type": "number", "enum": [1, 2], "minimum": 1, "multipleOf": 0.5, "example": 1.0}`, ``},
		{`{"type": "object", "const": {"a": 1, "b": 2}, "example": {"b": 2, "a": 1}}`, ``},
		{`{"type": "string", "minLength": 1, "maxLength": 1, "pattern": "^é$", "examples": ["é"]}`, ``},
	} {
		doc, err := openapi.LoadFromData([]byte(`{"openapi": "3.1.0", "info": {"title": "t", "version": "1"}, "paths": {}, "components": {"schemas": {"S": ` + tc.schema + `}}}`))
		if err != nil {
			t.Fatal(err)
		}

		if err := doc.Validate(); err != nil {
			t.Fatalf("%s: Validate: %v", tc.schema, err)
		}

		want := ""
		if tc.err != "" {
			want = `components.schemas["S"].` + tc.err
		}

		if err := doc.ValidateStrict(); want == "" && err != nil || want != "" && (err == nil || err.Error() != want) {
			t.Errorf("%s: want: %s, got: %v", tc.schema, want, err)
		}
	}
}
