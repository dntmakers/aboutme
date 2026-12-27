package sharedreviewapi

import (
	"log/slog"
	"net/http"
	"testing"

	"danny.vn/aboutme/apps/server/internal/api"
)

func TestUnavailable_EveryRefusalLooksTheSame(t *testing.T) {
	f := newFixture(t)
	owner, writer := f.account(t), f.account(t)
	private, gated, off, never := f.resume(t, owner), f.resume(t, owner), f.resume(t, owner), f.resume(t, f.account(t))
	f.exec(t, "UPDATE resumes SET live = false WHERE id = $1", private.id)
	f.exec(t, "UPDATE resumes SET sign_in_to_view = true WHERE id = $1", gated.id)
	f.exec(t, "UPDATE resumes SET feedback_enabled = false WHERE id = $1", off.id)
	f.exec(t, "UPDATE resumes SET feedback_enabled = NULL WHERE id = $1", never.id)
	full, blockingOwner := f.resume(t, f.account(t)), f.account(t)
	f.seedFull(t, full.id)
	blocking := f.resume(t, blockingOwner)
	f.exec(t, "INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) VALUES ($1, $2, 'Blocked', now())", blockingOwner.user.ID, writer.user.ID)

	handler := api.New(slog.New(slog.DiscardHandler), nil, api.Options{}, nil, func(mux *http.ServeMux) { newTestService(t, f.pool, f.sessions).RegisterRoutes(mux) })
	answers := map[string]string{}
	for name, slug := range map[string]string{
		"missing": "missing-slug", "reserved": "showcase", "private": private.slug, "gated": gated.slug, "turned off": off.slug,
		"never chosen": never.slug, "full": full.slug, "blocking": blocking.slug,
	} {
		for operation, request := range map[string]call{"read": {method: http.MethodGet, path: targetPath(slug)}, "save": saveCall(slug)} {
			recorder := newRecorder(handler, newRequest(t, request, &writer))
			if recorder.Code != http.StatusNotFound || errorCode(t, recorder) != "review_unavailable" {
				t.Errorf("%s %s = %d %s, want 404 review_unavailable", operation, name, recorder.Code, recorder.Body.String())
			}
			recorder.Header().Del(api.RequestIDHeader)
			got := dump(t, recorder)
			if answers["any"] == "" {
				answers["any"] = got
			}
			if got != answers["any"] {
				t.Errorf("%s %s = %s, want %s", operation, name, got, answers["any"])
			}
		}
	}
}

func TestUnavailable_ANewReviewOnAnOpenResumeIsNull(t *testing.T) {
	f := newFixture(t)
	resume := f.resume(t, f.account(t))
	writer := f.account(t)
	got := f.do(t, call{method: http.MethodGet, path: targetPath(resume.slug)}, &writer)
	if got.Code != http.StatusOK || got.Body.String() != "{\"data\":{\"review\":null}}\n" {
		t.Fatalf("open target = %d %q", got.Code, got.Body.String())
	}
}
