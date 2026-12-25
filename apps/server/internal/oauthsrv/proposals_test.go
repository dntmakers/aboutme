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
	return proposalID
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
}

func TestEpochChangeWithdrawsPendingProposals(t *testing.T) {
	now := time.Date(2026, 9, 10, 14, 0, 0, 0, time.UTC)
	f := newRefreshFixture(t, now, now.Add(refreshFamilyTTL))
	ctx := context.Background()
	proposalID := seedPendingProposal(t, f.pool, f.userID, f.grantID, now)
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
}

func TestTokenRevocationKeepsPendingProposals(t *testing.T) {
	now := time.Date(2026, 9, 10, 15, 0, 0, 0, time.UTC)
	f := newRefreshFixture(t, now, now.Add(refreshFamilyTTL))
	proposalID := seedPendingProposal(t, f.pool, f.userID, f.grantID, now)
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
}
