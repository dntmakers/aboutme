package auth_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"danny.vn/aboutme/apps/server/internal/auth"
)

func contractBearerByOperation(t *testing.T) map[string]bool {
	t.Helper()
	raw, err := os.ReadFile("../../../../docs/api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err = yaml.Unmarshal(raw, &contract); err != nil {
		t.Fatal(err)
	}
	bearer := map[string]bool{}
	for path, item := range contract.Paths {
		for _, method := range []string{"get", "head", "post", "put", "patch", "delete"} {
			node, present := item[method]
			if !present {
				continue
			}
			var operation struct {
				ID       string                `yaml:"operationId"`
				Security []map[string][]string `yaml:"security"`
			}
			if err = node.Decode(&operation); err != nil {
				t.Fatalf("%s %s: %v", method, path, err)
			}
			bearer[operation.ID] = slices.ContainsFunc(operation.Security, func(alternative map[string][]string) bool {
				_, listed := alternative["nativeBearer"]
				return listed
			})
		}
	}
	return bearer
}

func TestNativeOperations_EveryNameExistsInTheContract(t *testing.T) {
	t.Parallel()
	contract := contractBearerByOperation(t)
	for _, operation := range auth.NativeOperations() {
		if _, present := contract[operation]; !present {
			t.Errorf("the native operation list names %s, which docs/api/openapi.yaml lacks", operation)
		}
	}
}

func TestNativeOperations_MatchTheContractsBearerScheme(t *testing.T) {
	t.Parallel()
	listed := auth.NativeOperations()
	for operation, bearer := range contractBearerByOperation(t) {
		if want := slices.Contains(listed, operation); bearer != want {
			t.Errorf("%s: contract lists nativeBearer = %v, native operation list = %v", operation, bearer, want)
		}
	}
}

func TestRequireOperationSession_SelectsBearerModeByOperationName(t *testing.T) {
	t.Parallel()
	for operation, challenge := range map[string]string{
		"getMe": "Bearer", "listTrackEntries": "Bearer", "acceptProjectProposal": "Bearer",
		"getAccountExport": "", "updateResumeCustomization": "", "unknownOperation": "", "": "",
	} {
		t.Run(operation, func(t *testing.T) {
			t.Parallel()
			handler := auth.RequireOperationSession(auth.NewSessionManager(nil), operation)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("handler ran without a session")
			}))
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			r.Header.Set("Authorization", "Bearer invalid")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, r)
			if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != challenge {
				t.Fatalf("status = %d, WWW-Authenticate = %q, want 401 and %q", rec.Code, rec.Header().Get("WWW-Authenticate"), challenge)
			}
		})
	}
}
