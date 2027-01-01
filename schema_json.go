package openapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"slices"
)

// schemaFields is Schema without its methods, so (un)marshaling it doesn't recurse.
type schemaFields Schema

// schemaJSON overrides the embedded "type" with a shallower one, and writes "$ref" after the keywords beside it; Title and Description only keep Schema's field order.
type schemaJSON struct {
	Title       string     `json:"title,omitempty"`
	Description string     `json:"description,omitempty"`
	Type        schemaType `json:"type,omitzero"`

	*schemaFields

	Ref string `json:"$ref,omitempty"`
}

// schemaRead is schemaJSON as read: its "pattern" is kept as written, as Go's regexp may not compile it.
type schemaRead struct {
	*schemaJSON

	Pattern *string `json:"pattern"`
}

// schemaType is a schema's "type": a single type, or an array of them. On writing, only Type and Nullable count.
type schemaType struct {
	Type     DataType
	Nullable bool
	// More are the types after the first other than "null", which [Schema.splitTypes] makes alternatives.
	More []DataType
}

var errTypeTwice = errors.New("a type must not be listed twice")

func (t *schemaType) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	if dec.PeekKind() != jsontext.KindBeginArray {
		return json.UnmarshalDecode(dec, &t.Type)
	}

	var types []DataType
	if err := json.UnmarshalDecode(dec, &types); err != nil {
		return err
	}

	*t = schemaType{}

	for i, tp := range types {
		switch {
		case slices.Contains(types[:i], tp):
			return errTypeTwice
		case tp == TypeNull:
			t.Nullable = true
		case t.Type != "":
			t.More = append(t.More, tp)
		default:
			t.Type = tp
		}
	}

	// ["null"] on its own is just the null type.
	if t.Type == "" && t.Nullable {
		*t = schemaType{Type: TypeNull}
	}

	return nil
}

func (t *schemaType) MarshalJSONTo(enc *jsontext.Encoder) error {
	if !t.Nullable {
		return json.MarshalEncode(enc, t.Type)
	}

	return json.MarshalEncode(enc, []DataType{t.Type, TypeNull})
}

var (
	_ json.UnmarshalerFrom = (*Schema)(nil)
	_ json.MarshalerTo     = (*Schema)(nil)
)

// UnmarshalJSONFrom unmarshals a schema, reading a "type" of [X, "null"] as Type X with Nullable set, and one of several
// types as an anyOf of them.
func (s *Schema) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	v := schemaRead{schemaJSON: &schemaJSON{schemaFields: (*schemaFields)(s)}}
	if err := json.UnmarshalDecode(dec, &v); err != nil {
		return err
	}

	s.Title, s.Description = v.Title, v.Description
	s.Ref = nil
	if v.Ref != "" {
		s.Ref = &SchemaRef{Identifier: v.Ref}
	}

	s.Type, s.Nullable = v.Type.Type, v.Type.Nullable

	s.Pattern = nil
	if v.Pattern != nil {
		if err := s.readPattern(*v.Pattern); err != nil {
			return fmt.Errorf("pattern: %w", err)
		}
	}

	if len(v.Type.More) > 0 {
		s.splitTypes(append([]DataType{s.Type}, v.Type.More...))
	}

	s.migrateNullable("x-nullable")

	return nil
}

// splitTypes makes s, of any of types, an anyOf of one schema per type, which says the same: a keyword for instances of
// one type goes to the schema of that type, and the others stay on s. Where s is nullable, null is one more.
//
// See https://json-schema.org/draft/2020-12/json-schema-core#section-7.6.1.
func (s *Schema) splitTypes(types []DataType) {
	if slices.Contains(types, TypeNumber) { // which includes every integer
		types = slices.DeleteFunc(types, func(t DataType) bool { return t == TypeInteger })
	}

	if len(types) == 1 {
		s.Type = types[0]
		return
	}

	alts := make(SchemaList, 0, len(types)+1)
	for _, t := range types {
		alts = append(alts, &Schema{Type: t})
	}

	s.moveKeywords(alts)

	if s.Nullable {
		alts = append(alts, &Schema{Type: TypeNull})
	}

	s.Type, s.Nullable = "", false

	if len(s.AnyOf) > 0 { // both must hold
		s.AllOf = append(s.AllOf, &Schema{AnyOf: alts})
		return
	}

	s.AnyOf = alts
}

