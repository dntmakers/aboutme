package migrations_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestProposalSourcesMigrationUpDownUp(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	conn, up, down := openProposalDatabase(ctx, t, 24)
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
