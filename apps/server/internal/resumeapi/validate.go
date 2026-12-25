package resumeapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
)

var ErrAgentAccessUnavailable = errors.New("resumeapi: agent access unavailable")

type AgentPrincipal struct {
	userID      uuid.UUID
	grantID     uuid.UUID
	tokenID     uuid.UUID
	tokenDigest [32]byte
}

func NewAgentPrincipal(userID, grantID, tokenID uuid.UUID, tokenDigest [32]byte) (AgentPrincipal, error) {
	if userID == uuid.Nil || grantID == uuid.Nil || tokenID == uuid.Nil || tokenDigest == [32]byte{} {
		return AgentPrincipal{}, ErrAgentAccessUnavailable
	}
	return AgentPrincipal{userID: userID, grantID: grantID, tokenID: tokenID, tokenDigest: tokenDigest}, nil
}

func (p AgentPrincipal) valid() bool {
	return p.userID != uuid.Nil && p.grantID != uuid.Nil && p.tokenID != uuid.Nil && p.tokenDigest != [32]byte{}
}

func (p AgentPrincipal) GrantID() uuid.UUID { return p.grantID }

func (p AgentPrincipal) UserID() uuid.UUID { return p.userID }

const SessionCaller = "session"

func (p AgentPrincipal) Caller() string { return "grant:" + p.grantID.String() }

type agentPrincipalContextKey struct{}

func contextWithAgentPrincipal(ctx context.Context, principal AgentPrincipal) context.Context {
	return context.WithValue(ctx, agentPrincipalContextKey{}, principal)
}

func agentPrincipalFromContext(ctx context.Context) (AgentPrincipal, bool) {
	principal, ok := ctx.Value(agentPrincipalContextKey{}).(AgentPrincipal)
	return principal, ok
}

type AgentOperation string

const (
	AgentListResumes           AgentOperation = "list_resumes"
	AgentGetResume             AgentOperation = "get_resume"
	AgentCreateResume          AgentOperation = "create_resume"
	AgentDeleteResume          AgentOperation = "delete_resume"
	AgentUpdateResumeMetadata  AgentOperation = "update_resume_metadata"
	AgentUpsertEntry           AgentOperation = "upsert_entry"
	AgentDeleteEntry           AgentOperation = "delete_entry"
	AgentUpdateSection         AgentOperation = "update_section"
	AgentUpdateStructure       AgentOperation = "update_structure"
	AgentUpdatePersonalDetails AgentOperation = "update_personal_details"
	AgentUpdateCustomization   AgentOperation = "update_customization"
	AgentGetPhoto              AgentOperation = "get_photo"
	AgentUploadPhoto           AgentOperation = "upload_photo"
	AgentUpdatePhotoCrop       AgentOperation = "update_photo_crop"
	AgentDeletePhoto           AgentOperation = "delete_photo"
	AgentLinkProject           AgentOperation = "link_project"
	AgentRefreshProjectEntry   AgentOperation = "refresh_project_entry"
	AgentListProposals         AgentOperation = "list_proposals"
)

type agentRoute struct {
	method   string
	handler  func(*Service, http.ResponseWriter, *http.Request)
	existing bool
}

var agentRoutes = map[AgentOperation]agentRoute{
	AgentListResumes:           {http.MethodGet, (*Service).handleListResumes, false},
	AgentGetResume:             {http.MethodGet, (*Service).handleGetResume, false},
	AgentListProposals:         {http.MethodGet, (*Service).handleListAgentProposals, false},
	AgentGetPhoto:              {http.MethodGet, (*Service).handleGetResumePhoto, false},
	AgentCreateResume:          {http.MethodPost, (*Service).handleCreateResume, false},
	AgentDeleteResume:          {http.MethodDelete, (*Service).handleDeleteResume, true},
	AgentUpdateResumeMetadata:  {http.MethodPatch, (*Service).handleUpdateResumeMetadata, true},
	AgentUpsertEntry:           {http.MethodPatch, (*Service).handleUpsertResumeEntry, true},
	AgentDeleteEntry:           {http.MethodDelete, (*Service).handleDeleteResumeEntry, true},
	AgentUpdateSection:         {http.MethodPatch, (*Service).handleUpdateResumeSection, true},
	AgentUpdateStructure:       {http.MethodPatch, (*Service).handleUpdateResumeStructure, true},
	AgentUpdatePersonalDetails: {http.MethodPatch, (*Service).handleUpdateResumePersonalDetails, true},
	AgentUpdateCustomization:   {http.MethodPatch, (*Service).handleUpdateResumeCustomization, true},
	AgentUploadPhoto:           {http.MethodPost, (*Service).handleUploadResumePhoto, true},
	AgentUpdatePhotoCrop:       {http.MethodPatch, (*Service).handleUpdateResumePhotoCrop, true},
	AgentDeletePhoto:           {http.MethodDelete, (*Service).handleDeleteResumePhoto, true},
	AgentLinkProject:           {http.MethodPost, (*Service).handleLinkResumeProject, true},
	AgentRefreshProjectEntry:   {http.MethodPost, (*Service).handleRefreshResumeProjectEntry, true},
}

