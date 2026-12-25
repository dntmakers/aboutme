package oauthsrv

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

func seedPendingProposal(t *testing.T, pool *store.Pool, userID, grantID uuid.UUID, now time.Time) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	var resumeID, proposalID uuid.UUID
	if err := pool.QueryRow(ctx, `INSERT INTO resumes (user_id, title, schema_version, personal_details, content, customization)
		VALUES ($1, 'Proposals', 2, '{}'::jsonb, '{}'::jsonb, '{}'::jsonb) RETURNING id`, userID).Scan(&resumeID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO resume_proposals
		(resume_id, grant_id, client_name, byte_size, created_at, updated_at, expires_at)
		VALUES ($1, $2, 'Agent', 1, $3, $3, $4) RETURNING id`, resumeID, grantID, now, now.Add(time.Hour)).Scan(&proposalID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO resume_proposal_changes
		(proposal_id, sequence, part_keys, parts, projects, schema_version, created_at, updated_at)
		SELECT $1, n, ARRAY['metadata:title'], '[]', '[]', 6, $2, $2 FROM generate_series(1, 2) AS n`, proposalID, now); err != nil {
		t.Fatal(err)
	}
	return proposalID
}

func seedPendingProjectProposal(t *testing.T, pool *store.Pool, userID, grantID uuid.UUID, now time.Time) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := pool.QueryRow(context.Background(), `INSERT INTO project_proposals
		(user_id, project_id, grant_id, client_name, kind, base_revision, result, byte_size, created_at, updated_at, expires_at)
		VALUES ($1, gen_random_uuid(), $2, 'Agent', 'update', 1, '{"slug":"private","document":{}}', 1, $3, $3, $4) RETURNING id`,
		userID, grantID, now, now.Add(time.Hour)).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func requireProjectProposalState(t *testing.T, pool *store.Pool, id uuid.UUID, want string) {
	t.Helper()
	var state string
	var empty bool
	if err := pool.QueryRow(context.Background(), `SELECT state, result IS NULL AND byte_size = 0 FROM project_proposals WHERE id = $1`, id).Scan(&state, &empty); err != nil {
		t.Fatal(err)
	}
	if state != want || empty != (want != "pending") {
		t.Fatalf("project proposal is %s, empty %t, want %s", state, empty, want)
	}
}

