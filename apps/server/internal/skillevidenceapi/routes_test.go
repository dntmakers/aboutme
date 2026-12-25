package skillevidenceapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestRouteInventoryEqualsOpenAPI(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../../docs/api/openapi.yaml")
	if err != nil {
		t.Fatalf("read OpenAPI: %v", err)
	}
	var document struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err = yaml.Unmarshal(raw, &document); err != nil {
		t.Fatalf("decode OpenAPI: %v", err)
	}
	var declared []string
	for path, item := range document.Paths {
		for method, node := range item {
			var operation struct {
				Tags []string `yaml:"tags"`
			}
			if node.Kind != yaml.MappingNode || node.Decode(&operation) != nil {
				continue
			}
			if slices.Contains(operation.Tags, "skillEvidence") {
				declared = append(declared, strings.ToUpper(method)+" /api/v1"+path)
			}
		}
	}
	if want := []string{http.MethodGet + " " + Path}; !slices.Equal(declared, want) {
		t.Fatalf("OpenAPI skill evidence operations = %q, want %q", declared, want)
	}
	mux := http.NewServeMux()
	(&Service{}).RegisterRoutes(mux)
	if _, pattern := mux.Handler(httptest.NewRequestWithContext(t.Context(), http.MethodGet, Path, nil)); pattern != Path {
		t.Fatalf("registered pattern = %q, want %q", pattern, Path)
	}
}
