package openapi_test

import (
	"encoding/json/jsontext"
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func TestOAuthFlows_Validate_Error(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		c   openapi.OAuthFlows
		err string
	}{
		{openapi.OAuthFlows{
			Implicit: &openapi.OAuthFlowImplicit{},
		}, `implicit.authorizationUrl is required`},
		{openapi.OAuthFlows{
			Password: &openapi.OAuthFlowPassword{},
		}, `password.tokenUrl is required`},
		{openapi.OAuthFlows{
			ClientCredentials: &openapi.OAuthFlowClientCredentials{},
		}, `clientCredentials.tokenUrl is required`},
		{openapi.OAuthFlows{
			AuthorizationCode: &openapi.OAuthFlowAuthorizationCode{},
		}, `authorizationCode.authorizationUrl is required`},
		{openapi.OAuthFlows{
			Extensions: jsontext.Value(`{"foo": "bar"}`),
		}, `foo: unknown field or extension without "x-" prefix`},
	} {
		t.Run(tc.err, func(t *testing.T) {
			t.Parallel()

			if err := tc.c.Validate(); err == nil || err.Error() != tc.err {
				t.Fatalf("want: %s, got: %s", tc.err, err)
			}
		})
	}
}
