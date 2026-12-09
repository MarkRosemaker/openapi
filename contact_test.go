package openapi_test

import (
	"net/url"
	"testing"

	"github.com/MarkRosemaker/openapi"
	"github.com/go-api-libs/types"
)

func TestContact_Validate(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		c := openapi.Contact{}
		if err := c.Validate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("fix URL", func(t *testing.T) {
		t.Parallel()

		c := openapi.Contact{URL: &url.URL{Host: "example.com"}}

		if err := c.Validate(); err != nil {
			t.Fatal(err)
		}

		if want := "https://example.com"; c.URL.String() != want {
			t.Fatalf("url not fixed, want: %q, got: %q", want, c.URL)
		}
	})

	t.Run("valid email", func(t *testing.T) {
		t.Parallel()

		c := openapi.Contact{Email: types.Email("max@example.com")}

		if err := c.Validate(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("invalid email", func(t *testing.T) {
		t.Parallel()

		c := openapi.Contact{Email: types.Email("max[at]example.com")}

		if err := c.Validate(); err == nil {
			t.Fatal("expected error")
		} else if want := `email: invalid email: "max[at]example.com"`; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})

	t.Run("invalid extension", func(t *testing.T) {
		t.Parallel()

		c := openapi.Contact{Extensions: openapi.Extensions(`{"foo":"bar"}`)}

		if err := c.Validate(); err == nil {
			t.Fatal("expected error")
		} else if want := `foo: ` + openapi.ErrUnknownField.Error(); err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})
}
