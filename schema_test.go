package openapi_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func TestSchema_UnmarshalTypeArray(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		json     string
		want     openapi.DataType
		nullable bool
	}{
		{`{"type": "string"}`, openapi.TypeString, false},
		{`{"type": ["string", "null"]}`, openapi.TypeString, true},
		{`{"type": ["null", "integer"]}`, openapi.TypeInteger, true},
		{`{"type": ["object"]}`, openapi.TypeObject, false},
		{`{"type": ["null"]}`, openapi.TypeNull, false},
	} {
		var s openapi.Schema
		if err := json.Unmarshal([]byte(tc.json), &s); err != nil {
			t.Fatalf("%s: %v", tc.json, err)
		}

		if s.Type != tc.want || s.Nullable != tc.nullable {
			t.Errorf("%s: got Type %q, Nullable %v; want %q, %v", tc.json, s.Type, s.Nullable, tc.want, tc.nullable)
		}
	}

	var s openapi.Schema
	if err := json.Unmarshal([]byte(`{"type": ["string", "integer", "string"]}`), &s); err == nil {
		t.Fatal("expected an error for a type listed twice")
	}
}

// A list of several types is read as an anyOf of one schema per type, each with the keywords of its type.
func TestSchema_SeveralTypes(t *testing.T) {
	t.Parallel()

	testRewritten(t, []rewritten{
		{"two", `{"type": ["string", "integer"], "description": "d"}`, `{"description": "d", "anyOf": [{"type": "string"}, {"type": "integer"}]}`},
		{"and null", `{"type": ["null", "string", "integer"]}`, `{"anyOf": [{"type": "string"}, {"type": "integer"}, {"type": "null"}]}`},
		{"x-nullable", `{"type": ["string", "integer"], "x-nullable": true}`, `{"anyOf": [{"type": "string"}, {"type": "integer"}, {"type": "null"}]}`},
		{"a number includes integers", `{"type": ["integer", "number", "null"], "minimum": 1}`, `{"type": ["number", "null"], "minimum": 1}`},
		{
			"keywords",
			`{"type": ["string", "integer", "array", "object"], "format": "int64", "enum": ["a", 1], "minimum": 1, "pattern": "(?<!a)b", "minLength": 1, "items": {"type": "string"}, "required": ["a"], "properties": {"a": {}}}`,
			`{"enum": ["a", 1], "anyOf": [{"type": "string", "pattern": "(?<!a)b", "minLength": 1}, {"type": "integer", "format": "int64", "minimum": 1}, {"type": "array", "items": {"type": "string"}}, {"type": "object", "required": ["a"], "properties": {"a": {}}}]}`,
		},
		{"beside anyOf", `{"type": ["string", "integer"], "anyOf": [{"minLength": 1}]}`, `{"anyOf": [{"minLength": 1}], "allOf": [{"anyOf": [{"type": "string"}, {"type": "integer"}]}]}`},
	})

	// a keyword of none of the types is still an error
	var s openapi.Schema
	if err := json.Unmarshal([]byte(`{"type": ["string", "integer"], "maxItems": 1, "format": "int64"}`), &s); err != nil {
		t.Fatal(err)
	}

	if err := s.Validate(); err == nil || err.Error() != `anyOf[0].maxItems (1) is invalid: only valid for array type, got string` {
		t.Errorf("got %v", err)
	}
}

