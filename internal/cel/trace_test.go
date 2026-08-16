package cel_test

import (
	"testing"

	"github.com/kubelens/kubelens/internal/cel"
)

func TestTraceObservedContainerCount(t *testing.T) {
	podObject := map[string]any{
		"object": map[string]any{
			"spec": map[string]any{
				"containers": []any{
					map[string]any{"name": "a"},
					map[string]any{"name": "b"},
				},
				"hostNetwork": false,
			},
		},
	}
	observed := cel.ExtractObservedForTests(podObject, `object.spec.containers.size() <= 5`)
	if observed["containerCount"] != 2 {
		t.Fatalf("containerCount = %v", observed["containerCount"])
	}
}
