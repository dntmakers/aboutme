package mcpapi

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/trackapi"
)

var trackToolNames = []string{
	"create_track_entry", "delete_track_entry", "get_track_entry", "list_track_entries", "update_track_entry",
}

type trackHarness struct {
	*bearerHarness
}

func newTrackHarness(t *testing.T) *trackHarness {
	t.Helper()
	return &trackHarness{bearerHarness: newBearerHarness(t, "resumes:read")}
}

func (h *trackHarness) grantScopes(ctx context.Context, q *store.Queries, scopes string) error {
	_, err := q.UpsertOAuthGrant(ctx, store.UpsertOAuthGrantParams{
		UserID: h.user.ID, ClientID: h.grant.ClientID, Scopes: scopes, CreatedAt: h.clock.Now(), AuthEpoch: h.user.AuthEpoch,
	})
	return err
}

func (h *trackHarness) connect(t *testing.T, scopes string) *mcp.ClientSession {
	t.Helper()
	if err := h.grantScopes(t.Context(), store.New(h.pool), scopes); err != nil {
		t.Fatalf("store grant %q: %v", scopes, err)
	}
	raw, _ := h.createToken(t, oauthsrv.TokenKindAccess)
	handler, err := NewServer(ServerDependencies{
		Bearer: h.bearer, Resumes: &recordingAgentExecutor{}, Projects: &recordingProjectExecutor{}, SkillEvidence: &recordingSkillEvidence{},
		Tracks: trackapi.New(h.pool, resume.NewIdempotencyStore(h.pool), trackapi.Options{Clock: h.clock.Now}),
		Rates:  mustTestMCPRates(t), MaxRequestBodyBytes: maxMCPRequestBytes,
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return connectMCPClient(t, server.URL, raw, "")
}

func callTrack(t *testing.T, session *mcp.ClientSession, name string, arguments map[string]any) *mcp.CallToolResult {
	t.Helper()
	result, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: arguments})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return result
}

func trackResult(t *testing.T, result *mcp.CallToolResult) map[string]any {
	t.Helper()
	output, ok := result.StructuredContent.(map[string]any)
	if result.IsError || !ok {
		t.Fatalf("result = %+v", result)
	}
	return output
}

func toolEntry() map[string]any {
	return map[string]any{"date": "2026-01-02", "kind": "learning", "title": "Indexes"}
}

func TestTrackTools_FiveToolsWriteAsTheAssistant(t *testing.T) {
	h := newTrackHarness(t)
	session := h.connect(t, "tracks:read tracks:write")
	created := trackResult(t, callTrack(t, session, "create_track_entry", map[string]any{
		"idempotency_key": uuid.NewString(), "entry": toolEntry(),
	}))
	entry, ok := created["entry"].(map[string]any)
	if !ok || created["revision"] != "1" || entry["createdBy"] != "agent" || entry["updatedBy"] != "agent" {
		t.Fatalf("create = %v", created)
	}
	id := entry["id"]
	replacement := toolEntry()
	replacement["title"] = "Indexes again"
	updated := trackResult(t, callTrack(t, session, "update_track_entry", map[string]any{
		"idempotency_key": uuid.NewString(), "entry_id": id, "revision": "1", "entry": replacement,
	}))
	if updated["revision"] != "2" {
		t.Fatalf("update = %v", updated)
	}
	requireProjectToolError(t, session, "update_track_entry", map[string]any{
		"idempotency_key": uuid.NewString(), "entry_id": id, "revision": "1", "entry": replacement,
	}, "revision_conflict")
	got := trackResult(t, callTrack(t, session, "get_track_entry", map[string]any{"entry_id": id}))
	if stored, held := got["entry"].(map[string]any); !held || stored["title"] != "Indexes again" {
		t.Fatalf("get = %v", got)
	}
	listed := trackResult(t, callTrack(t, session, "list_track_entries", map[string]any{"kind": "learning", "query": "again", "limit": 1}))
	if entries, held := listed["entries"].([]any); !held || len(entries) != 1 || listed["total"] != float64(1) || listed["next_cursor"] != nil {
		t.Fatalf("list = %v", listed)
	}
	deleted := trackResult(t, callTrack(t, session, "delete_track_entry", map[string]any{
		"idempotency_key": uuid.NewString(), "entry_id": id, "revision": "2",
	}))
	if deleted["id"] != id || deleted["deleted"] != true {
		t.Fatalf("delete = %v", deleted)
	}
}

func TestTrackTools_DenyGrantsWithoutTheScope(t *testing.T) {
	h := newTrackHarness(t)
	session := h.connect(t, "resumes:read resumes:write projects:read projects:write")
	id := uuid.NewString()
	for name, arguments := range map[string]map[string]any{
		"list_track_entries": {},
		"get_track_entry":    {"entry_id": id},
		"create_track_entry": {"idempotency_key": uuid.NewString(), "entry": toolEntry()},
		"update_track_entry": {"idempotency_key": uuid.NewString(), "entry_id": id, "revision": "1", "entry": toolEntry()},
		"delete_track_entry": {"idempotency_key": uuid.NewString(), "entry_id": id, "revision": "1"},
	} {
		requireProjectToolError(t, session, name, arguments, "scope_denied")
	}
}

func TestTrackTools_GrantNarrowedWhileTheWriteWaits(t *testing.T) {
	h := newTrackHarness(t)
	session := h.connect(t, "tracks:read tracks:write")
	outcome := changeGrantWhileCallWaits(t, h.bearerHarness, func(ctx context.Context, q *store.Queries) error {
		return h.grantScopes(ctx, q, "tracks:read")
	}, func() (*mcp.CallToolResult, error) {
		return callProjectTool(session, "create_track_entry", map[string]any{"idempotency_key": uuid.NewString(), "entry": toolEntry()})
	})
	if outcome.err != nil || !outcome.waited || toolErrorText(outcome.result) != "scope_denied" {
		t.Fatalf("outcome = %+v", outcome)
	}
}