func TestSchema_Validate(t *testing.T) {
	t.Parallel()

	str := &openapi.Schema{Type: openapi.TypeString}
	num := &openapi.Schema{Type: openapi.TypeNumber}

	for i, tc := range []openapi.Schema{
		{Type: openapi.TypeNumber, Default: jsontext.Value("3.14")},
		{Type: openapi.TypeInteger, Default: jsontext.Value("3")},
		{Type: openapi.TypeInteger, Format: openapi.FormatDuration, Default: jsontext.Value("3")}, // e.g. seconds
		{Type: openapi.TypeString, Format: openapi.FormatByte},                                    // base64-encoded data
		// type is optional (JSON Schema 2020-12): the empty schema accepts
		// any value, and enum or const alone constrain it.
		{},
		{Description: "Inference output."},
		{Enum: []jsontext.Value{jsontext.Value(`"error"`)}},
		{Type: openapi.TypeArray, MaxItems: new(uint(0))},
		{Const: jsontext.Value("401")},
		// oneOf, anyOf, not allow type to be omitted
		// See: https://spec.openapis.org/oas/v3.2.0.html#schema-object
		{OneOf: openapi.SchemaList{str, num}},
		{AnyOf: openapi.SchemaList{str, num}},
		{Not: str},
		// combining with a type is also valid
		{Type: openapi.TypeString, OneOf: openapi.SchemaList{str}},
		// enum accepts any JSON type per JSON Schema 2020-12
		{Type: openapi.TypeInteger, Enum: []jsontext.Value{jsontext.Value("4"), jsontext.Value("6"), jsontext.Value("8")}},
		{Type: openapi.TypeString, Enum: []jsontext.Value{jsontext.Value(`"foo"`), jsontext.Value(`"bar"`)}},
		{Type: openapi.TypeInteger, Const: jsontext.Value("401")},
		// a nullable schema's enum and const may hold null too
		{Type: openapi.TypeString, Nullable: true, Enum: []jsontext.Value{jsontext.Value(`"foo"`), jsontext.Value("null")}},
		{Type: openapi.TypeString, Nullable: true, Const: jsontext.Value("null")},
		// prefixItems alone satisfies array's items requirement
		{Type: openapi.TypeArray, PrefixItems: openapi.SchemaList{str, num}},
		// prefixItems together with items for elements beyond it
		{Type: openapi.TypeArray, PrefixItems: openapi.SchemaList{str, num}, Items: str},
	} {
		t.Run(fmt.Sprintf("#%d", i), func(t *testing.T) {
			t.Parallel()

			if err := tc.Validate(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestSchema_Validate_Error(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		s   openapi.Schema
		err string
	}{
		{openapi.Schema{
			Type: "foo",
		}, `type ("foo") is invalid, must be one of: "integer", "number", "string", "array", "boolean", "object", "null"`},
		{openapi.Schema{
			Type:   openapi.TypeString,
			Format: openapi.FormatInt64,
		}, `format ("int64") is invalid: only valid for integer type, got string`},
		{openapi.Schema{
			Type:   openapi.TypeString,
			Format: openapi.FormatDouble,
		}, `format ("double") is invalid: only valid for number type, got string`},
		{openapi.Schema{
			Type:   openapi.TypeBoolean,
			Format: openapi.FormatByte,
		}, `format ("byte") is invalid: only valid for string type, got boolean`},
		{openapi.Schema{
			Type:   openapi.TypeBoolean,
			Format: openapi.FormatPassword,
		}, `format ("password") is invalid: only valid for string type, got boolean`},
		{openapi.Schema{
			Type:   openapi.TypeBoolean,
			Format: openapi.FormatDuration,
		}, `format ("duration") is invalid: only valid for integer or string type, got boolean`},
		{openapi.Schema{
			Type:   openapi.TypeBoolean,
			Format: openapi.FormatDateTimeMs,
		}, `format ("date-time-ms") is invalid: only valid for integer or string type, got boolean`},
		{openapi.Schema{
			Type:   openapi.TypeInteger,
			Format: openapi.FormatDateTimeS,
		}, `format ("date-time-s") is invalid: only valid for string type, got integer`},
		{openapi.Schema{
			Type:   openapi.TypeString,
			Format: openapi.FormatDurationMs,
		}, `format ("duration-ms") is invalid: only valid for integer type, got string`},
		{openapi.Schema{
			Type:  openapi.TypeBoolean,
			Items: &openapi.Schema{},
		}, `items is invalid: only valid for array type, got boolean`},
		{openapi.Schema{
			Type: openapi.TypeArray,
			Items: &openapi.Schema{
				Type: openapi.TypeNumber,
				Min:  new(4.0),
				Max:  new(3.0),
			},
		}, `items.minimum (4) is invalid: minimum is greater than maximum (4 > 3)`},
		{openapi.Schema{
			Type: openapi.TypeBoolean,
			Min:  new(3.0),
		}, `minimum (3) is invalid: only valid for number type, got boolean`},
		{openapi.Schema{
			Type: openapi.TypeBoolean,
			Max:  new(4.0),
		}, `maximum (4) is invalid: only valid for number type, got boolean`},
		{openapi.Schema{
			Type: openapi.TypeInteger,
			Min:  new(5.3),
		}, `minimum (5.3) is invalid: not an integer`},
		{openapi.Schema{
			Type: openapi.TypeInteger,
			Max:  new(4.2),
		}, `maximum (4.2) is invalid: not an integer`},
		{openapi.Schema{
			Type: openapi.TypeInteger,
			Min:  new(5.0),
			Max:  new(4.0),
		}, `minimum (5) is invalid: minimum is greater than maximum (5 > 4)`},
		{openapi.Schema{
			Type: openapi.TypeNumber,
			Min:  new(5.6),
			Max:  new(4.2),
		}, `minimum (5.6) is invalid: minimum is greater than maximum (5.6 > 4.2)`},
		{openapi.Schema{
			Type:     openapi.TypeNumber,
			MinItems: 3,
		}, `minItems (3) is invalid: only valid for array type, got number`},
		{openapi.Schema{
			Type:     openapi.TypeNumber,
			MaxItems: new(uint(4)),
		}, `maxItems (4) is invalid: only valid for array type, got number`},
		{openapi.Schema{
			Type:     openapi.TypeArray,
			MinItems: 5,
			MaxItems: new(uint(4)),
			Items:    &openapi.Schema{},
		}, `minItems (5) is invalid: minItems is greater than maxItems (5 > 4)`},
		{openapi.Schema{
			Type: openapi.TypeBoolean,
			PrefixItems: openapi.SchemaList{
				&openapi.Schema{Type: openapi.TypeString},
			},
		}, `prefixItems is invalid: only valid for array type, got boolean`},
		{openapi.Schema{
			Type: openapi.TypeArray,
			PrefixItems: openapi.SchemaList{
				&openapi.Schema{Type: openapi.TypeString, Required: []string{"id"}},
			},
			Items: &openapi.Schema{Type: openapi.TypeBoolean},
		}, `prefixItems[0].required is invalid: only valid for object type, got string`},
		{openapi.Schema{
			AllOf: openapi.SchemaList{
				&openapi.Schema{Type: openapi.TypeString, Required: []string{"id"}},
			},
		}, `allOf[0].required is invalid: only valid for object type, got string`},
		{openapi.Schema{
			OneOf: openapi.SchemaList{
				&openapi.Schema{Type: openapi.TypeString, Required: []string{"id"}},
			},
		}, `oneOf[0].required is invalid: only valid for object type, got string`},
		{openapi.Schema{
			AnyOf: openapi.SchemaList{
				&openapi.Schema{Type: openapi.TypeString, Required: []string{"id"}},
			},
		}, `anyOf[0].required is invalid: only valid for object type, got string`},
		{openapi.Schema{
			Not: &openapi.Schema{Type: openapi.TypeString, Required: []string{"id"}},
		}, `not.required is invalid: only valid for object type, got string`},
		{openapi.Schema{
			Type: openapi.TypeObject,
			Properties: openapi.Schemas{
				"foo": &openapi.Schema{Type: openapi.TypeString, Required: []string{"id"}},
			},
		}, `properties["foo"].required is invalid: only valid for object type, got string`},
		{openapi.Schema{
			Type:     openapi.TypeObject,
			Required: []string{"foo"},
		}, `required[0] ("foo") is invalid: property does not exist`},
		{openapi.Schema{
			Type: openapi.TypeObject,
			AdditionalProperties: &openapi.AdditionalProperties{
				Schema: &openapi.Schema{Type: openapi.TypeString, Required: []string{"id"}},
			},
		}, `additionalProperties.required is invalid: only valid for object type, got string`},
		{openapi.Schema{
			Type:       openapi.TypeBoolean,
			Properties: openapi.Schemas{},
		}, `properties is invalid: only valid for object type, got boolean`},
		{openapi.Schema{
			Type: openapi.TypeBoolean,
			AdditionalProperties: &openapi.AdditionalProperties{
				Schema: &openapi.Schema{},
			},
		}, `additionalProperties is invalid: only valid for object type, got boolean`},
		{openapi.Schema{
			Type: openapi.TypeBoolean,
			Enum: []jsontext.Value{jsontext.Value(`"not-a-bool"`)},
		}, `enum[0] ("not-a-bool") is invalid: must be a boolean value`},
		{openapi.Schema{
			Type: openapi.TypeInteger,
			Enum: []jsontext.Value{jsontext.Value("3.14")},
		}, `enum[0] (3.14) is invalid: must be a integer value`},
		{openapi.Schema{
			Type:  openapi.TypeInteger,
			Const: jsontext.Value(`"401"`),
		}, `const ("401") is invalid: must be a integer value`},
		{openapi.Schema{
			Type:    openapi.TypeInteger,
			Pattern: regexp.MustCompile(`^\d+$`),
		}, `pattern is invalid: only valid for string type, got integer`},
		{openapi.Schema{
			Type:            openapi.TypeObject,
			ContentEncoding: "base64",
		}, `contentEncoding is invalid: only valid for string type, got object`},
		{openapi.Schema{
			Type:  openapi.TypeString,
			Const: jsontext.Value("null"),
		}, `const ("null") is invalid: must be a string value`},
		{openapi.Schema{
			Type:    openapi.TypeBoolean,
			Default: jsontext.Value(`"foo"`),
		}, `default ("foo") is invalid: does not match schema type, got boolean`},
		{openapi.Schema{
			Type:    openapi.TypeString,
			Default: jsontext.Value(`"foo"`),
			Enum:    []jsontext.Value{jsontext.Value(`"bar"`), jsontext.Value(`"buz"`)},
		}, `default ("foo") is invalid: is not one of the enums (["bar" "buz"])`},
		{openapi.Schema{
			Type:    openapi.TypeInteger,
			Default: jsontext.Value("3.14"),
		}, `default (3.14) is invalid: does not match schema type, got integer`},
		{openapi.Schema{
			Type:    openapi.TypeString,
			Default: jsontext.Value("3.14"),
		}, `default (3.14) is invalid: does not match schema type, got string`},
		{openapi.Schema{
			Type:    openapi.TypeString,
			Default: jsontext.Value("3"),
		}, `default (3) is invalid: does not match schema type, got string`},
		{openapi.Schema{
			Type:      openapi.TypeString,
			MinLength: 5,
			MaxLength: new(uint(4)),
		}, `minLength (5) is invalid: minLength is greater than maxLength (5 > 4)`},
		{openapi.Schema{
			Type:      openapi.TypeInteger,
			MaxLength: new(uint(4)),
		}, `maxLength is invalid: only valid for string type, got integer`},
		{openapi.Schema{
			Type:         openapi.TypeString,
			ExclusiveMin: new(0.0),
		}, `exclusiveMinimum (0) is invalid: only valid for number type, got string`},
		{openapi.Schema{
			Type:         openapi.TypeString,
			ExclusiveMax: new(1.0),
		}, `exclusiveMaximum (1) is invalid: only valid for number type, got string`},
		{openapi.Schema{
			Type:        openapi.TypeObject,
			UniqueItems: true,
		}, `uniqueItems (true) is invalid: only valid for array type, got object`},
		{openapi.Schema{
			Type:          openapi.TypeArray,
			Items:         &openapi.Schema{},
			MaxProperties: new(uint(2)),
		}, `maxProperties (2) is invalid: only valid for object type, got array`},
		{openapi.Schema{
			Discriminator: &openapi.Discriminator{PropertyName: "kind"},
		}, `discriminator is invalid: only valid with oneOf, anyOf or allOf, or on a component schema another extends through allOf`},
		{openapi.Schema{
			OneOf:         openapi.SchemaList{{Type: openapi.TypeString}},
			Discriminator: &openapi.Discriminator{},
		}, `discriminator.propertyName is required`},
		{openapi.Schema{
			Ref: &openapi.SchemaRef{Identifier: "#/components/schemas/Pet"},
		}, `$ref: "#/components/schemas/Pet" was not resolved`},
		{openapi.Schema{
			Extensions: jsontext.Value(`{"minContains":1}`),
		}, `minContains: unknown field or extension without "x-" prefix`},
		{openapi.Schema{
			Type:  openapi.TypeArray,
			Items: &openapi.Schema{Extensions: jsontext.Value(`{"minContains":1}`)},
		}, `items.minContains: unknown field or extension without "x-" prefix`},
		{openapi.Schema{
			Type:         openapi.TypeInteger,
			ExclusiveMin: new(0.5),
		}, `exclusiveMinimum (0.5) is invalid: not an integer`},
		{openapi.Schema{
			Type:         openapi.TypeInteger,
			ExclusiveMax: new(1.5),
		}, `exclusiveMaximum (1.5) is invalid: not an integer`},
		{openapi.Schema{
			Type:         openapi.TypeNumber,
			Min:          new(1.0),
			ExclusiveMax: new(1.0),
		}, `minimum (1) is invalid: minimum is not less than exclusiveMaximum (1 >= 1)`},
		{openapi.Schema{
			Type:         openapi.TypeNumber,
			ExclusiveMin: new(1.0),
			Max:          new(1.0),
		}, `exclusiveMinimum (1) is invalid: exclusiveMinimum is not less than maximum (1 >= 1)`},
		{openapi.Schema{
			Type:         openapi.TypeNumber,
			ExclusiveMin: new(2.0),
			ExclusiveMax: new(1.0),
		}, `exclusiveMinimum (2) is invalid: exclusiveMinimum is not less than exclusiveMaximum (2 >= 1)`},
		{openapi.Schema{
			Type:          openapi.TypeObject,
			Properties:    openapi.Schemas{"a": {}, "b": {}},
			Required:      []string{"a", "b"},
			MaxProperties: new(uint(1)),
		}, `maxProperties (1) is invalid: fewer than the 2 required properties`},
		{openapi.Schema{
			Type:    openapi.TypeString,
			Example: jsontext.Value(`1`),
		}, `example (1) is invalid: must be a string value`},
		{openapi.Schema{
			Type:     openapi.TypeInteger,
			Examples: []jsontext.Value{jsontext.Value(`1`), jsontext.Value(`"two"`)},
		}, `examples[1] ("two") is invalid: must be a integer value`},
		{openapi.Schema{
			Type:    openapi.TypeObject,
			Example: jsontext.Value(`null`),
		}, `example ("null") is invalid: must be a object value`},
		{openapi.Schema{
			Type:       openapi.TypeNumber,
			MultipleOf: new(0.0),
		}, `multipleOf (0) is invalid: must be greater than 0`},
		{openapi.Schema{
			Type:       openapi.TypeInteger,
			MultipleOf: new(0.5),
		}, `multipleOf (0.5) is invalid: not an integer`},
		{openapi.Schema{
			Type:       openapi.TypeString,
			MultipleOf: new(4.0),
		}, `multipleOf (4) is invalid: only valid for number type, got string`},
		{openapi.Schema{
			Type:          openapi.TypeArray,
			PropertyNames: &openapi.Schema{Type: openapi.TypeString},
		}, `propertyNames is invalid: only valid for object type, got array`},
		{openapi.Schema{
			Type:          openapi.TypeObject,
			PropertyNames: &openapi.Schema{Type: openapi.TypeInteger, MaxLength: new(uint(2))},
		}, `propertyNames.maxLength is invalid: only valid for string type, got integer`},
	} {
		t.Run(tc.err, func(t *testing.T) {
			t.Parallel()

			if err := tc.s.Validate(); err == nil || err.Error() != tc.err {
				t.Fatalf("want: %s, got: %s", tc.err, err)
			}
		})
	}
}

func TestSchema_UnmarshalNumericEnum(t *testing.T) {
	const src = `{
		"type": "integer",
		"enum": [4, 6, 8, 10, 12, 16]
	}`

	s := &openapi.Schema{}
	if err := json.Unmarshal([]byte(src), s); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if s.Type != openapi.TypeInteger {
		t.Errorf("Type = %q, want integer", s.Type)
	}

	want := []string{"4", "6", "8", "10", "12", "16"}

	if len(s.Enum) != len(want) {
		t.Fatalf("len(Enum) = %d, want %d", len(s.Enum), len(want))
	}

	for i, v := range s.Enum {
		if v.Kind() != jsontext.KindNumber {
			t.Errorf("Enum[%d].Kind() = %v, want number", i, v.Kind())
		}

		if v.String() != want[i] {
			t.Errorf("Enum[%d] = %s, want %s", i, v.String(), want[i])
		}
	}
}

// TestSchema_UnmarshalPrefixItems guards against prefixItems silently
// landing in Extensions as an unrecognized field again: before this field
// existed, it parsed without error either way (Extensions has its own
// catch-all for unrecognized members), so the schema loaded fine but
// prefixItems carried no meaning -- invisible to Validate, $ref resolution,
// or anything else that reads Schema's own fields.
func TestSchema_UnmarshalPrefixItems(t *testing.T) {
	const src = `{
		"type": "array",
		"prefixItems": [
			{"type": "string"},
			{"type": "integer"}
		],
		"items": {"type": "boolean"}
	}`

	s := &openapi.Schema{}
	if err := json.Unmarshal([]byte(src), s); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if len(s.PrefixItems) != 2 {
		t.Fatalf("len(PrefixItems) = %d, want 2", len(s.PrefixItems))
	}

	if got, want := s.PrefixItems[0].Type, openapi.TypeString; got != want {
		t.Errorf("PrefixItems[0].Type = %q, want %q", got, want)
	}

	if got, want := s.PrefixItems[1].Type, openapi.TypeInteger; got != want {
		t.Errorf("PrefixItems[1].Type = %q, want %q", got, want)
	}

	if len(s.Extensions) != 0 {
		t.Errorf("Extensions = %s, want empty", s.Extensions)
	}
}

func TestSchema_Validate_Untyped(t *testing.T) {
	t.Parallel()

	maxItems := uint(3)
	multipleOf := 4.0

	// without a type, each keyword applies to instances of its own type (JSON Schema 2020-12 core, §7.6.1)
	s := &openapi.Schema{
		AnyOf:      openapi.SchemaList{{Type: openapi.TypeObject}, {Type: openapi.TypeNull}},
		Properties: openapi.Schemas{"width": {Type: openapi.TypeInteger, MultipleOf: &multipleOf}},
		Required:   []string{"width", "height"},
		MinLength:  1,
		Format:     openapi.FormatUUID,
		MultipleOf: &multipleOf,
		MaxItems:   &maxItems,
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}

	// the keywords themselves are still checked
	s.Properties["width"].Type = openapi.TypeString
	if err := s.Validate(); err == nil || err.Error() != `properties["width"].multipleOf (4) is invalid: only valid for number type, got string` {
		t.Fatalf("got %v", err)
	}
}

// x-nullable, which Swagger 2.0 tools write, is read as null being allowed the way JSON Schema 2020-12 says it, and
// written back that way, without the extension.
func TestSchema_MigrateXNullable(t *testing.T) {
	t.Parallel()

	testRewritten(t, []rewritten{
		{"typed", `{"type": "string", "format": "date", "x-nullable": true}`, `{"type": ["string", "null"], "format": "date"}`},
		{"typed already", `{"type": ["integer", "null"], "x-nullable": true}`, `{"type": ["integer", "null"]}`},
		{"reference", `{"$ref": "#/components/schemas/Pet", "x-nullable": true}`, `{"anyOf": [{"$ref": "#/components/schemas/Pet"}, {"type": "null"}]}`},
		{"oneOf", `{"oneOf": [{"type": "string"}, {"type": "integer"}], "x-nullable": true}`, `{"oneOf": [{"type": "string"}, {"type": "integer"}, {"type": "null"}]}`},
		{"anyOf", `{"anyOf": [{"type": "string"}], "x-nullable": true}`, `{"anyOf": [{"type": "string"}, {"type": "null"}]}`},
		{"allOf one reference", `{"description": "d", "x-a": 1, "allOf": [{"$ref": "#/components/schemas/Pet"}], "x-nullable": true}`, `{"description": "d", "x-a": 1, "anyOf": [{"$ref": "#/components/schemas/Pet"}, {"type": "null"}]}`},
		{"allOf several", `{"deprecated": true, "allOf": [{"$ref": "#/components/schemas/Pet"}, {"required": ["a"]}], "x-nullable": true}`, `{"deprecated": true, "anyOf": [{"allOf": [{"$ref": "#/components/schemas/Pet"}, {"required": ["a"]}]}, {"type": "null"}]}`},
		{"allOf typed", `{"type": "object", "allOf": [{"$ref": "#/components/schemas/Pet"}], "x-nullable": true}`, `{"anyOf": [{"type": "object", "allOf": [{"$ref": "#/components/schemas/Pet"}]}, {"type": "null"}]}`},
		{"allOf false", `{"allOf": [{"$ref": "#/components/schemas/Pet"}], "x-nullable": false}`, `{"allOf": [{"$ref": "#/components/schemas/Pet"}]}`},
		{"any type", `{"description": "anything", "x-nullable": true}`, `{"description": "anything"}`},
		{"the null type", `{"type": "null", "x-nullable": true}`, `{"type": "null"}`},
		{"false", `{"type": "string", "x-nullable": false}`, `{"type": "string"}`},
		{"other extensions kept", `{"type": "string", "x-a": 1, "x-nullable": true, "x-b": 2}`, `{"type": ["string", "null"], "x-a": 1, "x-b": 2}`},
		{"not a boolean", `{"type": "string", "x-nullable": "yes"}`, `{"type": "string", "x-nullable": "yes"}`},
		{"nested", `{"type": "object", "properties": {"end": {"type": "string", "x-nullable": true}}}`, `{"type": "object", "properties": {"end": {"type": ["string", "null"]}}}`},
	})
}

// rewritten is a schema that is written back as want.
type rewritten struct{ name, in, want string }

func testRewritten(t *testing.T, tcs []rewritten) {
	t.Helper()

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var s openapi.Schema
			if err := json.Unmarshal([]byte(tc.in), &s); err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(tc.want, `"x-`) && len(s.Extensions) != 0 {
				t.Errorf("no extension is left, but Extensions holds %s", s.Extensions)
			}

			got, err := json.Marshal(&s)
			if err != nil {
				t.Fatal(err)
			}

			if g, w := canonicalJSON(t, got), canonicalJSON(t, []byte(tc.want)); g != w {
				t.Errorf("got  %s\nwant %s", g, w)
			}
		})
	}
}

func canonicalJSON(t *testing.T, b []byte) string {
	t.Helper()

	v := jsontext.Value(b)
	if err := v.Canonicalize(); err != nil {
		t.Fatalf("%s: %v", b, err)
	}

	return string(v)
}

// The nullable of OpenAPI 3.0 is read as null being allowed, which makes the document one of 3.1; in one that says it is
// of 3.1 already, which has no nullable, it is a mistake.
func TestSchema_Nullable30(t *testing.T) {
	t.Parallel()

	const doc = `{"openapi": "%s", "info": {"title": "t", "version": "1"}, "paths": {}, "components": {"schemas": {
		"Parent": {"type": "object", "properties": {"kind": {"type": "string"}}, "required": ["kind"], "discriminator": {"propertyName": "kind"}},
		"Child": %s}}}`

	for _, tc := range []struct{ in, want, version string }{
		{
			`{"allOf": [{"$ref": "#/components/schemas/Parent"}, {"type": "object"}], "nullable": true}`,
			`{"anyOf": [{"allOf": [{"$ref": "#/components/schemas/Parent"}, {"type": "object"}]}, {"type": "null"}]}`, "3.1.0",
		},
		{
			`{"allOf": [{"$ref": "#/components/schemas/Parent"}], "properties": {"a": {"type": "string", "nullable": true}}}`,
			`{"allOf": [{"$ref": "#/components/schemas/Parent"}], "properties": {"a": {"type": ["string", "null"]}}}`, "3.1.0",
		},
		{
			`{"allOf": [{"$ref": "#/components/schemas/Parent"}], "nullable": false}`,
			`{"allOf": [{"$ref": "#/components/schemas/Parent"}]}`, "3.0.3",
		},
	} {
		d, err := openapi.LoadFromData(fmt.Appendf(nil, doc, "3.0.3", tc.in))
		if err != nil {
			t.Fatal(err)
		}

		if err := d.Validate(); err != nil {
			t.Errorf("%s: %v", tc.in, err)
		}

		got, err := d.ToJSON()
		if err != nil {
			t.Fatal(err)
		}

		if g, w := canonicalJSON(t, got), canonicalJSON(t, fmt.Appendf(nil, doc, tc.version, tc.want)); g != w {
			t.Errorf("got  %s\nwant %s", g, w)
		}
	}

	d, err := openapi.LoadFromData(fmt.Appendf(nil, doc, "3.1.0", `{"allOf": [{"$ref": "#/components/schemas/Parent"}], "nullable": true}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := d.Validate(); !errors.Is(err, openapi.ErrUnknownField) {
		t.Errorf("nullable in a document of 3.1: got %v", err)
	}
}

// A nullable schema may default to null: an optional value that is absent unless set.
func TestSchema_NullDefaultOnNullable(t *testing.T) {
	doc, err := openapi.LoadFromData([]byte(`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{},
 "components":{"schemas":{"A":{"type":"object","properties":{"x":{"type":["string","null"],"default":null}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := doc.Validate(); err != nil {
		t.Fatal(err)
	}

	doc, err = openapi.LoadFromData([]byte(`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{},
 "components":{"schemas":{"A":{"type":"object","properties":{"x":{"type":"string","default":null}}}}}}`))
	if err != nil {
		t.Fatal(err)
	}

	if err := doc.Validate(); err == nil {
		t.Fatal("a null default on a schema that is not nullable validated")
	}
}

// Whole numbers at and beyond the largest int64 are integers too.
func TestSchema_Validate_LargeIntegers(t *testing.T) {
	t.Parallel()

	for _, n := range []string{"9223372036854775807", "-9223372036854775808", "18446744073709551615", "1e20"} {
		limit, err := strconv.ParseFloat(n, 64)
		if err != nil {
			t.Fatal(err)
		}

		s := &openapi.Schema{
			Type: openapi.TypeInteger, Min: &limit, Max: &limit,
			Enum: []jsontext.Value{jsontext.Value(n)}, Default: jsontext.Value(n), Example: jsontext.Value(n),
		}
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
}
