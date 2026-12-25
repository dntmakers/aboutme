package migrations_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/migrations"
)

const insertProjectProposal = `INSERT INTO project_proposals
	(user_id, project_id, grant_id, client_name, kind, base_revision, result, byte_size, created_at, updated_at, expires_at)
	VALUES ($1, $2, $3, 'Assistant', 'update', 1, '{"slug":"atlas","document":{}}', 10, now(), now(), now() + interval '14 days') RETURNING id`

func openProposalDatabase(ctx context.Context, t *testing.T, dsn string, version int64) (*pgx.Conn, func(int64) error, func(int64) error) {
	t.Helper()
	provider, err := migrations.NewProvider(openTestDB(t, dsn), migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	up := func(to int64) error { _, upErr := provider.UpTo(ctx, to); return upErr }
	down := func(to int64) error { _, downErr := provider.DownTo(ctx, to); return downErr }
	if err = up(version); err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := conn.Close(context.WithoutCancel(ctx)); closeErr != nil {
			t.Error(closeErr)
		}
	})
	return conn, up, down
}

func TestProjectProposalMigrationUpDownUp(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	conn, up, down := openProposalDatabase(ctx, t, newTestDatabase(t), 23)
	owner := createTestUser(ctx, t, conn)
	grant := insertOAuthGrant(ctx, t, conn, owner, insertOAuthClient(ctx, t, conn))
	resumeID := insertReviewRow(ctx, t, conn, insertReviewResume, owner)
	insertReviewRow(ctx, t, conn, insertProposal, resumeID, grant)
	for _, stage := range []string{"first up", "second up"} {
		if err := up(24); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		insertReviewRow(ctx, t, conn, insertProjectProposal, owner, uuid.New(), grant)
		if stage == "second up" {
			break
		}
		if err := down(23); err != nil {
			t.Fatalf("down: %v", err)
		}
		var absent bool
		if err := conn.QueryRow(ctx, `SELECT to_regclass('public.project_proposals') IS NULL
			AND to_regproc('public.notify_project_proposal') IS NULL AND (SELECT count(*) FROM resume_proposals) = 1`).Scan(&absent); err != nil || !absent {
			t.Fatalf("down left project proposal storage or touched resume proposals: %v", err)
		}
	}
	if _, err := conn.Exec(ctx, `DELETE FROM oauth_grants WHERE id = $1`, grant); err != nil {
		t.Fatal(err)
	}
	var kept bool
	if err := conn.QueryRow(ctx, `SELECT grant_id IS NULL AND client_name = 'Assistant' AND state = 'pending'
		FROM project_proposals WHERE user_id = $1`, owner).Scan(&kept); err != nil || !kept {
		t.Fatalf("deleting the grant changed more than the reference: %v", err)
	}
	if _, err := conn.Exec(ctx, `DELETE FROM users WHERE id = $1`, owner); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := conn.QueryRow(ctx, `SELECT count(*) FROM project_proposals`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("a deleted account left %d project proposals: %v", left, err)
	}
}

