package trackapi

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

type agentGrant struct {
	principal resumeapi.AgentPrincipal
	clientID  uuid.UUID
}

func (h *harness) agent(t *testing.T, scopes string) agentGrant {
	t.Helper()
	now := time.Now()
	client, err := h.q.CreateOAuthClient(t.Context(), store.CreateOAuthClientParams{
		ClientName: "Tracks agent", RedirectURIs: json.RawMessage(`["https://agent.example/callback"]`), CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, cleanupErr := h.q.DeleteOAuthClient(context.Background(), client.ID); cleanupErr != nil {
			t.Error(cleanupErr)
		}
	})
	grant, err := h.q.UpsertOAuthGrant(t.Context(), store.UpsertOAuthGrantParams{
		UserID: h.user.ID, ClientID: client.ID, Scopes: scopes, CreatedAt: now, AuthEpoch: h.user.AuthEpoch,
	})
	if err != nil {
		t.Fatalf("store grant %q: %v", scopes, err)
	}
	_, digest, err := oauthsrv.NewToken(oauthsrv.TokenKindAccess, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	token, err := h.q.CreateOAuthToken(t.Context(), store.CreateOAuthTokenParams{
		TokenDigest: digest[:], Kind: string(oauthsrv.TokenKindAccess), FamilyID: uuid.New(), ClientID: client.ID,
		UserID: h.user.ID, GrantID: grant.ID, CreatedAt: now, ExpiresAt: now.Add(time.Hour), FamilyExpiresAt: now.Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	principal, err := resumeapi.NewAgentPrincipal(h.user.ID, grant.ID, token.ID, digest)
	if err != nil {
		t.Fatal(err)
	}
	return agentGrant{principal: principal, clientID: client.ID}
}

func requireAgent(t *testing.T, response resumeapi.AgentResponse, status int, want string) {
	t.Helper()
	var body, fragment any
	if err := json.Unmarshal(response.Body, &body); err != nil {
		t.Fatalf("decode %s: %v", response.Body, err)
	}
	if err := json.Unmarshal([]byte(want), &fragment); err != nil {
		t.Fatalf("decode %s: %v", want, err)
	}
	if response.Status != status || !holdsJSON(body, fragment) {
		t.Fatalf("agent response = %d %s, want %d %s", response.Status, response.Body, status, want)
	}
}

func holdsJSON(got, want any) bool {
	members, ok := want.(map[string]any)
	if !ok {
		return reflect.DeepEqual(got, want)
	}
	held, ok := got.(map[string]any)
	if !ok {
		return false
	}
	for name, value := range members {
		member, found := held[name]
		if !found || !holdsJSON(member, value) {
			return false
		}
	}
	return true
}

func createCall(payload string) AgentCall {
	return AgentCall{Operation: AgentCreateEntry, IdempotencyKey: uuid.NewString(), Payload: []byte(payload)}
}

func updateCall(id uuid.UUID, revision, payload string) AgentCall {
	return AgentCall{Operation: AgentUpdateEntry, IdempotencyKey: uuid.NewString(), EntryID: id.String(), Revision: revision, Payload: []byte(payload)}
}

func TestAgentTracks_WritesMarkTheAssistant(t *testing.T) {
	h := newHarness(t)
	agent := h.agent(t, "tracks:read tracks:write")
	owned := h.create(t, entryBody)
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), agent.principal, createCall(entryBody)), 201, `{"data":{"createdBy":"agent","updatedBy":"agent"}}`)
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), agent.principal, updateCall(owned.ID, "1", entryBody)), 200, `{"data":{"createdBy":"owner","updatedBy":"agent"}}`)
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), agent.principal, AgentCall{Operation: AgentListEntries, Query: url.Values{"limit": {"1"}}}), 200, `{"data":{"total":2}}`)
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), agent.principal, AgentCall{Operation: AgentGetEntry, EntryID: owned.ID.String()}), 200, `{"data":{"revision":"2"}}`)
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), agent.principal, AgentCall{
		Operation: AgentDeleteEntry, IdempotencyKey: uuid.NewString(), EntryID: owned.ID.String(), Revision: "2",
	}), 200, `{"data":{"deleted":true}}`)
}

