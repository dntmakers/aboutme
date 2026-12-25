package accountapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/sharedreviewapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

const reviewExportHeadroom = 6 * 1024 * 1024

type exportedReviews struct {
	Data struct {
		Resumes []struct {
			ID              uuid.UUID        `json:"id"`
			FeedbackEnabled *bool            `json:"feedbackEnabled"`
			Reviews         []map[string]any `json:"reviews"`
			RemovedReviews  []map[string]any `json:"removedReviews"`
		} `json:"resumes"`
		WrittenReviews []map[string]any `json:"writtenReviews"`
		RemovedReviews []map[string]any `json:"removedReviews"`
		ReviewBlocks   []map[string]any `json:"reviewBlocks"`
	} `json:"data"`
}

func (h *exportTestHarness) exportReviews(t *testing.T) (exportedReviews, string) {
	t.Helper()
	response := h.request(t, http.MethodGet, ExportPath, nil)
	if response.Code != http.StatusOK {
		t.Fatalf("export = %d %s", response.Code, response.Body.String())
	}
	var bundle exportedReviews
	if err := json.Unmarshal(response.Body.Bytes(), &bundle); err != nil {
		t.Fatal(err)
	}
	return bundle, response.Body.String()
}

func (h *exportTestHarness) reviewer(t *testing.T) store.User {
	t.Helper()
	user, err := h.q.CreateUser(h.ctx, store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Private " + uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := h.pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID); err != nil {
			t.Error(err)
		}
	})
	return user
}

func (h *exportTestHarness) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := h.pool.Exec(h.ctx, query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func (h *exportTestHarness) seedReview(t *testing.T, resumeID, writer uuid.UUID, name string, saved time.Time, bodies []string) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := h.pool.QueryRow(h.ctx, `INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
		VALUES ($1, $2, $3, 'slug-seen', $4, $4) RETURNING id`, resumeID, writer, name, saved).Scan(&id); err != nil {
		t.Fatal(err)
	}
	h.exec(t, `INSERT INTO resume_review_comments (review_id, position, section_key, section_type, entry_id, body)
		SELECT $1, n - 1, CASE WHEN n > 1 THEN repeat('k', 36) END, CASE WHEN n > 1 THEN 'certificate' END, CASE WHEN n > 1 THEN uuidv7() END, body
		FROM unnest($2::text[]) WITH ORDINALITY AS item(body, n)`, id, bodies)
	return id
}

func (h *exportTestHarness) seedRemovals(t *testing.T, resumeIDs, writers []uuid.UUID, name, by string, removed time.Time) {
	t.Helper()
	h.exec(t, `INSERT INTO review_removals (id, resume_id, reviewer_id, reviewer_name, removed_by, created_at, removed_at)
		SELECT uuidv7(), resume, writer, $3, $4, $5, $5 FROM unnest($1::uuid[]) AS resume, unnest($2::uuid[]) AS writer`, resumeIDs, writers, name, by, removed)
}