// moveKeywords moves each keyword for instances of one type from s to the schema among alts of that type. One that suits
// none of them goes to the first, where Validate reports it.
func (s *Schema) moveKeywords(alts SchemaList) {
	of := func(types ...DataType) *Schema {
		if i := slices.IndexFunc(alts, func(a *Schema) bool { return slices.Contains(types, a.Type) }); i >= 0 {
			return alts[i]
		}

		return alts[0]
	}

	n := of(TypeNumber, TypeInteger)
	n.Min, n.Max, n.ExclusiveMin, n.ExclusiveMax, n.MultipleOf = s.Min, s.Max, s.ExclusiveMin, s.ExclusiveMax, s.MultipleOf
	s.Min, s.Max, s.ExclusiveMin, s.ExclusiveMax, s.MultipleOf = nil, nil, nil, nil, nil

	str := of(TypeString)
	str.MinLength, str.MaxLength, str.Pattern = s.MinLength, s.MaxLength, s.Pattern
	str.ContentMediaType, str.ContentEncoding = s.ContentMediaType, s.ContentEncoding
	s.MinLength, s.MaxLength, s.Pattern, s.ContentMediaType, s.ContentEncoding = 0, nil, nil, "", ""

	if p, rest, ok := s.uncompiledPattern(); ok {
		str.setUncompiledPattern(p)

		s.Extensions = rest
	}

	arr := of(TypeArray)
	arr.MinItems, arr.MaxItems, arr.UniqueItems, arr.PrefixItems, arr.Items = s.MinItems, s.MaxItems, s.UniqueItems, s.PrefixItems, s.Items
	s.MinItems, s.MaxItems, s.UniqueItems, s.PrefixItems, s.Items = 0, nil, false, nil, nil

	obj := of(TypeObject)
	obj.Properties, obj.Required, obj.AdditionalProperties = s.Properties, s.Required, s.AdditionalProperties
	obj.MaxProperties, obj.PropertyNames = s.MaxProperties, s.PropertyNames
	s.Properties, s.Required, s.AdditionalProperties, s.MaxProperties, s.PropertyNames = nil, nil, nil, nil, nil

	suited := false

	for _, a := range alts {
		a.Format = s.Format
		if a.validateFormat() != nil {
			a.Format = ""
			continue
		}

		suited = true
	}

	if !suited {
		alts[0].Format = s.Format
	}

	s.Format = ""
}

// migrateNullable turns the boolean keyword name into how JSON Schema 2020-12 allows null: a type of [X, "null"], or
// null as an alternative of its own. It is either x-nullable, the extension of Swagger 2.0 tools, or the nullable of
// OpenAPI 3.0. False is the default and dropped; a value other than a boolean is left as it is.
//
// OpenAPI 3.0.3 gives nullable no effect without a type beside it, but a document that has it there means it.
//
// See https://spec.openapis.org/oas/v3.1.0#data-types, https://spec.openapis.org/oas/v3.0.3#schema-nullable and
// https://json-schema.org/draft/2020-12/json-schema-validation#name-type.
func (s *Schema) migrateNullable(name string) {
	val, rest, ok := takeExtension(s.Extensions, name)
	if !ok {
		return
	}

	var nullable bool
	if err := json.Unmarshal(val, &nullable); err != nil {
		return
	}

	s.Extensions = rest

	if !nullable {
		return
	}

	null := &Schema{Type: TypeNull}

	switch {
	case s.Type == TypeNull:
	case len(s.AllOf) > 0: // null must satisfy those too, so it is an alternative to all s demands
		s.AnyOf = SchemaList{s.takeAssertions(), null}
	case s.Type != "":
		s.Nullable = true
	case s.Ref != nil:
		s.AnyOf = SchemaList{{Ref: s.Ref}, null}
		s.Ref = nil
	case len(s.OneOf) > 0:
		s.OneOf = append(s.OneOf, null)
	case len(s.AnyOf) > 0:
		s.AnyOf = append(s.AnyOf, null)
	}
	// a schema of no type and no alternatives allows null already
}

// takeAssertions moves what s demands of a value to the schema it returns, leaving s what only describes it. An allOf
// of one schema and nothing more is that schema.
func (s *Schema) takeAssertions() *Schema {
	a := *s
	a.Title, a.Description, a.Default, a.Example, a.Examples, a.Extensions = "", "", nil, nil, nil, nil
	a.Deprecated, a.ReadOnly, a.WriteOnly, a.XML, a.idx = false, false, false, nil, 0

	*s = Schema{
		Title: s.Title, Description: s.Description, Default: s.Default, Example: s.Example, Examples: s.Examples,
		Deprecated: s.Deprecated, ReadOnly: s.ReadOnly, WriteOnly: s.WriteOnly, XML: s.XML,
		Extensions: s.Extensions, idx: s.idx,
	}

	if allOf := a.AllOf; len(allOf) == 1 {
		a.AllOf = nil
		if reflect.ValueOf(a).IsZero() {
			return allOf[0]
		}

		a.AllOf = allOf
	}

	return &a
}

// MarshalJSONTo marshals a schema, writing a nullable Type X as [X, "null"].
func (s *Schema) MarshalJSONTo(enc *jsontext.Encoder) error {
	v := &schemaJSON{
		Title:        s.Title,
		Description:  s.Description,
		Type:         schemaType{Type: s.Type, Nullable: s.Nullable},
		schemaFields: (*schemaFields)(s),
	}
	if s.Ref != nil {
		v.Ref = s.Ref.Identifier
	}

	return json.MarshalEncode(enc, v)
}
