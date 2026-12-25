package sharedreviewapi

import (
	"maps"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func routeCalls(slug, resumeID, reviewID, commentID, blockID string) map[string]call {
	owner := "/api/v1/resumes/" + resumeID + "/reviews"
	match := map[string]string{"If-Match": `"r1"`}
	return map[string]call{
		"read target":     {method: http.MethodGet, path: targetPath(slug)},
		"save":            saveCall(slug),
		"list written":    {method: http.MethodGet, path: "/api/v1/reviews"},
		"read written":    {method: http.MethodGet, path: "/api/v1/reviews/" + reviewID},
		"delete written":  {method: http.MethodDelete, path: "/api/v1/reviews/" + reviewID},
		"counts":          {method: http.MethodGet, path: "/api/v1/review-counts"},
		"list received":   {method: http.MethodGet, path: owner},
		"mark seen":       {method: http.MethodPost, path: owner + "/seen", body: `{"reviews":[{"id":"` + reviewID + `","revision":"1"}]}`},
		"delete received": {method: http.MethodDelete, path: owner + "/" + reviewID},
		"resolve":         {method: http.MethodPatch, path: owner + "/" + reviewID + "/comments/" + commentID, body: `{"resolved":true}`, header: match},
		"block":           {method: http.MethodPost, path: owner + "/" + reviewID + "/block"},
		"list blocks":     {method: http.MethodGet, path: "/api/v1/review-blocks"},
		"delete block":    {method: http.MethodDelete, path: "/api/v1/review-blocks/" + blockID},
	}
}

func TestAccess_EveryRouteNeedsASession(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.account(t), f.account(t)
	resume := f.resume(t, owner)
	review := f.save(t, resume.slug, writer)
	calls := routeCalls(resume.slug, resume.id.String(), review.ID.String(), review.Comments[0].ID.String(), uuid.NewString())
	if len(calls) != len(registeredRoutes()) {
		t.Fatalf("%d calls cover %d routes", len(calls), len(registeredRoutes()))
	}
	random := routeCalls("missing-slug", uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString())
	for name, request := range calls {
		got := f.do(t, request, nil)
		if got.Code != http.StatusUnauthorized || errorCode(t, got) != "session_required" {
			t.Errorf("%s without a session = %d %s", name, got.Code, got.Body.String())
		}
		if missing := f.do(t, random[name], nil); dump(t, got) != dump(t, missing) {
			t.Errorf("%s without a session tells a stored review from a missing one", name)
		}
	}
}

func TestAccess_WritesNeedTheCSRFToken(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.account(t), f.account(t)
	resume := f.resume(t, owner)
	review := f.save(t, resume.slug, writer)
	for name, request := range routeCalls(resume.slug, resume.id.String(), review.ID.String(), review.Comments[0].ID.String(), uuid.NewString()) {
		if request.method == http.MethodGet {
			continue
		}
		header := map[string]string{"X-CSRF-Token": "wrong"}
		for key, value := range request.header {
			header[key] = value
		}
		request.header = header
		if got := f.do(t, request, &owner); got.Code != http.StatusForbidden || errorCode(t, got) != "csrf_rejected" {
			t.Errorf("%s with a wrong token = %d %s", name, got.Code, got.Body.String())
		}
	}
}

func TestAccess_WritesRefuseAnotherMediaType(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.account(t), f.account(t)
	resume := f.resume(t, owner)
	review := f.save(t, resume.slug, writer)
	for name, request := range routeCalls(resume.slug, resume.id.String(), review.ID.String(), review.Comments[0].ID.String(), uuid.NewString()) {
		if request.method == http.MethodGet {
			continue
		}
		for _, mediaType := range []string{"text/plain", "multipart/form-data; boundary=x"} {
			header := maps.Clone(request.header)
			if header == nil {
				header = map[string]string{}
			}
			header["Content-Type"] = mediaType
			got := f.do(t, call{method: request.method, path: request.path, body: `{}`, header: header}, &owner)
			if got.Code != http.StatusBadRequest || errorCode(t, got) != "request_invalid" {
				t.Errorf("%s as %s = %d %s", name, mediaType, got.Code, got.Body.String())
			}
		}
	}
	if got := f.do(t, call{method: http.MethodGet, path: "/api/v1/reviews/" + review.ID.String()}, &writer); got.Code != http.StatusOK {
		t.Fatalf("the review after every refusal = %d", got.Code)
	}
}

func TestAccess_OtherMethodsAreRefused(t *testing.T) {
	f := newFixture(t)
	owner := f.account(t)
	calls := routeCalls("missing-slug", uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString())
	readable := map[string]bool{}
	for _, request := range calls {
		if request.method == http.MethodGet {
			readable[request.path] = true
		}
	}
	for name, request := range calls {
		if !readable[request.path] {
			if got := f.do(t, call{method: http.MethodHead, path: request.path}, &owner); got.Code != http.StatusMethodNotAllowed {
				t.Errorf("HEAD on %s = %d", name, got.Code)
			}
		}
		if got := f.do(t, call{method: http.MethodOptions, path: request.path}, nil); got.Code != http.StatusMethodNotAllowed || errorCode(t, got) != "method_not_allowed" {
			t.Errorf("OPTIONS on %s = %d %s", name, got.Code, got.Body.String())
		}
	}
}

func TestAccess_OtherAccountsReachNothing(t *testing.T) {
	f := newFixture(t)
	owner, writer, stranger := f.account(t), f.account(t), f.account(t)
	resume := f.resume(t, owner)
	review := f.save(t, resume.slug, writer)
	f.exec(t, "INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) VALUES ($1, $2, 'Blocked', now())", owner.user.ID, stranger.user.ID)
	var blockID uuid.UUID
	if err := f.pool.QueryRow(t.Context(), "SELECT id FROM review_blocks WHERE owner_id = $1", owner.user.ID).Scan(&blockID); err != nil {
		t.Fatal(err)
	}
	stored := routeCalls(resume.slug, resume.id.String(), review.ID.String(), review.Comments[0].ID.String(), blockID.String())
	missing := routeCalls("missing-slug", uuid.NewString(), uuid.NewString(), uuid.NewString(), uuid.NewString())
	const reviewAbsent, resumeAbsent = "review_not_found", "resume_not_found"
	for _, side := range []struct {
		name string
		as   account
		want map[string]string
	}{
		{"a third account", stranger, map[string]string{
			"read written": reviewAbsent, "delete written": reviewAbsent, "delete block": reviewAbsent,
			"list received": resumeAbsent, "mark seen": resumeAbsent, "delete received": resumeAbsent, "resolve": resumeAbsent, "block": resumeAbsent,
		}},
		{"the writer on the owner's side", writer, map[string]string{
			"delete block": reviewAbsent, "list received": resumeAbsent, "mark seen": resumeAbsent,
			"delete received": resumeAbsent, "resolve": resumeAbsent, "block": resumeAbsent,
		}},
		{"the owner on the writer's side", owner, map[string]string{"read written": reviewAbsent, "delete written": reviewAbsent}},
	} {
		for name, code := range side.want {
			got := f.do(t, stored[name], &side.as)
			if got.Code != http.StatusNotFound || errorCode(t, got) != code {
				t.Errorf("%s: %s = %d %s, want 404 %s", side.name, name, got.Code, got.Body.String(), code)
			}
			if absent := f.do(t, missing[name], &side.as); dump(t, got) != dump(t, absent) {
				t.Errorf("%s: %s answers %q for a stored ID and %q for a missing one", side.name, name, got.Body.String(), absent.Body.String())
			}
		}
	}
	for _, name := range []string{"list written", "counts", "list blocks"} {
		if got := f.do(t, stored[name], &stranger); got.Code != http.StatusOK || strings.TrimSpace(got.Body.String()) != `{"data":[]}` {
			t.Errorf("a third account: %s = %d %s, want an empty list", name, got.Code, got.Body.String())
		}
	}
	if got := f.do(t, stored["read written"], &writer); got.Code != http.StatusOK || got.Header().Get("Cache-Control") != "no-store, no-transform" {
		t.Fatalf("the writer's read after every refusal = %d %v", got.Code, got.Header())
	}
}

func TestAccess_MissingReviewAndCommentOnAnOwnedResume(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.account(t), f.account(t)
	resume, sibling := f.resume(t, owner), f.resume(t, owner)
	review := f.save(t, resume.slug, writer)
	comment := review.Comments[0].ID.String()
	want := ""
	for name, request := range map[string]call{
		"missing review":  routeCalls("", resume.id.String(), uuid.NewString(), comment, "")["resolve"],
		"missing comment": routeCalls("", resume.id.String(), review.ID.String(), uuid.NewString(), "")["resolve"],
		"another resume":  routeCalls("", sibling.id.String(), review.ID.String(), comment, "")["resolve"],
	} {
		got := f.do(t, request, &owner)
		if got.Code != http.StatusNotFound || errorCode(t, got) != "review_not_found" {
			t.Errorf("%s = %d %s", name, got.Code, got.Body.String())
		}
		if want == "" {
			want = dump(t, got)
		}
		if dump(t, got) != want {
			t.Errorf("%s answers differently", name)
		}
	}
}
