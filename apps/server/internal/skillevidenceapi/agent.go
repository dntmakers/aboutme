package skillevidenceapi

import (
	"bytes"
	"context"
	"net/http"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
)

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
	w.WriteHeader(http.StatusOK)
	return w.body.Write(body)
}

func (s *Service) ExecuteAgent(ctx context.Context, principal resumeapi.AgentPrincipal, resumeID string) resumeapi.AgentResponse {
	w := &agentResponseWriter{header: make(http.Header)}
	w.header.Set("Cache-Control", api.CacheControlNoStore)
	id, ok := parseResumeID(resumeID)
	switch {
	case principal.UserID() == uuid.Nil || !s.ready():
		writeError(w, agentUnavailable())
	case !ok:
		writeError(w, requestError())
	default:
		s.readFor(ctx, w, principal.UserID(), id)
	}
	return resumeapi.AgentResponse{Status: w.status, Header: w.header, Body: w.body.Bytes()}
}