func proposalState(t *testing.T, pool *store.Pool, id uuid.UUID) string {
	t.Helper()
	var state string
	if err := pool.QueryRow(context.Background(), `SELECT state FROM resume_proposals WHERE id = $1`, id).Scan(&state); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestOwnerRevocationWithdrawsPendingProposals(t *testing.T) {
	h := newOAuthSessionHTTPHarness(t)
	now := h.service.clock()
	grant, err := h.queries.UpsertOAuthGrant(context.Background(), store.UpsertOAuthGrantParams{
		UserID: h.user.ID, ClientID: h.client.ID, Scopes: "resumes:write", CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	proposalID := seedPendingProposal(t, h.service.pool, h.user.ID, grant.ID, now)
	projectProposalID := seedPendingProjectProposal(t, h.service.pool, h.user.ID, grant.ID, now)
	request := h.request(http.MethodDelete, "https://aboutme.example/api/v1/me/agents/"+grant.ID.String(), "", true, true)
	request.SetPathValue("grantId", grant.ID.String())
	response := httptest.NewRecorder()
	h.service.AgentGrantHTTPHandler(h.sessions).ServeHTTP(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("revoke = %d %s", response.Code, response.Body.String())
	}
	if state := proposalState(t, h.service.pool, proposalID); state != "withdrawn" {
		t.Fatalf("state = %s", state)
	}
	requireProjectProposalState(t, h.service.pool, projectProposalID, "withdrawn")
}

func TestEpochChangeWithdrawsPendingProposals(t *testing.T) {
	now := time.Date(2026, 9, 10, 14, 0, 0, 0, time.UTC)
	f := newRefreshFixture(t, now, now.Add(refreshFamilyTTL))
	ctx := context.Background()
	proposalID := seedPendingProposal(t, f.pool, f.userID, f.grantID, now)
	projectProposalID := seedPendingProjectProposal(t, f.pool, f.userID, f.grantID, now)
	err := pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error {
		qtx := store.New(tx)
		if _, lockErr := qtx.GetUserForUpdate(ctx, f.userID); lockErr != nil {
			return lockErr
		}
		return RevokeGrantsForEpochChangeTx(ctx, qtx, f.userID, now)
	})
	if err != nil {
		t.Fatal(err)
	}
	if state := proposalState(t, f.pool, proposalID); state != "withdrawn" {
		t.Fatalf("state = %s", state)
	}
	requireProjectProposalState(t, f.pool, projectProposalID, "withdrawn")
}

func TestTokenRevocationKeepsPendingProposals(t *testing.T) {
	now := time.Date(2026, 9, 10, 15, 0, 0, 0, time.UTC)
	f := newRefreshFixture(t, now, now.Add(refreshFamilyTTL))
	proposalID := seedPendingProposal(t, f.pool, f.userID, f.grantID, now)
	projectProposalID := seedPendingProjectProposal(t, f.pool, f.userID, f.grantID, now)
	r := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "https://aboutme.example/oauth/revoke",
		strings.NewReader("token="+f.raw))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	f.s.HandleRevoke(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("revoke = %d", w.Code)
	}
	if state := proposalState(t, f.pool, proposalID); state != "pending" {
		t.Fatalf("state = %s", state)
	}
	requireProjectProposalState(t, f.pool, projectProposalID, "pending")
}

func TestOwnerWithdrawsWhatADisconnectedAssistantLeft(t *testing.T) {
	h := newOAuthSessionHTTPHarness(t)
	ctx, now := context.Background(), h.service.clock()
	grant, err := h.queries.UpsertOAuthGrant(ctx, store.UpsertOAuthGrantParams{
		UserID: h.user.ID, ClientID: h.client.ID, Scopes: "resumes:write", CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = h.queries.RevokeOAuthGrantForUser(ctx, store.RevokeOAuthGrantForUserParams{ID: grant.ID, UserID: h.user.ID, RevokedAt: now}); err != nil {
		t.Fatal(err)
	}
	revoke := func() int {
		request := h.request(http.MethodDelete, "https://aboutme.example/api/v1/me/agents/"+grant.ID.String(), "", true, true)
		request.SetPathValue("grantId", grant.ID.String())
		response := httptest.NewRecorder()
		h.service.AgentGrantHTTPHandler(h.sessions).ServeHTTP(response, request)
		return response.Code
	}
	if listed := listAgentGrants(t, h); len(listed) != 0 {
		t.Fatalf("a revoked grant without proposals is listed: %+v", listed)
	}
	if code := revoke(); code != http.StatusNotFound {
		t.Fatalf("revoke without proposals = %d", code)
	}
	for _, seed := range []func(*testing.T, *store.Pool, uuid.UUID, uuid.UUID, time.Time) uuid.UUID{seedPendingProposal, seedPendingProjectProposal} {
		seed(t, h.service.pool, h.user.ID, grant.ID, now)
		if listed := listAgentGrants(t, h); len(listed) != 1 || listed[0].ID != grant.ID.String() || listed[0].Connected {
			t.Fatalf("listed grants = %+v, want the revoked one", listed)
		}
		if code := revoke(); code != http.StatusNoContent {
			t.Fatalf("revoke = %d", code)
		}
		var pending int
		if err = h.service.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM resume_proposals WHERE grant_id = $1 AND state = 'pending')
			+ (SELECT count(*) FROM project_proposals WHERE grant_id = $1 AND state = 'pending')`, grant.ID).Scan(&pending); err != nil || pending != 0 {
			t.Fatalf("%d proposals left pending, %v", pending, err)
		}
		if listed := listAgentGrants(t, h); len(listed) != 0 {
			t.Fatalf("the grant is still listed: %+v", listed)
		}
		if code := revoke(); code != http.StatusNotFound {
			t.Fatalf("second revoke = %d", code)
		}
	}
}

func TestEpochChangeWithdrawsWhatADisconnectedAssistantLeft(t *testing.T) {
	now := time.Date(2026, 9, 10, 16, 0, 0, 0, time.UTC)
	f := newRefreshFixture(t, now, now.Add(refreshFamilyTTL))
	ctx := context.Background()
	projectProposalID := seedPendingProjectProposal(t, f.pool, f.userID, f.grantID, now)
	if _, err := store.New(f.pool).RevokeOAuthGrantForUser(ctx, store.RevokeOAuthGrantForUserParams{ID: f.grantID, UserID: f.userID, RevokedAt: now}); err != nil {
		t.Fatal(err)
	}
	err := pgx.BeginFunc(ctx, f.pool, func(tx pgx.Tx) error {
		qtx := store.New(tx)
		if _, lockErr := qtx.GetUserForUpdate(ctx, f.userID); lockErr != nil {
			return lockErr
		}
		return RevokeGrantsForEpochChangeTx(ctx, qtx, f.userID, now)
	})
	if err != nil {
		t.Fatal(err)
	}
	requireProjectProposalState(t, f.pool, projectProposalID, "withdrawn")
}
