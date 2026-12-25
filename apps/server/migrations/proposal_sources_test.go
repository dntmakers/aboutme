package migrations_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestProposalSourcesMigrationUpDownUp(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	conn, up, down := openProposalDatabase(ctx, t, newTestDatabase(t), 24)
	owner := createTestUser(ctx, t, conn)
	grant := insertOAuthGrant(ctx, t, conn, owner, insertOAuthClient(ctx, t, conn))
	resumeID := insertReviewRow(ctx, t, conn, insertReviewResume, owner)
	resumeProposal := insertReviewRow(ctx, t, conn, insertProposal, resumeID, grant)
	projectProposal := insertReviewRow(ctx, t, conn, insertProjectProposal, owner, uuid.New(), grant)
	columns := func() (count int) {
		t.Helper()
		if err := conn.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
			WHERE table_name IN ('resume_proposals', 'project_proposals') AND column_name = 'claims' AND is_nullable = 'YES'`).Scan(&count); err != nil {
			t.Fatal(err)
		}
		return count
	}
	for _, step := range []struct {
		name string
		run  func(int64) error
		to   int64
		want int
	}{{"up", up, 25, 2}, {"down", down, 24, 0}, {"up again", up, 25, 2}} {
		if err := step.run(step.to); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got := columns(); got != step.want {
			t.Fatalf("%s: %d claims columns, want %d", step.name, got, step.want)
		}
	}
	var kept bool
	if err := conn.QueryRow(ctx, `SELECT (SELECT claims IS NULL FROM resume_proposals WHERE id = $1)
		AND (SELECT claims IS NULL FROM project_proposals WHERE id = $2)`, resumeProposal, projectProposal).Scan(&kept); err != nil || !kept {
		t.Fatalf("rows changed across the migration: %v", err)
	}
}

func TestProposalSourcesConstraints(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, 25)
	owner := createTestUser(ctx, t, tx)
	grant := insertOAuthGrant(ctx, t, tx, owner, insertOAuthClient(ctx, t, tx))
	resumeID := insertReviewRow(ctx, t, tx, insertReviewResume, owner)
	ids := map[string]uuid.UUID{
		"resume_proposals":  insertReviewRow(ctx, t, tx, insertProposal, resumeID, grant),
		"project_proposals": insertReviewRow(ctx, t, tx, insertProjectProposal, owner, uuid.New(), grant),
	}
	for table, id := range ids {
		for name, value := range map[string]string{
			"array": `'[]'::jsonb`, "too large": `jsonb_build_object('claims', repeat('x', 1048576))`,
		} {
			sp, err := tx.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			_, statementErr := sp.Exec(ctx, "UPDATE "+table+" SET claims = "+value+" WHERE id = $1", id)
			if err = sp.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
			t.Run(table+" "+name, func(t *testing.T) { requireConstraintViolation(t, statementErr, table+"_claims_check") })
		}
		if _, err := tx.Exec(ctx, "UPDATE "+table+` SET claims = '{"sequence":"1","claims":[]}' WHERE id = $1`, id); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProposalSourcesMigrationGivesUpOnAHeldLock(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 4*harnessTimeout)
	defer cancel()
	conn, up, down := openProposalDatabase(ctx, t, newTestDatabase(t), 24)
	for _, step := range []struct {
		name string
		run  func(int64) error
		to   int64
	}{{"up", up, 25}, {"down", down, 24}} {
		for _, table := range []string{"resume_proposals", "project_proposals"} {
			tx, err := conn.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = tx.Exec(ctx, "LOCK TABLE "+table+" IN ACCESS SHARE MODE"); err != nil {
				t.Fatal(err)
			}
			failed := make(chan error, 1)
			go func() { failed <- step.run(step.to) }()
			select {
			case err = <-failed:
				var held *pgconn.PgError
				if !errors.As(err, &held) || held.Code != "55P03" {
					t.Fatalf("%s behind a lock on %s = %v, want lock_not_available", step.name, table, err)
				}
			case <-time.After(harnessTimeout):
				t.Fatalf("%s waits for a lock on %s without a limit", step.name, table)
			}
			if err = tx.Rollback(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if err := step.run(step.to); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
	}
}

func TestProposalSourcesColumnsNeedNoGrantOfTheirOwn(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, 25)
	for _, table := range []string{"resume_proposals", "project_proposals"} {
		var usable, own bool
		if err := tx.QueryRow(ctx, `SELECT has_column_privilege('aboutme_app', $1::text, 'claims', 'SELECT')
			AND has_column_privilege('aboutme_app', $1::text, 'claims', 'INSERT')
			AND has_column_privilege('aboutme_app', $1::text, 'claims', 'UPDATE'),
			(SELECT attacl IS NOT NULL FROM pg_attribute WHERE attrelid = $1::text::regclass AND attname = 'claims')`,
			table).Scan(&usable, &own); err != nil || !usable || own {
			t.Errorf("%s: aboutme_app can use claims %t, column grant %t: %v", table, usable, own, err)
		}
	}
}

func TestClosedProposalHoldsNoClaims(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, 25)
	owner := createTestUser(ctx, t, tx)
	grant := insertOAuthGrant(ctx, t, tx, owner, insertOAuthClient(ctx, t, tx))
	resumeID := insertReviewRow(ctx, t, tx, insertReviewResume, owner)
	for table, row := range map[string]struct {
		id    uuid.UUID
		close string
	}{
		"resume_proposals": {
			insertReviewRow(ctx, t, tx, insertProposal, resumeID, grant),
			`state = 'decided', closed_at = now(), byte_size = 0`,
		},
		"project_proposals": {
			insertReviewRow(ctx, t, tx, insertProjectProposal, owner, uuid.New(), grant),
			`state = 'accepted', closed_at = now(), result = NULL, byte_size = 0`,
		},
	} {
		const record = `'{"sequence":"1","claims":[]}'`
		for _, set := range []string{"claims = " + record, row.close, "claims = " + record} {
			if _, err := tx.Exec(ctx, "UPDATE "+table+" SET "+set+" WHERE id = $1", row.id); err != nil {
				t.Fatalf("%s: %s: %v", table, set, err)
			}
		}
		var empty bool
		if err := tx.QueryRow(ctx, "SELECT claims IS NULL FROM "+table+" WHERE id = $1", row.id).Scan(&empty); err != nil || !empty {
			t.Errorf("%s: a closed row holds claims: %v", table, err)
		}
	}
}
