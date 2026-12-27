package mcpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/sharedreviewapi"
)

func TestSharedReview_ResumeStateDropsTheSetting(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"true", "false", "null"} {
		data, err := responseData([]byte(`{"data":{"id":"a","revision":"1","feedbackEnabled":` + value + `}}`))
		if err != nil {
			t.Fatal(err)
		}
		if _, present := data["feedbackEnabled"]; present || data["revision"] != "1" {
			t.Fatalf("state = %v, want only the feedback setting removed", data)
		}
	}
}

func TestSharedReview_NoToolNamesOrTakesAReview(t *testing.T) {
	h := newProjectToolHarness(t, projectToolAllScopes)
	listed, err := startProjectToolServer(t, h).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range listed.Tools {
		raw, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		var schema any
		if err = json.Unmarshal(raw, &schema); err != nil {
			t.Fatal(err)
		}
		for _, name := range append(projectToolSchemaPropertyNames(schema), tool.Name) {
			if strings.Contains(strings.ToLower(name), "review") {
				t.Errorf("tool %q exposes %q", tool.Name, name)
			}
		}
	}
}

func TestSharedReview_NoToolResultCarriesAReviewOrTheSetting(t *testing.T) {
	w := newProjectToolWorld(t, projectToolAllScopes)
	const secret = "A private comment"
	if _, err := w.h.pool.Exec(t.Context(), `UPDATE resumes SET slug = $2, live = true, feedback_enabled = true WHERE id = $1`,
		w.resume.ID, "agent-"+uuid.NewString()[:8]); err != nil {
		t.Fatal(err)
	}
	if _, err := w.h.pool.Exec(t.Context(), `WITH review AS (
		INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
		VALUES ($1, $2, 'Private typed name', 'agent-slug', now(), now()) RETURNING id
	) INSERT INTO resume_review_comments (review_id, position, body) SELECT id, 0, $3 FROM review`, w.resume.ID, w.other, secret); err != nil {
		t.Fatal(err)
	}
	revision := w.resume.Revision
	write := func(arguments map[string]any) map[string]any {
		arguments["idempotency_key"], arguments["resume_id"], arguments["revision"] = uuid.NewString(), w.resume.ID.String(), strconv.FormatInt(revision, 10)
		revision++
		return arguments
	}
	for _, call := range []struct {
		tool      string
		arguments func() map[string]any
	}{
		{"list_resumes", func() map[string]any { return map[string]any{} }},
		{"get_resume", func() map[string]any { return map[string]any{"resume_id": w.resume.ID.String()} }},
		{"list_projects", func() map[string]any { return map[string]any{} }},
		{"get_project", func() map[string]any { return map[string]any{"project_id": w.atlas.ID.String()} }},
		{"create_resume", func() map[string]any { return map[string]any{"idempotency_key": uuid.NewString(), "title": "Second"} }},
		{"update_resume_metadata", func() map[string]any { return write(map[string]any{"title": "Renamed"}) }},
		{"update_section", func() map[string]any {
			return write(map[string]any{"section_key": projectToolSectionKey, "display_name": "Work"})
		}},
		{"link_project", func() map[string]any { return write(map[string]any{"project_id": w.beacon.ID.String()}) }},
		{"refresh_project_entry", func() map[string]any { return write(map[string]any{"entry_id": w.linkedEntry}) }},
		{"delete_entry", func() map[string]any {
			return write(map[string]any{"section_key": projectToolSectionKey, "entry_id": w.plainEntry})
		}},
	} {
		raw := string(requireProjectToolSuccess(t, w.session, call.tool, call.arguments()))
		for _, forbidden := range []string{"feedbackEnabled", "reviews", secret, "Private typed name"} {
			if strings.Contains(raw, forbidden) {
				t.Errorf("%s returned %q in %s", call.tool, forbidden, raw)
			}
		}
	}
}

func TestSharedReview_ABearerTokenReachesNoRoute(t *testing.T) {
	h := newProjectToolHarness(t, projectToolAllScopes)
	raw, _ := h.createToken(t, oauthsrv.TokenKindAccess)
	reviews, err := sharedreview.New(h.pool, docmigrate.NewIdentityProjector(), h.clock.Now)
	if err != nil {
		t.Fatal(err)
	}
	pass := func(next http.Handler) http.Handler { return next }
	service, err := sharedreviewapi.New(sharedreviewapi.Dependencies{
		Reviews: reviews, Sessions: auth.NewSessionManager(h.q), PublicOrigin: "https://aboutme.example", ReadLimit: pass, WriteLimit: pass,
	})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	service.RegisterRoutes(mux)
	id := uuid.NewString()
	resume := "/api/v1/resumes/" + id + "/reviews"
	for _, route := range []struct{ method, path string }{
		{"GET", "/api/v1/review-targets/ada-lovelace"}, {"PUT", "/api/v1/review-targets/ada-lovelace"},
		{"GET", "/api/v1/reviews"}, {"GET", "/api/v1/reviews/" + id}, {"DELETE", "/api/v1/reviews/" + id},
		{"GET", "/api/v1/review-counts"}, {"GET", resume}, {"POST", resume + "/seen"}, {"DELETE", resume + "/" + id},
		{"PATCH", resume + "/" + id + "/comments/" + id}, {"POST", resume + "/" + id + "/block"},
		{"GET", "/api/v1/review-blocks"}, {"DELETE", "/api/v1/review-blocks/" + id},
	} {
		request := httptest.NewRequestWithContext(t.Context(), route.method, route.path, strings.NewReader("{}"))
		request.RemoteAddr = "127.0.0.1:3000"
		request.Header.Set("Authorization", "Bearer "+raw)
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusUnauthorized || !strings.Contains(recorder.Body.String(), `"session_required"`) {
			t.Errorf("%s %s = %d %s, want 401 session_required", route.method, route.path, recorder.Code, recorder.Body.String())
		}
	}
}
