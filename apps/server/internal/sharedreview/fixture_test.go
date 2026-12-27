package sharedreview

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/testutil"
)

type fixture struct {
	pool    *store.Pool
	q       *store.Queries
	service *Service
	resumes *resume.Store
	clock   time.Time
}

type target struct {
	owner uuid.UUID
	id    uuid.UUID
	slug  string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool, err := store.NewPool(t.Context(), testutil.RequireMigratedTestDatabaseURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close(context.Background()) })
	projector := docmigrate.NewIdentityProjector()
	f := &fixture{pool: pool, q: store.New(pool), resumes: resume.NewStore(pool, projector), clock: time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)}
	f.service, err = New(pool, projector, func() time.Time { return f.clock })
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
}

func (f *fixture) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var count int
	if err := f.pool.QueryRow(t.Context(), query, args...).Scan(&count); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return count
}

func (f *fixture) user(t *testing.T) uuid.UUID {
	t.Helper()
	user, err := f.q.CreateUser(t.Context(), store.CreateUserParams{Email: uuid.NewString() + "@example.test", Name: "Account name"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := f.pool.Exec(context.Background(), "DELETE FROM users WHERE id = $1", user.ID); err != nil {
			t.Error(err)
		}
	})
	return user.ID
}

func (f *fixture) open(t *testing.T, owner uuid.UUID) target {
	t.Helper()
	created, err := f.resumes.Create(t.Context(), owner, "Reviewed", reviewedResume(t))
	if err != nil {
		t.Fatal(err)
	}
	slug := "review-" + uuid.NewString()[:8]
	f.exec(t, "UPDATE resumes SET slug = $2, live = true, feedback_enabled = true WHERE id = $1", created.ID, slug)
	return target{owner: owner, id: created.ID, slug: slug}
}

func note(body string) Draft {
	return Draft{ReviewerName: "Typed name", Comments: []DraftComment{{Anchor: firstEntry(), Body: body}, {Body: "Overall"}}}
}

func firstEntry() *AnchorRef { return entryRef("projects", shownEntry) }

func (f *fixture) save(t *testing.T, writer uuid.UUID, slug string, draft Draft, match Precondition) Written {
	t.Helper()
	written, err := f.service.Save(t.Context(), writer, slug, draft, match)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	return written
}

func (f *fixture) seedReviews(t *testing.T, resumeID uuid.UUID, count int, created, updated time.Time) {
	t.Helper()
	for range count {
		f.seedReview(t, resumeID, f.user(t), created, updated)
	}
}

func (f *fixture) seedReview(t *testing.T, resumeID, writer uuid.UUID, created, updated time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := f.pool.QueryRow(t.Context(), `WITH review AS (
		INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
		VALUES ($1, $2, 'Seeded', 'seeded-slug', $3, $4) RETURNING id
	), comment AS (
		INSERT INTO resume_review_comments (review_id, position, body) SELECT id, 0, 'Seeded' FROM review
	) SELECT id FROM review`, resumeID, writer, created, updated).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func create() Precondition { return Precondition{Create: true} }

func at(revision int64) Precondition { return Precondition{Revision: revision} }