type AgentCall struct {
	Operation      AgentOperation
	IdempotencyKey string
	ResumeID       string
	Revision       string
	SectionKey     string
	EntryID        string
	Payload        json.RawMessage
	File           []byte
	Source         *resumeclaim.Source
}

type AgentResponse struct {
	Status int
	Header http.Header
	Body   []byte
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

func (w *agentResponseWriter) SetReadDeadline(time.Time) error { return nil }

func (s *Service) ExecuteAgent(ctx context.Context, principal AgentPrincipal, call AgentCall) AgentResponse {
	w := &agentResponseWriter{header: make(http.Header)}
	if !principal.valid() {
		writeResumeError(w, mapMutationError(ErrAgentAccessUnavailable))
		return AgentResponse{Status: w.status, Header: w.header.Clone(), Body: bytes.Clone(w.body.Bytes())}
	}
	route, ok := agentRoutes[call.Operation]
	if !ok {
		writeResumeError(w, &clientError{Status: http.StatusBadRequest, Code: "request_invalid", Message: "agent operation is invalid"})
		return AgentResponse{Status: w.status, Header: w.header.Clone(), Body: bytes.Clone(w.body.Bytes())}
	}
	method, body, contentType := route.method, []byte(call.Payload), ""
	if call.Operation == AgentUploadPhoto {
		var encodeErr error
		body, contentType, encodeErr = encodeAgentPhoto(call.File)
		if encodeErr != nil {
			writeResumeError(w, internalClientError())
			return AgentResponse{Status: w.status, Header: w.header.Clone(), Body: bytes.Clone(w.body.Bytes())}
		}
	}
	agentContext := contextWithAgentSource(contextWithAgentPrincipal(ctx, principal), call.Source)
	request, err := http.NewRequestWithContext(agentContext, method, "https://agent.invalid/", bytes.NewReader(body))
	if err != nil {
		writeResumeError(w, internalClientError())
		return AgentResponse{Status: w.status, Header: w.header.Clone(), Body: bytes.Clone(w.body.Bytes())}
	}
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	} else if method != http.MethodGet && method != http.MethodDelete {
		request.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && call.IdempotencyKey != "" {
		request.Header.Set("Idempotency-Key", call.IdempotencyKey)
	}
	if route.existing {
		request.Header.Set("If-Match", `"r`+call.Revision+`"`)
	}
	request.SetPathValue("id", call.ResumeID)
	request.SetPathValue("sectionKey", call.SectionKey)
	request.SetPathValue("entryId", call.EntryID)
	route.handler(s, w, request)
	return AgentResponse{Status: w.status, Header: w.header.Clone(), Body: bytes.Clone(w.body.Bytes())}
}

func encodeAgentPhoto(file []byte) ([]byte, string, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "photo")
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(file); err != nil {
		return nil, "", err
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return body.Bytes(), writer.FormDataContentType(), nil
}

func requestUserID(r *http.Request) (uuid.UUID, *clientError) {
	if principal, ok := agentPrincipalFromContext(r.Context()); ok {
		return principal.userID, nil
	}
	if session, ok := auth.SessionFromContext(r.Context()); ok {
		return session.UserID, nil
	}
	return uuid.Nil, &clientError{Status: http.StatusUnauthorized, Code: "session_required", Message: "a valid session is required"}
}