func TestExport_HoldsReviewsOfBothSides(t *testing.T) {
	h := newExportTestHarness(t)
	now := h.service.now()
	mine := h.insertResume(t, "Mine", false, nil)
	h.exec(t, "UPDATE resumes SET slug = $2, live = true, feedback_enabled = true WHERE id = $1", mine.ID, "mine-"+uuid.NewString()[:8])
	other := h.reviewer(t)
	theirs, err := h.q.CreateResume(h.ctx, store.CreateResumeParams{
		UserID: other.ID, Title: "Private title", SchemaVersion: mine.SchemaVersion, PersonalDetails: mine.PersonalDetails, Content: mine.Content, Customization: mine.Customization,
	})
	if err != nil {
		t.Fatal(err)
	}
	received := h.seedReview(t, mine.ID, other.ID, "Visitor", now.Add(-time.Hour), []string{"Overall words", "Section words"})
	written := h.seedReview(t, theirs.ID, h.user.ID, "Me", now.Add(-time.Hour), []string{"My words"})
	expired := h.reviewer(t)
	h.seedReview(t, mine.ID, expired.ID, "Expired visitor", now.Add(-sharedreview.MaxAge), []string{"Old words"})
	h.exec(t, "INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) VALUES ($1, $2, 'Blocked visitor', $3)", h.user.ID, expired.ID, now)

	h.seedRemovals(t, []uuid.UUID{mine.ID}, []uuid.UUID{expired.ID}, "Removed visitor", "owner", now.Add(-time.Hour))
	h.seedRemovals(t, []uuid.UUID{mine.ID}, []uuid.UUID{other.ID}, "Gone visitor", "writer", now.Add(-sharedreview.RemovalAge))
	h.seedRemovals(t, []uuid.UUID{theirs.ID}, []uuid.UUID{h.user.ID}, "Me before", "writer", now.Add(-time.Hour))

	bundle, raw := h.exportReviews(t)
	if len(bundle.Data.Resumes) != 1 || len(bundle.Data.Resumes[0].RemovedReviews) != 1 || len(bundle.Data.RemovedReviews) != 1 || len(bundle.Data.Resumes[0].Reviews) != 1 || len(bundle.Data.WrittenReviews) != 1 || len(bundle.Data.ReviewBlocks) != 1 {
		t.Fatalf("export = %s", raw)
	}
	exported := bundle.Data.Resumes[0]
	if exported.FeedbackEnabled == nil || !*exported.FeedbackEnabled {
		t.Errorf("feedbackEnabled = %v, want true", exported.FeedbackEnabled)
	}
	for name, tc := range map[string]struct {
		got  map[string]any
		want map[string]any
		keys string
	}{
		"received": {exported.Reviews[0], map[string]any{"id": received.String(), "reviewerName": "Visitor"}, "comments createdAt expiresAt id reviewerName revision state updatedAt"},
		"written": {bundle.Data.WrittenReviews[0], map[string]any{"id": written.String(), "reviewerName": "Me", "slug": "slug-seen", "open": false},
			"commentCount comments createdAt expiresAt id open resolvedCount reviewerName revision slug updatedAt"},
		"received removal": {exported.RemovedReviews[0], map[string]any{"reviewerName": "Removed visitor", "removedBy": "owner"}, "createdAt expiresAt id removedAt removedBy reviewerName"},
		"written removal":  {bundle.Data.RemovedReviews[0], map[string]any{"reviewerName": "Me before", "removedBy": "writer"}, "createdAt expiresAt id removedAt removedBy reviewerName"},
		"block":            {bundle.Data.ReviewBlocks[0], map[string]any{"name": "Blocked visitor"}, "createdAt id name"},
	} {
		keys := make([]string, 0, len(tc.got))
		for key := range tc.got {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		if got := strings.Join(keys, " "); got != tc.keys {
			t.Errorf("%s keys = %s, want %s", name, got, tc.keys)
		}
		for key, want := range tc.want {
			if tc.got[key] != want {
				t.Errorf("%s %s = %v, want %v", name, key, tc.got[key], want)
			}
		}
	}
	for _, secret := range []string{other.Email, other.Name, other.ID.String(), expired.Email, expired.ID.String(), "Private title", theirs.ID.String(), "Old words"} {
		if strings.Contains(raw, secret) {
			t.Errorf("export holds %q", secret)
		}
	}
	for _, text := range []string{"Overall words", "Section words", "My words"} {
		if !strings.Contains(raw, text) {
			t.Errorf("export lacks %q", text)
		}
	}
}

func TestExport_NoReviewsAreEmptyLists(t *testing.T) {
	h := newExportTestHarness(t)
	h.insertResume(t, "Mine", false, nil)
	bundle, raw := h.exportReviews(t)
	if bundle.Data.Resumes[0].FeedbackEnabled != nil || !strings.Contains(raw, `"feedbackEnabled":null`) {
		t.Errorf("an unset choice = %s, want null", raw)
	}
	if bundle.Data.Resumes[0].Reviews == nil || bundle.Data.Resumes[0].RemovedReviews == nil || bundle.Data.WrittenReviews == nil || bundle.Data.RemovedReviews == nil || bundle.Data.ReviewBlocks == nil {
		t.Errorf("empty reviews are not lists in %s", raw)
	}
}

func worstReviewBodies() []string {
	bodies := make([]string, sharedreview.MaxCommentsPerSave)
	for i := range bodies {
		size := sharedreview.MaxCommentBytes / len(bodies)
		if i == 0 {
			size += sharedreview.MaxCommentBytes % len(bodies)
		}
		bodies[i] = strings.Repeat(`"`, size)
	}
	return bodies
}

func TestExport_WorstCaseReviewsFitTheRoomTheCapGained(t *testing.T) {
	h := newExportTestHarness(t)
	now := h.service.now()
	name := strings.Repeat("\U0001F600", sharedreview.MaxNameRunes)
	bodies := worstReviewBodies()
	writers := make([]uuid.UUID, sharedreview.MaxBlocks)
	for i := range writers {
		writers[i] = uuid.New()
	}
	h.exec(t, "INSERT INTO users (id, email, name) SELECT id, id::text || '@example.test', 'Writer' FROM unnest($1::uuid[]) AS id", writers)
	defer h.exec(t, "DELETE FROM users WHERE id = ANY($1)", writers)
	for i := range 3 {
		mine := h.insertResume(t, fmt.Sprintf("Mine %d", i), false, nil)
		h.seedRemovals(t, []uuid.UUID{mine.ID}, writers, name, "writer", now)
		for _, writer := range writers[:sharedreview.MaxPerResume] {
			h.seedReview(t, mine.ID, writer, name, now, bodies)
		}
	}
	base := h.insertResumeFor(t, writers)
	h.seedRemovals(t, base, []uuid.UUID{h.user.ID}, name, "writer", now)
	for _, resumeID := range base {
		h.seedReview(t, resumeID, h.user.ID, name, now, bodies)
	}
	h.exec(t, "INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) SELECT $1, id, $3, $4 FROM unnest($2::uuid[]) AS id", h.user.ID, writers, name, now)

	bundle, raw := h.exportReviews(t)
	received, removed := 0, len(bundle.Data.RemovedReviews)
	for _, exported := range bundle.Data.Resumes {
		received += len(exported.Reviews)
		removed += len(exported.RemovedReviews)
	}
	if received != 150 || removed != 650 || len(bundle.Data.WrittenReviews) != 50 || len(bundle.Data.ReviewBlocks) != 200 {
		t.Fatalf("export holds %d received, %d removed, %d written, %d blocks", received, removed, len(bundle.Data.WrittenReviews), len(bundle.Data.ReviewBlocks))
	}
	h.exec(t, "DELETE FROM resume_reviews WHERE reviewer_id = $1 OR resume_id IN (SELECT id FROM resumes WHERE user_id = $1)", h.user.ID)
	h.exec(t, "DELETE FROM review_removals WHERE reviewer_id = $1 OR resume_id IN (SELECT id FROM resumes WHERE user_id = $1)", h.user.ID)
	h.exec(t, "DELETE FROM review_blocks WHERE owner_id = $1", h.user.ID)
	_, without := h.exportReviews(t)
	if added := len(raw) - len(without); added > reviewExportHeadroom {
		t.Fatalf("reviews add %d bytes, more than the %d the cap gained", added, reviewExportHeadroom)
	}
}

func (h *exportTestHarness) insertResumeFor(t *testing.T, writers []uuid.UUID) []uuid.UUID {
	t.Helper()
	rows, err := h.pool.Query(h.ctx, `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
		SELECT owner.id, 'Theirs', model.schema_version, model.personal_details, model.content, model.customization
		FROM unnest($2::uuid[]) AS owner(id), (SELECT * FROM resumes WHERE user_id = $1 LIMIT 1) AS model RETURNING id`, h.user.ID, writers[:sharedreview.MaxPerWriter])
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err = rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil || len(ids) != sharedreview.MaxPerWriter {
		t.Fatalf("inserted %d resumes: %v", len(ids), err)
	}
	return ids
}

func TestExportReviews_UseTheRouteShapes(t *testing.T) {
	t.Parallel()
	raw, err := json.Marshal(exportData{
		Resumes:        []exportResume{{Reviews: sharedreviewapi.Map(nil, sharedreviewapi.ReceivedOf), RemovedReviews: sharedreviewapi.Map(nil, sharedreviewapi.RemovedOf)}},
		RemovedReviews: sharedreviewapi.Map(nil, sharedreviewapi.RemovedOf),
		WrittenReviews: sharedreviewapi.Map(nil, sharedreviewapi.WrittenOf), ReviewBlocks: sharedreviewapi.Map(nil, sharedreviewapi.BlockOf),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"reviews":[]`, `"writtenReviews":[]`, `"removedReviews":[]`, `"reviewBlocks":[]`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("empty export = %s, want %s", raw, want)
		}
	}
}