func TestProjectProposalConstraints(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, 24)
	owner := createTestUser(ctx, t, tx)
	grant := insertOAuthGrant(ctx, t, tx, owner, insertOAuthClient(ctx, t, tx))
	projectID := uuid.New()
	id := insertReviewRow(ctx, t, tx, insertProjectProposal, owner, projectID, grant)
	const row, closed = `UPDATE project_proposals SET `, `closed_at = now(), result = NULL, byte_size = 0 WHERE id = $1`
	for _, tc := range []struct{ name, constraint, query string }{
		{"long client name", "project_proposals_client_name_check", row + `client_name = repeat('é', 65) WHERE id = $1`},
		{"unknown kind", "project_proposals_kind_check", row + `kind = 'rename', state = 'expired', ` + closed},
		{"unknown state", "project_proposals_state_check", row + `state = 'decided', ` + closed},
		{"zero sequence", "project_proposals_sequence_check", row + `sequence = 0 WHERE id = $1`},
		{"zero base revision", "project_proposals_base_revision_check", row + `base_revision = 0 WHERE id = $1`},
		{"negative size", "project_proposals_byte_size_check", row + `byte_size = -1 WHERE id = $1`},
		{"update without a result", "project_proposals_result_check", row + `result = NULL, byte_size = 0 WHERE id = $1`},
		{"deletion with a result", "project_proposals_result_check", row + `kind = 'delete' WHERE id = $1`},
		{"deletion with a size", "project_proposals_result_check", row + `kind = 'delete', result = NULL WHERE id = $1`},
		{"closed with a result", "project_proposals_result_check", row + `state = 'accepted', closed_at = now() WHERE id = $1`},
		{"expiry at creation", "project_proposals_expires_at_check", row + `expires_at = created_at WHERE id = $1`},
		{"closed without a time", "project_proposals_closed_at_check", row + `state = 'accepted', result = NULL, byte_size = 0 WHERE id = $1`},
		{"pending with a closing time", "project_proposals_closed_at_check", row + `closed_at = now() WHERE id = $1`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sp, err := tx.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, statementErr := sp.Exec(ctx, tc.query, id)
			if err = sp.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
			requireConstraintViolation(t, statementErr, tc.constraint)
		})
	}
	sp, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, repeated := sp.Exec(ctx, insertProjectProposal, owner, projectID, grant)
	if err = sp.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	requireConstraintViolation(t, repeated, "project_proposals_pending_grant_project_idx")
	if _, err = tx.Exec(ctx, row+`state = 'accepted', `+closed, id); err != nil {
		t.Fatal(err)
	}
	insertReviewRow(ctx, t, tx, insertProjectProposal, owner, projectID, grant)
	insertReviewRow(ctx, t, tx, insertProjectProposal, owner, projectID, nil)
	insertReviewRow(ctx, t, tx, insertProjectProposal, owner, projectID, nil)
}

func TestProjectProposalNotifications(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	conn, _, _ := openProposalDatabase(ctx, t, newTestDatabase(t), 24)
	owner, projectID := createTestUser(ctx, t, conn), uuid.New()
	grant := insertOAuthGrant(ctx, t, conn, owner, insertOAuthClient(ctx, t, conn))
	if _, err := conn.Exec(ctx, `LISTEN aboutme_proposal`); err != nil {
		t.Fatal(err)
	}
	want := `{"account_id" : "` + owner.String() + `", "project_id" : "` + projectID.String() + `"}`
	received := func() int {
		for count := 0; ; count++ {
			waitCtx, stop := context.WithTimeout(ctx, 300*time.Millisecond)
			note, err := conn.WaitForNotification(waitCtx)
			stop()
			if err != nil {
				return count
			}
			if note.Payload != want {
				t.Fatalf("payload = %s, want %s", note.Payload, want)
			}
		}
	}
	id := insertReviewRow(ctx, t, conn, insertProjectProposal, owner, projectID, grant)
	if got := received(); got != 1 {
		t.Fatalf("insert sent %d notifications", got)
	}
	for _, step := range []struct {
		name, query string
		want        int
	}{
		{"update", `UPDATE project_proposals SET updated_at = now() WHERE id = $1`, 1},
		{"size alone", `UPDATE project_proposals SET byte_size = 11 WHERE id = $1`, 0},
		{"close", `UPDATE project_proposals SET state = 'expired', closed_at = now(), result = NULL, byte_size = 0 WHERE id = $1`, 1},
		{"delete of a closed proposal", `DELETE FROM project_proposals WHERE id = $1`, 0},
	} {
		if _, err := conn.Exec(ctx, step.query, id); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got := received(); got != step.want {
			t.Errorf("%s sent %d notifications, want %d", step.name, got, step.want)
		}
	}
	for _, step := range []struct {
		name, query string
		want        int
	}{
		{"deleting a pending proposal", `DELETE FROM project_proposals WHERE user_id = $1`, 1},
		{"deleting the account", `DELETE FROM users WHERE id = $1`, 0},
	} {
		insertReviewRow(ctx, t, conn, insertProjectProposal, owner, projectID, grant)
		received()
		if _, err := conn.Exec(ctx, step.query, owner); err != nil {
			t.Fatal(err)
		}
		if got := received(); got != step.want {
			t.Errorf("%s sent %d notifications, want %d", step.name, got, step.want)
		}
	}
}
