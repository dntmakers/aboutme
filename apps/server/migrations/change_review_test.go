package migrations_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/migrations"
)

const insertReviewResume = `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
	VALUES ($1, 'Fixture', 1, '{}', '{}', '{}') RETURNING id`

const insertProposal = `INSERT INTO resume_proposals (resume_id, grant_id, client_name, byte_size, created_at, updated_at, expires_at)
	VALUES ($1, $2, 'Assistant', 10, now(), now(), now() + interval '14 days') RETURNING id`

const insertProposalChange = `INSERT INTO resume_proposal_changes
	(proposal_id, sequence, part_keys, parts, projects, schema_version, created_at, updated_at)
	VALUES ($1, $2, ARRAY['metadata:title'], '[]', '[]', 1, now(), now()) RETURNING id`

func insertReviewRow(ctx context.Context, t *testing.T, db sqlExecer, query string, args ...any) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := db.QueryRow(ctx, query, args...).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestChangeReviewMigrationUpDownUp(t *testing.T) {
	t.Parallel()
	dsn := newTestDatabase(t)
	db := openTestDB(t, dsn)
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	provider, err := migrations.NewProvider(db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.UpTo(ctx, 22); err != nil {
		t.Fatal(err)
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
	resumeID := insertReviewRow(ctx, t, conn, insertReviewResume, owner)
	grant := insertOAuthGrant(ctx, t, conn, owner, insertOAuthClient(ctx, t, conn))
	for _, stage := range []string{"first up", "second up"} {
		if _, err = provider.UpTo(ctx, 23); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		var enabled bool
		if err = conn.QueryRow(ctx, `SELECT review_enabled FROM resumes WHERE id = $1`, resumeID).Scan(&enabled); err != nil || !enabled {
			t.Fatalf("%s: an existing resume has review_enabled = %t: %v", stage, enabled, err)
		}
		proposalID := insertReviewRow(ctx, t, conn, insertProposal, resumeID, grant)
		insertReviewRow(ctx, t, conn, insertProposalChange, proposalID, 1)
		if stage == "second up" {
			break
		}
		if _, err = provider.DownTo(ctx, 22); err != nil {
			t.Fatalf("down: %v", err)
		}
		var absent bool
		if err = conn.QueryRow(ctx, `SELECT to_regclass('public.resume_proposals') IS NULL
			AND to_regclass('public.resume_proposal_changes') IS NULL AND to_regproc('public.notify_resume_proposal') IS NULL
			AND NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'public'
				AND table_name = 'resumes' AND column_name = 'review_enabled')`).Scan(&absent); err != nil || !absent {
			t.Fatalf("down left change review storage: %v", err)
		}
	}
	if _, err = conn.Exec(ctx, `DELETE FROM oauth_grants WHERE id = $1`, grant); err != nil {
		t.Fatal(err)
	}
	var kept bool
	if err = conn.QueryRow(ctx, `SELECT grant_id IS NULL AND client_name = 'Assistant' AND state = 'pending'
		FROM resume_proposals WHERE resume_id = $1`, resumeID).Scan(&kept); err != nil || !kept {
		t.Fatalf("deleting the grant changed more than the reference: %v", err)
	}
	if _, err = conn.Exec(ctx, `DELETE FROM users WHERE id = $1`, owner); err != nil {
		t.Fatal(err)
	}
	var left int
	if err = conn.QueryRow(ctx, `SELECT (SELECT count(*) FROM resume_proposals) + (SELECT count(*) FROM resume_proposal_changes)`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("a deleted account left %d proposal rows: %v", left, err)
	}
}

func TestChangeReviewConstraints(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, 23)
	owner := createTestUser(ctx, t, tx)
	resumeID := insertReviewRow(ctx, t, tx, insertReviewResume, owner)
	grant := insertOAuthGrant(ctx, t, tx, owner, insertOAuthClient(ctx, t, tx))
	proposalID := insertReviewRow(ctx, t, tx, insertProposal, resumeID, grant)
	changeID := insertReviewRow(ctx, t, tx, insertProposalChange, proposalID, 1)
	const row, change = `UPDATE resume_proposals SET `, `UPDATE resume_proposal_changes SET `
	for _, tc := range []struct {
		name, constraint, query string
		args                    []any
	}{
		{"second pending proposal of a grant", "resume_proposals_pending_grant_resume_idx", insertProposal, []any{resumeID, grant}},
		{"long client name", "resume_proposals_client_name_check", row + `client_name = repeat('é', 65) WHERE id = $1`, []any{proposalID}},
		{"unknown state", "resume_proposals_state_check", row + `state = 'accepted', closed_at = now(), byte_size = 0 WHERE id = $1`, []any{proposalID}},
		{"zero next sequence", "resume_proposals_next_sequence_check", row + `next_sequence = 0 WHERE id = $1`, []any{proposalID}},
		{"negative size", "resume_proposals_byte_size_check", row + `byte_size = -1 WHERE id = $1`, []any{proposalID}},
		{"closed with a size", "resume_proposals_closed_size_check", row + `state = 'decided', closed_at = now() WHERE id = $1`, []any{proposalID}},
		{"expiry at creation", "resume_proposals_expires_at_check", row + `expires_at = created_at WHERE id = $1`, []any{proposalID}},
		{"closed without a time", "resume_proposals_closed_at_check", row + `state = 'decided', byte_size = 0 WHERE id = $1`, []any{proposalID}},
		{"pending with a closing time", "resume_proposals_closed_at_check", row + `closed_at = now() WHERE id = $1`, []any{proposalID}},
		{"repeated sequence", "resume_proposal_changes_proposal_sequence_key", insertProposalChange, []any{proposalID, 1}},
		{"zero sequence", "resume_proposal_changes_sequence_check", change + `sequence = 0 WHERE id = $1`, []any{changeID}},
		{"unknown change state", "resume_proposal_changes_state_check", change + `state = 'decided', decided_at = now(), parts = NULL, projects = NULL WHERE id = $1`, []any{changeID}},
		{"no part key", "resume_proposal_changes_part_keys_check", change + `part_keys = '{}' WHERE id = $1`, []any{changeID}},
		{"no document version", "resume_proposal_changes_schema_version_check", change + `schema_version = 0 WHERE id = $1`, []any{changeID}},
		{"decided with values", "resume_proposal_changes_decided_check", change + `state = 'accepted', decided_at = now() WHERE id = $1`, []any{changeID}},
		{"decided with pins", "resume_proposal_changes_decided_check", change + `state = 'accepted', decided_at = now(), parts = NULL WHERE id = $1`, []any{changeID}},
		{"decided without a time", "resume_proposal_changes_decided_check", change + `state = 'accepted', parts = NULL, projects = NULL WHERE id = $1`, []any{changeID}},
		{"pending without values", "resume_proposal_changes_decided_check", change + `parts = NULL WHERE id = $1`, []any{changeID}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sp, err := tx.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, statementErr := sp.Exec(ctx, tc.query, tc.args...)
			if err = sp.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
			requireConstraintViolation(t, statementErr, tc.constraint)
		})
	}
	if _, err := tx.Exec(ctx, row+`state = 'decided', closed_at = now(), byte_size = 0 WHERE id = $1`, proposalID); err != nil {
		t.Fatal(err)
	}
	insertReviewRow(ctx, t, tx, insertProposal, resumeID, grant)
	insertReviewRow(ctx, t, tx, insertProposal, resumeID, nil)
	insertReviewRow(ctx, t, tx, insertProposal, resumeID, nil)
}

