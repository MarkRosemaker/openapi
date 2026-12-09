package openapi_test

import (
	"testing"

	"github.com/MarkRosemaker/openapi"
)

func TestServerVariable_Validate(t *testing.T) {
	t.Parallel()

	t.Run("empty", func(t *testing.T) {
		t.Parallel()

		sv := openapi.ServerVariable{}
		if err := sv.Validate(); err == nil {
			t.Fatal("expected error")
		} else if want := "default is required"; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})

	t.Run("empty enum array", func(t *testing.T) {
		t.Parallel()

		sv := openapi.ServerVariable{Enum: []string{}}
		if err := sv.Validate(); err == nil {
			t.Fatal("expected error")
		} else if want := "enum array must not be empty"; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})

	t.Run("empty enum array", func(t *testing.T) {
		t.Parallel()

		sv := openapi.ServerVariable{
			Default: "foo",
			Enum:    []string{"bar", "baz"},
		}
		if err := sv.Validate(); err == nil {
			t.Fatal("expected error")
		} else if want := `default value "foo" must exist in the enum's values`; err.Error() != want {
			t.Fatalf("got: %v, want: %v", err, want)
		}
	})
}
