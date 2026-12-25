package sharedreviewapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"gopkg.in/yaml.v3"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
)

func newRecorder(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestRouteInventoryEqualsOpenAPI(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../../../docs/api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err = yaml.Unmarshal(raw, &document); err != nil {
		t.Fatal(err)
	}
	var declared, registered []string
	for path, operations := range document.Paths {
		if !strings.HasPrefix(path, "/review") && !strings.HasPrefix(path, "/resumes/{id}/reviews") {
			continue
		}
		for _, method := range []string{"get", "head", "put", "post", "patch", "delete"} {
			if _, ok := operations[method]; ok {
				declared = append(declared, strings.ToUpper(method)+" /api/v1"+path)
			}
		}
	}
	for _, route := range registeredRoutes() {
		registered = append(registered, route.Method+" "+route.Pattern)
	}
	slices.Sort(declared)
	slices.Sort(registered)
	if !slices.Equal(registered, declared) {
		t.Fatalf("registered routes = %v, OpenAPI routes = %v", registered, declared)
	}
}

func TestLogs_NameTheRouteAndNoSlugOrID(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	service, err := New(Dependencies{Reviews: &sharedreview.Service{}, Sessions: &auth.SessionManager{}, PublicOrigin: origin, ReadLimit: pass, WriteLimit: pass, Logger: logger})
	if err != nil {
		t.Fatal(err)
	}
	handler := api.New(logger, nil, api.Options{}, nil, service.RegisterRoutes)
	secret := uuid.NewString()
	for name, request := range routeCalls("guessed-slug", secret, secret, secret, secret) {
		logs.Reset()
		recorder := newRecorder(handler, newRequest(t, request, nil))
		got := logs.String()
		if recorder.Code != http.StatusUnauthorized || !strings.Contains(got, "route=") || strings.Contains(got, "guessed-slug") || strings.Contains(got, secret) {
			t.Errorf("%s = %d logged %q, want its route class only", name, recorder.Code, got)
		}
	}
	logs.Reset()
	newRecorder(handler, newRequest(t, call{method: http.MethodGet, path: "/api/v1/review-targets/guessed-slug/more"}, nil))
	if got := logs.String(); !strings.Contains(got, "route=") || strings.Contains(got, "guessed-slug") {
		t.Errorf("an unknown review path logged %q", got)
	}
}

func TestMethods_AnUnknownMethodListsTheKnownOnes(t *testing.T) {
	t.Parallel()
	service, err := New(Dependencies{Reviews: &sharedreview.Service{}, Sessions: &auth.SessionManager{}, PublicOrigin: origin, ReadLimit: pass, WriteLimit: pass})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	service.RegisterRoutes(mux)
	got := newRecorder(mux, newRequest(t, call{method: http.MethodPost, path: targetPath("ada-lovelace")}, nil))
	if got.Code != http.StatusMethodNotAllowed || got.Header().Get("Allow") != "GET, PUT" || errorCode(t, got) != "method_not_allowed" {
		t.Fatalf("POST = %d %v %s", got.Code, got.Header(), got.Body.String())
	}
}

func TestSave_RequestErrorsComeInTheirOrder(t *testing.T) {
	f := newFixture(t)
	writer := f.account(t)
	resume := f.resume(t, f.account(t))
	create := map[string]string{"If-None-Match": "*"}
	for _, tc := range []struct {
		name, slug, body string
		header           map[string]string
		status           int
		code             string
	}{
		{"malformed slug", "A_B", saveBody, create, 400, "request_invalid"},
		{"both preconditions", resume.slug, saveBody, map[string]string{"If-None-Match": "*", "If-Match": `"r1"`}, 400, "request_invalid"},
		{"weak match", resume.slug, saveBody, map[string]string{"If-Match": `W/"r1"`}, 400, "precondition_malformed"},
		{"padded match", resume.slug, saveBody, map[string]string{"If-Match": `"r01"`}, 400, "precondition_malformed"},
		{"match any", resume.slug, saveBody, map[string]string{"If-Match": "*"}, 400, "precondition_malformed"},
		{"none-match revision", resume.slug, saveBody, map[string]string{"If-None-Match": `"r1"`}, 400, "precondition_malformed"},
		{"unknown field", resume.slug, `{"reviewerName":"a","comments":[],"email":"x"}`, create, 400, "request_invalid"},
		{"missing anchor", resume.slug, `{"reviewerName":"a","comments":[{"body":"x"}]}`, create, 400, "request_invalid"},
		{"section type sent", resume.slug, `{"reviewerName":"a","comments":[{"anchor":{"sectionKey":"projects","entryId":null,"sectionType":"work"},"body":"x"}]}`, create, 400, "request_invalid"},
		{"over 32 KiB", resume.slug, saveBody + strings.Repeat(" ", maxSaveBytes), create, 413, "body_too_large"},
		{"no precondition", resume.slug, `{"reviewerName":"","comments":[]}`, nil, 428, "precondition_required"},
		{"text rule before the resume", "missing-slug", `{"reviewerName":"","comments":[]}`, create, 422, "review_invalid"},
		{"unknown anchor", resume.slug, `{"reviewerName":"a","comments":[{"anchor":{"sectionKey":"work","entryId":null},"body":"x"}]}`, create, 422, "review_invalid"},
		{"replacing nothing", resume.slug, saveBody, map[string]string{"If-Match": `"r1"`}, 412, "review_changed"},
	} {
		got := f.do(t, call{method: http.MethodPut, path: targetPath(tc.slug), body: tc.body, header: tc.header}, &writer)
		if got.Code != tc.status || errorCode(t, got) != tc.code {
			t.Errorf("%s = %d %s, want %d %s", tc.name, got.Code, got.Body.String(), tc.status, tc.code)
		}
	}
	got := f.do(t, call{method: http.MethodPut, path: targetPath(resume.slug), header: create,
		body: `{"reviewerName":"a","comments":[{"anchor":null,"body":"see https://private.example"}]}`}, &writer)
	want := `{"error":{"code":"review_invalid","message":"review is not valid","details":{"issues":[{"path":"comments[0].body","code":"link_not_allowed","message":"links are not allowed"}]}}}`
	if strings.TrimSpace(got.Body.String()) != want {
		t.Errorf("issue body = %s, want %s", got.Body.String(), want)
	}
}

func TestSave_ThirtyAnHourForEachAccount(t *testing.T) {
	f := newFixture(t)
	first, second := f.account(t), f.account(t)
	request := call{method: http.MethodPut, path: targetPath("missing-slug"), body: saveBody, header: map[string]string{"If-None-Match": "*"}}
	for i := range sharedreview.SavesPerHour {
		if got := f.do(t, request, &first); got.Code != http.StatusNotFound {
			t.Fatalf("save %d = %d %s", i+1, got.Code, got.Body.String())
		}
	}
	if got := f.do(t, request, &first); got.Code != http.StatusTooManyRequests || errorCode(t, got) != "rate_limited" || got.Header().Get("Retry-After") == "" {
		t.Fatalf("save over the limit = %d %v %s", got.Code, got.Header(), got.Body.String())
	}
	if got := f.do(t, request, &second); got.Code != http.StatusNotFound {
		t.Fatalf("another account's save = %d", got.Code)
	}
	if got := f.do(t, call{method: http.MethodGet, path: "/api/v1/reviews"}, &first); got.Code != http.StatusOK {
		t.Fatalf("a read after the save limit = %d", got.Code)
	}
}

func TestOwnerWrites_RequestErrors(t *testing.T) {
	f := newFixture(t)
	owner := f.account(t)
	resume := f.resume(t, owner)
	path := "/api/v1/resumes/" + resume.id.String() + "/reviews"
	id := uuid.NewString()
	many, err := json.Marshal(map[string]any{"reviews": slices.Repeat([]map[string]string{{"id": id, "revision": "1"}}, sharedreview.MaxSeenPerRequest+1)})
	if err != nil {
		t.Fatal(err)
	}
	comment := path + "/" + id + "/comments/" + id
	for _, tc := range []struct {
		name   string
		call   call
		status int
		code   string
	}{
		{"malformed resume ID", call{method: "GET", path: "/api/v1/resumes/none/reviews"}, 400, "request_invalid"},
		{"empty seen list", call{method: "POST", path: path + "/seen", body: `{"reviews":[]}`}, 400, "request_invalid"},
		{"long seen list", call{method: "POST", path: path + "/seen", body: string(many)}, 400, "request_invalid"},
		{"seen revision zero", call{method: "POST", path: path + "/seen", body: `{"reviews":[{"id":"` + id + `","revision":"0"}]}`}, 400, "request_invalid"},
		{"seen over 8 KiB", call{method: "POST", path: path + "/seen", body: `{"reviews":[]}` + strings.Repeat(" ", maxOtherBytes)}, 413, "body_too_large"},
		{"resolve without a match", call{method: "PATCH", path: comment, body: `{"resolved":true}`}, 428, "precondition_required"},
		{"resolve with a null", call{method: "PATCH", path: comment, body: `{"resolved":null}`, header: map[string]string{"If-Match": `"r1"`}}, 400, "request_invalid"},
		{"delete with a body", call{method: "DELETE", path: path + "/" + id, body: `{}`}, 400, "request_invalid"},
	} {
		if got := f.do(t, tc.call, &owner); got.Code != tc.status || errorCode(t, got) != tc.code {
			t.Errorf("%s = %d %s, want %d %s", tc.name, got.Code, got.Body.String(), tc.status, tc.code)
		}
	}
}
