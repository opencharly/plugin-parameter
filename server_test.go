package parameter

import (
	"reflect"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestABindingHoldsTheNameAlone(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	for _, need := range []spec.BindNeed{
		{Type: "parameter", Name: "size", Config: spec.Opaque{}},
		{Type: "parameter", Name: "size", Config: spec.Opaque{"one_of": []any{"small"}}},
	} {
		got, failed := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{Need: need, Provided_by: "web", Deployment: "web"})
		if want := (spec.Opaque{"parameter": map[string]any{}, "name": string(need.Name)}); failed != "" || !reflect.DeepEqual(got, want) {
			t.Errorf("with %v: bound %v, error %q, want %v", need.Config, got, failed, want)
		}
	}
}
