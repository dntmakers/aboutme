package migrations_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/migrations"
)

func TestSharedReviewMigrationUpDownUpKeepsLiveResumesClosed(t *testing.T) {
	t.Parallel()
	dsn := newTestDatabase(t)
	db := openTestDB(t, dsn)
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	provider, err := migrations.NewProvider(db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.UpTo(ctx, 27); err != nil {
		t.Fatalf("apply earlier migrations: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := conn.Close(context.Background()); closeErr != nil {
			t.Error(closeErr)
		}
	})
	owner := createTestUser(ctx, t, conn)
	var resumeID uuid.UUID
	if err = conn.QueryRow(ctx, `INSERT INTO resumes (user_id, title, slug, live, schema_version, personal_details, content, customization)
		VALUES ($1, 'Live', 'live-before', true, 1, '{}', '{}', '{}') RETURNING id`, owner).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"first up", "second up"} {
		if _, err = provider.UpTo(ctx, 28); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		var closed bool
		if err = conn.QueryRow(ctx, `SELECT live AND feedback_enabled IS NULL FROM resumes WHERE id = $1`, resumeID).Scan(&closed); err != nil || !closed {
			t.Fatalf("%s: a live resume does not start with a null setting: %v", stage, err)
		}
		if _, err = conn.Exec(ctx, `INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
			VALUES ($1, $2, 'Ada', 'live-before', now(), now())`, resumeID, createTestUser(ctx, t, conn)); err != nil {
			t.Fatalf("%s: insert review: %v", stage, err)
		}
		if stage == "second up" {
			return
		}
		if _, err = provider.DownTo(ctx, 27); err != nil {
			t.Fatalf("down: %v", err)
		}
		var absent bool
		if err = conn.QueryRow(ctx, `SELECT to_regclass('public.resume_reviews') IS NULL AND to_regclass('public.resume_review_comments') IS NULL
			AND to_regclass('public.review_blocks') IS NULL AND to_regclass('public.review_removals') IS NULL AND NOT EXISTS (
				SELECT 1 FROM information_schema.columns WHERE table_schema = 'public' AND table_name = 'resumes' AND column_name = 'feedback_enabled'
			)`).Scan(&absent); err != nil || !absent {
			t.Fatalf("down left review storage: %v", err)
		}
	}
}

func TestSharedReviewConstraints(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTx(t)
	owner, writer := createTestUser(ctx, t, tx), createTestUser(ctx, t, tx)
	var resumeID, reviewID uuid.UUID
	if err := tx.QueryRow(ctx, `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
		VALUES ($1, 'Fixture', 1, '{}', '{}', '{}') RETURNING id`, owner).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	review := func(columns, values string) string {
		return fmt.Sprintf(`INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at%s) VALUES ('%s', '%s', %s)`,
			columns, resumeID, owner, values)
	}
	if err := tx.QueryRow(ctx, `INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
		VALUES ($1, $2, 'Ada', 'slug', now(), now()) RETURNING id`, resumeID, writer).Scan(&reviewID); err != nil {
		t.Fatal(err)
	}
	comment := func(columns, values string) string {
		return fmt.Sprintf(`INSERT INTO resume_review_comments (review_id, position, body%s) VALUES ('%s', %s)`, columns, reviewID, values)
	}
	if _, err := tx.Exec(ctx, comment("", "0, 'Overall'")); err != nil {
		t.Fatal(err)
	}
	block := func(blocked uuid.UUID, name string) string {
		return fmt.Sprintf(`INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at) VALUES ('%s', '%s', '%s', now())`, owner, blocked, name)
	}
	if _, err := tx.Exec(ctx, block(writer, "Ada")); err != nil {
		t.Fatal(err)
	}
	removal := func(name, by, removed string) string {
		return fmt.Sprintf(`INSERT INTO review_removals (id, resume_id, reviewer_id, reviewer_name, removed_by, created_at, removed_at)
			VALUES (uuidv7(), '%s', '%s', %s, '%s', now(), %s)`, resumeID, writer, name, by, removed)
	}
	for _, by := range []string{"writer", "owner"} {
		if _, err := tx.Exec(ctx, removal("'Ada'", by, "now()")); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ name, constraint, query string }{
		{"a second review by one writer", "resume_reviews_resume_reviewer_key", strings.Replace(review("", "'Ada', 'slug', now(), now()"), owner.String(), writer.String(), 1)},
		{"an empty name", "resume_reviews_name_check", review("", "'', 'slug', now(), now()")},
		{"a long name", "resume_reviews_name_check", review("", "repeat('a', 81), 'slug', now(), now()")},
		{"a short slug", "resume_reviews_slug_check", review("", "'Ada', 'abc', now(), now()")},
		{"revision zero", "resume_reviews_revision_check", review(", revision", "'Ada', 'slug', now(), now(), 0")},
		{"seen past the revision", "resume_reviews_seen_check", review(", seen_revision", "'Ada', 'slug', now(), now(), 2")},
		{"saved before created", "resume_reviews_times_check", review("", "'Ada', 'slug', now(), now() - interval '1 second'")},
		{"one position twice", "resume_review_comments_position_key", comment(", section_key, section_type", "0, 'a', 'work', 'work'")},
		{"position 21", "resume_review_comments_position_check", comment(", section_key, section_type", "21, 'a', 'work', 'work'")},
		{"an unknown type", "resume_review_comments_type_check", comment(", section_key, section_type", "1, 'a', 'work', 'photo'")},
		{"an odd section key", "resume_review_comments_section_check", comment(", section_key, section_type", "1, 'a', 'Work 1', 'work'")},
		{"a section without a type", "resume_review_comments_anchor_check", comment(", section_key", "1, 'a', 'work'")},
		{"an entry without a section", "resume_review_comments_anchor_check", comment(", entry_id", "1, 'a', uuidv7()")},
		{"a long section comment", "resume_review_comments_body_check", comment(", section_key, section_type", "1, repeat('a', 1001), 'work', 'work'")},
		{"a long overall note", "resume_review_comments_body_check", comment("", "1, repeat('a', 2001)")},
		{"two overall notes", "resume_review_comments_overall_idx", comment("", "1, 'a'")},
		{"a removal without a name", "review_removals_name_check", removal("''", "writer", "now()")},
		{"a removal by someone else", "review_removals_by_check", removal("'Ada'", "operator", "now()")},
		{"a removal before the review", "review_removals_times_check", removal("'Ada'", "writer", "now() - interval '1 second'")},
		{"a second block of one account", "review_blocks_pair_key", block(writer, "Ada")},
		{"an owner blocking themselves", "review_blocks_pair_check", block(owner, "Ada")},
		{"a block without a name", "review_blocks_name_check", block(createTestUser(ctx, t, tx), "")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sp, err := tx.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, statementErr := sp.Exec(ctx, tc.query)
			if err = sp.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
			requireConstraintViolation(t, statementErr, tc.constraint)
		})
	}
	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id = $1`, writer); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM resume_reviews WHERE id = $1) + (SELECT count(*) FROM resume_review_comments WHERE review_id = $1)
		+ (SELECT count(*) FROM review_blocks WHERE blocked_id = $2) + (SELECT count(*) FROM review_removals WHERE reviewer_id = $2)`, reviewID, writer).Scan(&left); err != nil || left != 0 {
		t.Fatalf("deleting the writer left %d rows: %v", left, err)
	}
}
