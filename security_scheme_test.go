package openapi_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func TestSecurityScheme_Validate(t *testing.T) {
	t.Parallel()

	for _, tc := range []openapi.SecurityScheme{
		{Type: openapi.SecuritySchemeTypeMutualTLS},
		// bearerFormat is OPTIONAL — bearer without it must be valid.
		// See: https://spec.openapis.org/oas/v3.2.0.html#security-scheme-object
		{Type: openapi.SecuritySchemeTypeHTTP, Scheme: "bearer"},
	} {
		if err := tc.Validate(); err != nil {
			t.Fatalf("%#v got error: %s", tc, err)
		}
	}
}

func TestSecurityScheme_Validate_Error(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		ss  openapi.SecurityScheme
		err string
	}{
		{
			openapi.SecurityScheme{},
			`type is required`,
		},
		{
			openapi.SecurityScheme{Type: openapi.SecuritySchemeTypeAPIKey},
			`name is required`,
		},
		{
			openapi.SecurityScheme{
				Name: "api_key",
				Type: openapi.SecuritySchemeTypeAPIKey,
			},
			`in is required`,
		},
		{
			openapi.SecurityScheme{
				Name: "api_key",
				Type: openapi.SecuritySchemeTypeAPIKey,
				In:   "foo",
			},
			`in ("foo") is invalid, must be one of: "query", "header", "cookie"`,
		},
		{
			openapi.SecurityScheme{Type: openapi.SecuritySchemeTypeHTTP},
			`scheme is required`,
		},
		{
			openapi.SecurityScheme{Type: openapi.SecuritySchemeTypeOAuth2},
			`flows is required`,
		},
		{
			openapi.SecurityScheme{
				Type: openapi.SecuritySchemeTypeOAuth2,
				Flows: &openapi.OAuthFlows{
					Implicit: &openapi.OAuthFlowImplicit{},
				},
			},
			`flows.implicit.authorizationUrl is required`,
		},
		{
			openapi.SecurityScheme{
				Type: openapi.SecuritySchemeTypeOpenIDConnect,
			},
			`openIdConnectUrl is required`,
		},
	} {
		t.Run(tc.err, func(t *testing.T) {
			t.Parallel()

			if err := tc.ss.Validate(); err == nil || err.Error() != tc.err {
				t.Fatalf("want: %s, got: %s", tc.err, err)
			}
		})
	}
}
