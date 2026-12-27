package privacyretention

import (
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/store"
)

func TestRetentionExpiresAndDropsResumeProposals(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	q := store.New(pool)
	userID := createRetentionUser(ctx, t, q)
	defer cleanupUsers(ctx, t, pool, userID)
	var resumeID uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
		VALUES ($1, 'Retention', 2, '{}'::jsonb, '{}'::jsonb, '{}'::jsonb) RETURNING id`, userID).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	seed := func(name, state string, expiresAt time.Time, closedAt *time.Time) uuid.UUID {
		id := uuid.New()
		if _, err := pool.Exec(ctx, `INSERT INTO resume_proposals
			(id, resume_id, client_name, state, next_sequence, byte_size, created_at, updated_at, expires_at, closed_at)
			VALUES ($1, $2, $3, $4, 2, CASE WHEN $4 = 'pending' THEN 2 ELSE 0 END, $5, $5, $6, $7)`,
			id, resumeID, name, state, retentionNow.Add(-proposal.PendingLifetime-time.Hour), expiresAt, closedAt); err != nil {
			t.Fatal(err)
		}
		return id
	}
	old, recent := retentionNow.Add(-proposal.OutcomeRetention), retentionNow.Add(-time.Hour)
	expired := seed("expired", "pending", retentionNow, nil)
	live := seed("live", "pending", retentionNow.Add(time.Hour), nil)
	dropped := seed("dropped", "decided", retentionNow, &old)
	kept := seed("kept", "decided", retentionNow, &recent)

	change := func(proposalID uuid.UUID, sequence int, decidedAt *time.Time) {
		query := `INSERT INTO resume_proposal_changes
			(proposal_id, sequence, part_keys, parts, projects, schema_version, created_at, updated_at)
			VALUES ($1, $2, '{title}', '[{"key":"title","result":"x"}]'::jsonb, '[]'::jsonb, 2, $3, $3)`
		args := []any{proposalID, sequence, retentionNow.Add(-proposal.PendingLifetime)}
		if decidedAt != nil {
			query = `INSERT INTO resume_proposal_changes
				(proposal_id, sequence, state, part_keys, schema_version, created_at, updated_at, decided_at)
				VALUES ($1, $2, 'rejected', '{title}', 2, $3, $3, $4)`
			args = append(args, *decidedAt)
		}
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	change(expired, 1, nil)
	change(live, 1, nil)
	change(live, 2, &old)
	change(live, 3, &recent)

	worker, err := New(Config{Pool: pool, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: func() time.Time { return retentionNow }})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = worker.Retain(ctx); err != nil {
		t.Fatalf("Retain: %v", err)
	}
	states := map[uuid.UUID]string{}
	rows, err := pool.Query(ctx, `SELECT id, state FROM resume_proposals WHERE resume_id = $1`, resumeID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		var state string
		if err = rows.Scan(&id, &state); err != nil {
			t.Fatal(err)
		}
		states[id] = state
	}
	if err = rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := map[uuid.UUID]string{expired: "expired", live: "pending", kept: "decided"}
	if len(states) != len(want) || states[dropped] != "" {
		t.Fatalf("states = %v", states)
	}
	for id, state := range want {
		if states[id] != state {
			t.Fatalf("states = %v, want %v", states, want)
		}
	}
	var got string
	if err := pool.QueryRow(ctx, `SELECT string_agg(concat_ws(':', p.client_name, c.sequence, c.state, num_nonnulls(c.parts, c.projects)),
			',' ORDER BY p.client_name, c.sequence)
		FROM resume_proposal_changes c JOIN resume_proposals p ON p.id = c.proposal_id
		WHERE p.resume_id = $1`, resumeID).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "expired:1:expired:0,live:1:pending:2,live:3:rejected:0" {
		t.Fatalf("changes = %s", got)
	}
}

func TestRetentionExpiresAndDropsProjectProposals(t *testing.T) {
	ctx, pool := newRetentionPool(t)
	userID := createRetentionUser(ctx, t, store.New(pool))
	defer cleanupUsers(ctx, t, pool, userID)
	seed := func(name, state string, expiresAt time.Time, closedAt *time.Time) {
		if _, err := pool.Exec(ctx, `INSERT INTO project_proposals
			(user_id, project_id, client_name, kind, state, base_revision, result, byte_size, created_at, updated_at, expires_at, closed_at)
			VALUES ($1, uuidv7(), $2, 'update', $3, 1, CASE WHEN $3 = 'pending' THEN '{"slug":"private","document":{}}'::jsonb END,
				CASE WHEN $3 = 'pending' THEN 33 ELSE 0 END, $4, $4, $5, $6)`,
			userID, name, state, retentionNow.Add(-proposal.PendingLifetime-time.Hour), expiresAt, closedAt); err != nil {
			t.Fatal(err)
		}
	}
	old, recent := retentionNow.Add(-proposal.OutcomeRetention), retentionNow.Add(-proposal.OutcomeRetention+time.Second)
	seed("accepted deletion", "accepted", retentionNow, &recent)
	seed("dropped", "accepted", retentionNow, &old)
	seed("expired", "pending", retentionNow, nil)
	seed("live", "pending", retentionNow.Add(time.Second), nil)

	worker, err := New(Config{Pool: pool, Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Now: func() time.Time { return retentionNow }})
	if err != nil {
		t.Fatal(err)
	}
	result, err := worker.Retain(ctx)
	if err != nil {
		t.Fatalf("Retain: %v", err)
	}
	if result.ProjectProposalsExpired < 1 || result.ProjectProposalsDeleted < 1 || result.ProjectProposalsBacklog != 0 {
		t.Fatalf("result = expired %d deleted %d backlog %d", result.ProjectProposalsExpired, result.ProjectProposalsDeleted, result.ProjectProposalsBacklog)
	}
	var got string
	if err := pool.QueryRow(ctx, `SELECT string_agg(concat_ws(':', client_name, state, num_nonnulls(result), num_nonnulls(closed_at)), ',' ORDER BY client_name)
		FROM project_proposals WHERE user_id = $1`, userID).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "accepted deletion:accepted:0:1,expired:expired:0:1,live:pending:1:0" {
		t.Fatalf("proposals = %s", got)
	}
}