func TestChangeReviewNotifications(t *testing.T) {
	t.Parallel()
	dsn := newTestDatabase(t)
	provider, err := migrations.NewProvider(openTestDB(t, dsn), migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	if _, err = provider.UpTo(ctx, 23); err != nil {
		t.Fatal(err)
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
	resumeID := insertReviewRow(ctx, t, conn, insertReviewResume, owner)
	grant := insertOAuthGrant(ctx, t, conn, owner, insertOAuthClient(ctx, t, conn))
	if _, err = conn.Exec(ctx, `LISTEN aboutme_proposal`); err != nil {
		t.Fatal(err)
	}
	proposalID := insertReviewRow(ctx, t, conn, insertProposal, resumeID, grant)
	want := `{"account_id" : "` + owner.String() + `", "resume_id" : "` + resumeID.String() + `"}`
	received := func() int {
		count := 0
		for {
			waitCtx, stop := context.WithTimeout(ctx, 300*time.Millisecond)
			note, waitErr := conn.WaitForNotification(waitCtx)
			stop()
			if waitErr != nil {
				return count
			}
			if note.Payload != want {
				t.Fatalf("payload = %s, want %s", note.Payload, want)
			}
			count++
		}
	}
	if got := received(); got != 1 {
		t.Fatalf("insert sent %d notifications", got)
	}
	for _, step := range []struct {
		name, query string
		id          uuid.UUID
		want        int
	}{
		{"update", `UPDATE resume_proposals SET updated_at = now() WHERE id = $1`, proposalID, 1},
		{"size alone", `UPDATE resume_proposals SET byte_size = 11 WHERE id = $1`, proposalID, 0},
		{"close", `UPDATE resume_proposals SET state = 'expired', closed_at = now(), byte_size = 0 WHERE id = $1`, proposalID, 1},
		{"delete of a closed proposal", `DELETE FROM resume_proposals WHERE id = $1`, proposalID, 0},
	} {
		if _, err = conn.Exec(ctx, step.query, step.id); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got := received(); got != step.want {
			t.Errorf("%s sent %d notifications, want %d", step.name, got, step.want)
		}
	}
	proposalID = insertReviewRow(ctx, t, conn, insertProposal, resumeID, grant)
	received()
	if _, err = conn.Exec(ctx, `DELETE FROM resume_proposals WHERE id = $1`, proposalID); err != nil {
		t.Fatal(err)
	}
	if got := received(); got != 1 {
		t.Errorf("deleting a pending proposal sent %d notifications", got)
	}
	insertReviewRow(ctx, t, conn, insertProposal, resumeID, grant)
	received()
	if _, err = conn.Exec(ctx, `DELETE FROM resumes WHERE id = $1`, resumeID); err != nil {
		t.Fatal(err)
	}
	if got := received(); got != 0 {
		t.Errorf("deleting the resume sent %d notifications", got)
	}
}
