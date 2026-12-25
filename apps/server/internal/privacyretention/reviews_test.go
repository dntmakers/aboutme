package privacyretention

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

func insertReviewSavedAt(ctx context.Context, t *testing.T, pool *store.Pool, resumeID, writer uuid.UUID, saved time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(ctx, `WITH review AS (
		INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
		VALUES ($1, $2, 'Ada', 'slug', $3, $3) RETURNING id
	), comment AS (
		INSERT INTO resume_review_comments (review_id, position, body) SELECT id, 0, 'Note' FROM review
	) SELECT id FROM review`, resumeID, writer, saved).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestRetainDeletesReviewsOlderThan178Days(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	q := store.New(pool)
	owner := createRetentionUser(ctx, t, q)
	users := []uuid.UUID{owner}
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, users...) })
	var resumeID uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
		VALUES ($1, 'Fixture', $2, '{}', '{}', '{}') RETURNING id`, owner, docmigrate.CurrentVersion).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	cutoff := retentionNow.Add(-178 * 24 * time.Hour)
	before, err := q.GetResumeReviewsBacklog(ctx, cutoff)
	if err != nil {
		t.Fatal(err)
	}
	kept := map[uuid.UUID]bool{}
	for saved, keep := range map[time.Time]bool{cutoff.Add(-5 * time.Second): false, cutoff.Add(-time.Microsecond): false, cutoff: true, retentionNow: true} {
		writer := createRetentionUser(ctx, t, q)
		users = append(users, writer)
		kept[insertReviewSavedAt(ctx, t, pool, resumeID, writer, saved)] = keep
	}
	seeded, err := q.GetResumeReviewsBacklog(ctx, cutoff)
	if err != nil || seeded.Backlog != before.Backlog+2 || seeded.OldestAgeSeconds != max(before.OldestAgeSeconds, 5) {
		t.Fatalf("backlog before=%+v seeded=%+v error=%v", before, seeded, err)
	}
	w, err := New(Config{Pool: pool, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: func() time.Time { return retentionNow }})
	if err != nil {
		t.Fatal(err)
	}
	result, err := w.Retain(ctx)
	if err != nil {
		t.Fatal(err)
	}
	after, err := q.GetResumeReviewsBacklog(ctx, cutoff)
	if err != nil || result.ResumeReviewsDeleted < 2 || result.ResumeReviewsBacklog != after.Backlog || result.ResumeReviewsOldestSeconds != after.OldestAgeSeconds {
		t.Fatalf("sweep result=%+v backlog=%+v error=%v", result, after, err)
	}
	for id, keep := range kept {
		var reviews, comments int
		if err = pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM resume_reviews WHERE id = $1), (SELECT count(*) FROM resume_review_comments WHERE review_id = $1)`, id).Scan(&reviews, &comments); err != nil {
			t.Fatal(err)
		}
		if (reviews == 1) != keep || comments != reviews {
			t.Errorf("review %s: %d rows and %d comments, kept should be %v", id, reviews, comments, keep)
		}
	}
}

func TestDeleteResumeReviewsPageTakesTheOldestFirst(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	q := store.New(pool)
	owner, first, second := createRetentionUser(ctx, t, q), createRetentionUser(ctx, t, q), createRetentionUser(ctx, t, q)
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, owner, first, second) })
	var resumeID uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
		VALUES ($1, 'Fixture', $2, '{}', '{}', '{}') RETURNING id`, owner, docmigrate.CurrentVersion).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC)
	newer := insertReviewSavedAt(ctx, t, pool, resumeID, first, cutoff.Add(-time.Hour))
	insertReviewSavedAt(ctx, t, pool, resumeID, second, cutoff.Add(-2*time.Hour))
	if deleted, err := q.DeleteResumeReviewsPage(ctx, store.DeleteResumeReviewsPageParams{Cutoff: cutoff, LimitRows: 1}); err != nil || deleted != 1 {
		t.Fatalf("deleted %d error %v, want one row", deleted, err)
	}
	var left uuid.UUID
	if err := pool.QueryRow(ctx, `SELECT id FROM resume_reviews WHERE resume_id = $1`, resumeID).Scan(&left); err != nil || left != newer {
		t.Fatalf("left %s error %v, want the newer review", left, err)
	}
}

func TestRetainDeletesReviewRemovalsAfter7Days(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	q := store.New(pool)
	owner, writer := createRetentionUser(ctx, t, q), createRetentionUser(ctx, t, q)
	t.Cleanup(func() { cleanupUsers(ctx, t, pool, owner, writer) })
	var resumeID uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
		VALUES ($1, 'Fixture', $2, '{}', '{}', '{}') RETURNING id`, owner, docmigrate.CurrentVersion).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	cutoff := retentionNow.Add(-7 * 24 * time.Hour)
	for _, removed := range []time.Time{cutoff.Add(-time.Hour), cutoff.Add(-time.Microsecond), cutoff, retentionNow} {
		if _, err := pool.Exec(ctx, `INSERT INTO review_removals (id, resume_id, reviewer_id, reviewer_name, removed_by, created_at, removed_at)
			VALUES (uuidv7(), $1, $2, 'Ada', 'writer', $3, $3)`, resumeID, writer, removed); err != nil {
			t.Fatal(err)
		}
	}
	w, err := New(Config{Pool: pool, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: func() time.Time { return retentionNow }})
	if err != nil {
		t.Fatal(err)
	}
	result, err := w.Retain(ctx)
	if err != nil {
		t.Fatal(err)
	}
	after, err := q.GetReviewRemovalsBacklog(ctx, cutoff)
	if err != nil || result.ReviewRemovalsDeleted < 2 || result.ReviewRemovalsBacklog != after.Backlog || result.ReviewRemovalsOldestSeconds != after.OldestAgeSeconds {
		t.Fatalf("sweep result=%+v backlog=%+v error=%v", result, after, err)
	}
	var left int
	var oldest time.Time
	if err = pool.QueryRow(ctx, `SELECT count(*), min(removed_at) FROM review_removals WHERE resume_id = $1`, resumeID).Scan(&left, &oldest); err != nil || left != 2 || !oldest.Equal(cutoff) {
		t.Fatalf("left %d from %s: %v, want the two at and after the cutoff", left, oldest, err)
	}
}
