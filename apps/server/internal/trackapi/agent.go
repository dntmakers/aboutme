package trackapi

import (
	"bytes"
	"context"
	"net/http"
	"net/url"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/oauthsrv"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/track"
)

type AgentOperation string

const (
	AgentListEntries AgentOperation = "list_track_entries"
	AgentGetEntry    AgentOperation = "get_track_entry"
	AgentCreateEntry AgentOperation = "create_track_entry"
	AgentUpdateEntry AgentOperation = "update_track_entry"
	AgentDeleteEntry AgentOperation = "delete_track_entry"
)

type AgentCall struct {
	Operation      AgentOperation
	IdempotencyKey string
	EntryID        string
	Revision       string
	Query          url.Values
	Payload        []byte
}

type agentResponseWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *agentResponseWriter) Header() http.Header { return w.header }

func (w *agentResponseWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
}

func (w *agentResponseWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.body.Write(body)
}

func (w *agentResponseWriter) response() resumeapi.AgentResponse {
	return resumeapi.AgentResponse{Status: w.status, Header: w.header.Clone(), Body: bytes.Clone(w.body.Bytes())}
}

func (s *Service) ExecuteAgent(ctx context.Context, principal resumeapi.AgentPrincipal, call AgentCall) resumeapi.AgentResponse {
	w := &agentResponseWriter{header: make(http.Header)}
	owner := principal.UserID()
	if owner == uuid.Nil {
		writeError(w, agentUnavailable())
		return w.response()
	}
	var method string
	item := false
	switch call.Operation {
	case AgentListEntries:
		filter, err := track.FilterOf(call.Query)
		if err != nil {
			writeError(w, mapError(err))
			return w.response()
		}
		s.list(ctx, w, owner, filter)
		return w.response()
	case AgentGetEntry:
		s.readOne(ctx, w, owner, call.EntryID)
		return w.response()
	case AgentCreateEntry:
		method = http.MethodPost
	case AgentUpdateEntry:
		method, item = http.MethodPut, true
	case AgentDeleteEntry:
		method, item = http.MethodDelete, true
	default:
		writeError(w, requestError())
		return w.response()
	}
	r, err := http.NewRequestWithContext(ctx, method, "https://agent.invalid"+tracksPath, bytes.NewReader(call.Payload))
	if err != nil {
		writeError(w, internalError())
		return w.response()
	}
	if item {
		r.SetPathValue("id", call.EntryID)
		r.Header.Set("If-Match", `"r`+call.Revision+`"`)
	}
	r.Header.Set("Idempotency-Key", call.IdempotencyKey)
	if method != http.MethodDelete {
		r.Header.Set("Content-Type", "application/json")
	}
	s.mutateAs(w, r, func(context.Context) (mutationActor, bool) {
		return mutationActor{owner: owner, caller: principal.Caller(), writer: track.WriterAgent, authorize: func(ctx context.Context, q *store.Queries) (bool, error) {
			scopes, scopeErr := resumeapi.RequireAgentScopesTx(ctx, q, principal, s.now(), oauthsrv.ScopeTracksWrite)
			if scopeErr != nil {
				return false, scopeErr
			}
			return scopes.Has(oauthsrv.ScopeProjectsRead), nil
		}}, true
	})
	return w.response()
}
