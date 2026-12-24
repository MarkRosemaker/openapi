package openapi_test

import (
	"fmt"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

// A reference may point to anything in the document, not only to a component. Each schema here holds a place's name.
const referencedDoc = `{"openapi":"3.1.0","info":{"title":"t","version":"1"},
"paths":{"/a/{id}":{
	"parameters":[{"name":"id","in":"path","required":true,"schema":{"title":"path parameter"}}],
	"post":{
		"parameters":[{"name":"q","in":"query","content":{"application/json":{"schema":{"title":"parameter content"}}}}],
		"requestBody":{"content":{"multipart/form-data":{
			"schema":{"title":"body"},
			"encoding":{"f":{"headers":{"X-F":{"schema":{"title":"encoding header"}}}}}
		}}},
		"responses":{"200":{"description":"ok",
			"headers":{"X~R":{"schema":{"title":"header"}}},
			"content":{"application/json":{"schema":{
				"properties":{"p/q":{"items":{"title":"property items"}}},
				"allOf":[{"title":"all of"}],
				"additionalProperties":{"title":"additional"}
			}}}
		}},
		"callbacks":{"done":{"{$request.body#/url}":{"post":{
			"responses":{"200":{"description":"ok","content":{"a/b":{"schema":{"title":"callback"}}}}}
		}}}}
	}
}},
"webhooks":{"new":{"post":{"requestBody":{"content":{"a/b":{"schema":{"title":"webhook"}}}}}}},
"components":{"schemas":{"Pet":{"properties":{"tag":{"title":"component property"}}}, "R":{"$ref":%q}}}}`

func TestResolve_Anywhere(t *testing.T) {
	t.Parallel()

	const op = "#/paths/~1a~1{id}/post/"

	for ref, title := range map[string]string{
		"#/paths/~1a~1{id}/parameters/0/schema":                                              "path parameter",
		"#/paths/~1a~1%7Bid%7D/parameters/0/schema":                                          "path parameter",
		op + "parameters/0/content/application~1json/schema":                                 "parameter content",
		op + "requestBody/content/multipart~1form-data/schema":                               "body",
		op + "requestBody/content/multipart~1form-data/encoding/f/headers/X-F/schema":        "encoding header",
		op + "responses/200/headers/X~0R/schema":                                             "header",
		op + "responses/200/content/application~1json/schema/properties/p~1q/items":          "property items",
		op + "responses/200/content/application~1json/schema/allOf/0":                        "all of",
		op + "responses/200/content/application~1json/schema/additionalProperties":           "additional",
		op + "callbacks/done/{$request.body%23~1url}/post/responses/200/content/a~1b/schema": "callback",
		"#/webhooks/new/post/requestBody/content/a~1b/schema":                                "webhook",
		"#/components/schemas/Pet/properties/tag":                                            "component property",
	} {
		t.Run(title, func(t *testing.T) {
			t.Parallel()

			doc, err := openapi.LoadFromDataJSON(fmt.Appendf(nil, referencedDoc, ref))
			if err != nil {
				t.Fatal(err)
			}

			if got := doc.Components.Schemas["R"].Ref; got.Value.Title != title || got.Identifier != ref {
				t.Errorf("%s: got %q at %q, want %q", ref, got.Value.Title, got.Identifier, title)
			}
		})
	}
}

// A parameter and a response of one path used by another, as a tool writes that keeps a shared object where it first is.
func TestResolve_OtherPath(t *testing.T) {
	t.Parallel()

	doc, err := openapi.LoadFromDataJSON([]byte(`{"openapi":"3.1.0","info":{"title":"t","version":"1"},"paths":{
		"/a/{id}":{"get":{
			"parameters":[{"name":"id","in":"path","required":true,"schema":{"type":"string"}}],
			"responses":{"200":{"description":"ok"}}
		}},
		"/b/{id}":{"get":{
			"parameters":[{"$ref":"#/paths/~1a~1%7Bid%7D/get/parameters/0"}],
			"responses":{"200":{"$ref":"#/paths/~1a~1%7Bid%7D/get/responses/200"}}
		}}
	}}`))
	if err != nil {
		t.Fatal(err)
	}

	a, b := doc.Paths["/a/{id}"].Get, doc.Paths["/b/{id}"].Get
	if b.Parameters[0].Value != a.Parameters[0].Value || b.Responses["200"].Value != a.Responses["200"].Value {
		t.Error("the references do not point to the objects of the other path")
	}

	if err := doc.Validate(); err != nil {
		t.Error(err)
	}
}