func TestAgentTracks_AGrantWithoutTheScopeWritesNothing(t *testing.T) {
	h := newHarness(t)
	entry := h.create(t, entryBody)
	for _, scopes := range []string{"resumes:read resumes:write projects:read projects:write", "tracks:read"} {
		agent := h.agent(t, scopes)
		for _, call := range []AgentCall{
			createCall(entryBody),
			updateCall(entry.ID, "1", entryBody),
			{Operation: AgentDeleteEntry, IdempotencyKey: uuid.NewString(), EntryID: entry.ID.String(), Revision: "1"},
		} {
			requireAgent(t, h.svc.ExecuteAgent(t.Context(), agent.principal, call), 403, `{"error":{"code":"scope_denied"}}`)
		}
	}
	listed := h.request(t, "GET", tracksPath, "", "", "")
	if !strings.Contains(listed.Body.String(), `"total":1`) || entryOf(t, h.request(t, "GET", tracksPath+"/"+entry.ID.String(), "", "", "")).Revision != 1 {
		t.Fatalf("a denied call wrote: %s", listed.Body)
	}
}

func TestAgentTracks_SettingAProjectNeedsProjectsRead(t *testing.T) {
	h := newHarness(t)
	own := h.project(t, h.user.ID, "atlas")
	second := h.project(t, h.user.ID, "beacon")
	foreign := h.project(t, h.newAccount(t).user.ID, "foreign")
	entry := h.create(t, withProject(entryBody, own.ID))
	writer := h.agent(t, "tracks:write")
	for _, id := range []uuid.UUID{own.ID, foreign.ID, uuid.New()} {
		requireAgent(t, h.svc.ExecuteAgent(t.Context(), writer.principal, createCall(withProject(entryBody, id))), 403, `{"error":{"code":"scope_denied"}}`)
	}
	for _, id := range []uuid.UUID{second.ID, foreign.ID} {
		requireAgent(t, h.svc.ExecuteAgent(t.Context(), writer.principal, updateCall(entry.ID, "1", withProject(entryBody, id))), 403, `{"error":{"code":"scope_denied"}}`)
	}
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), writer.principal, updateCall(entry.ID, "1", withProject(entryBody, own.ID))), 200, `{"data":{"projectId":"`+own.ID.String()+`"}}`)
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), writer.principal, updateCall(entry.ID, "2", entryBody)), 200, `{"data":{"projectId":null}}`)
	reader := h.agent(t, "projects:read tracks:write")
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), reader.principal, updateCall(entry.ID, "3", withProject(entryBody, second.ID))), 200, `{"data":{"projectId":"`+second.ID.String()+`"}}`)
	requireAgent(t, h.svc.ExecuteAgent(t.Context(), reader.principal, createCall(withProject(entryBody, foreign.ID))), 404, `{"error":{"code":"project_not_found"}}`)
}

func TestAgentTracks_GrantNarrowedWhileTheWriteWaits(t *testing.T) {
	h := newHarness(t)
	agent := h.agent(t, "tracks:write")
	ctx := t.Context()
	done := make(chan resumeapi.AgentResponse, 1)
	err := pgx.BeginFunc(ctx, h.pool, func(tx pgx.Tx) error {
		q := h.q.WithTx(tx)
		if _, err := q.LockUserForResumeWrite(ctx, h.user.ID); err != nil {
			return err
		}
		if _, err := q.UpsertOAuthGrant(ctx, store.UpsertOAuthGrantParams{
			UserID: h.user.ID, ClientID: agent.clientID, Scopes: "tracks:read", CreatedAt: time.Now(), AuthEpoch: h.user.AuthEpoch,
		}); err != nil {
			return err
		}
		var pid int32
		if err := tx.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&pid); err != nil {
			return err
		}
		go func() { done <- h.svc.ExecuteAgent(ctx, agent.principal, createCall(entryBody)) }()
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			var blocked int
			if err := h.pool.QueryRow(ctx, "SELECT count(*) FROM pg_stat_activity WHERE $1::int = ANY(pg_blocking_pids(pid))", pid).Scan(&blocked); err != nil {
				return err
			}
			if blocked > 0 {
				return nil
			}
			time.Sleep(5 * time.Millisecond)
		}
		return errors.New("the write never waited on the owner lock")
	})
	if err != nil {
		t.Fatal(err)
	}
	requireAgent(t, <-done, 403, `{"error":{"code":"scope_denied"}}`)
}
