package projectapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/resumeclaim"
	"danny.vn/aboutme/apps/server/internal/store"
)

const (
	verbAccept = "accept"
	verbReject = "reject"
)

type proposalRoute struct {
	method, path, operation string
	handle                  http.HandlerFunc
}

func (s *Service) proposalRoutes() []proposalRoute {
	collection := projectsPath + "/{id}/proposals"
	return []proposalRoute{
		{method: http.MethodGet, path: collection, operation: "listProjectProposals", handle: s.listProposals},
		{method: http.MethodPost, path: collection + "/{proposalId}/accept", operation: "acceptProjectProposal", handle: s.acceptProposal},
		{method: http.MethodPost, path: collection + "/{proposalId}/reject", operation: "rejectProjectProposal", handle: s.rejectProposal},
	}
}

func (s *Service) registerProposals(mux *http.ServeMux) {
	for _, route := range s.proposalRoutes() {
		mux.Handle(route.path, s.proposalHandler(route))
	}
}

func (s *Service) proposalHandler(route proposalRoute) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", api.CacheControlNoStore)
		if auth.RefusesAuthorization(s.sessions, r) {
			writeError(w, mapError(project.ErrNotFound))
			return
		}
		if s.readLimit == nil || s.writeLimit == nil || s.allowSlug == nil || s.links == nil {
			writeError(w, internalError())
			return
		}
		read := route.method == http.MethodGet
		if r.Method != route.method && (!read || r.Method != http.MethodHead) {
			w.Header().Set("Allow", route.method)
			api.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed on this route")
			return
		}
		open := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !s.changeReview {
				writeError(w, mapError(project.ErrNotFound))
				return
			}
			route.handle(w, r)
		})
		handler := s.readLimit(open)
		if !read {
			handler = auth.RequireCSRF(s.origin)(s.writeLimit(open))
		}
		auth.RequireOperationSession(s.sessions, route.operation)(handler).ServeHTTP(w, r)
	})
}

type projectValuesBody struct {
	Slug string `json:"slug"`
	project.Document
}

type proposalAssistant struct {
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
}

type listedProposal struct {
	ID        uuid.UUID          `json:"id"`
	Assistant proposalAssistant  `json:"assistant"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
	ExpiresAt time.Time          `json:"expiresAt"`
	Sequence  int64              `json:"sequence"`
	Kind      string             `json:"kind"`
	Status    string             `json:"status"`
	Proposed  *projectValuesBody `json:"proposed"`
	Claims    []resumeclaim.Item `json:"claims"`
}

type proposalList struct {
	Revision           int64             `json:"revision,string"`
	Current            projectValuesBody `json:"current"`
	PublishedResumeIDs []uuid.UUID       `json:"publishedResumeIds"`
	Proposals          []listedProposal  `json:"proposals"`
}

func (s *Service) listProposals(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil || !plainRequest(r) {
		writeError(w, requestError())
		return
	}
	sess, ok := auth.SessionFromContext(r.Context())
	if !ok {
		writeError(w, sessionError())
		return
	}
	ctx := r.Context()
	var list proposalList
	if err = s.snapshot(ctx, func(q *store.Queries) error {
		var readErr error
		list, readErr = s.proposalsOf(ctx, q, sess.UserID, id)
		return readErr
	}); err != nil {
		writeError(w, mapError(err))
		return
	}
	api.WriteData(w, http.StatusOK, list)
}

func (s *Service) proposalsOf(ctx context.Context, q *store.Queries, owner, id uuid.UUID) (proposalList, error) {
	current, err := s.projects.GetTx(ctx, q, owner, id)
	if err != nil {
		return proposalList{}, err
	}
	published, err := s.links.PublishedLinks(ctx, q, owner, id)
	if err != nil {
		return proposalList{}, err
	}
	pending, err := proposal.ListProject(ctx, q, owner, id, s.now())
	if err != nil {
		return proposalList{}, err
	}
	out := proposalList{
		Revision: current.Revision, Current: projectValuesBody{Slug: current.Slug, Document: current.Document},
		PublishedResumeIDs: published, Proposals: make([]listedProposal, len(pending)),
	}
	for i, item := range pending {
		stale, staleErr := item.Stale(current.Revision)
		if staleErr != nil {
			return proposalList{}, staleErr
		}
		described := listedProposal{
			ID: item.ID, Assistant: proposalAssistant{Name: item.ClientName, Connected: item.Connected},
			CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt, ExpiresAt: item.ExpiresAt,
			Sequence: item.Sequence, Kind: item.Kind, Status: proposal.StatePending,
		}
		if stale {
			described.Status = "stale"
		}
		if item.Result != nil {
			described.Proposed = &projectValuesBody{Slug: item.Result.Slug, Document: item.Result.Document}
		}
		var proposed *project.Document
		if item.Result != nil {
			proposed = &item.Result.Document
		}
		claims := resumeclaim.ForProject(current.Document, proposed, item.Claims, item.Sequence)
		described.Claims = resumeclaim.Items(claims, []string{resumeclaim.ProjectPart})
		out.Proposals[i] = described
	}
	return out, nil
}

type proposalCall struct {
	actor    mutationActor
	request  mutationRequest
	project  uuid.UUID
	proposal uuid.UUID
	revision int64
	sequence int64
}

func (s *Service) readProposalCall(r *http.Request, verb string) (proposalCall, *clientError) {
	var call proposalCall
	headers, headerErr := parseProposalHeaders(r, verb)
	if headerErr != nil {
		return call, headerErr
	}
	project, projectErr := uuid.Parse(r.PathValue("id"))
	item, itemErr := uuid.Parse(r.PathValue("proposalId"))
	if projectErr != nil || itemErr != nil || r.URL.RawQuery != "" || r.URL.ForceQuery {
		return call, requestError()
	}
	body, bodyErr := readSmallBody(r)
	if bodyErr != nil {
		return call, bodyErr
	}
	shape := &api.JSONShape{Fields: map[string]*api.JSONShape{"sequence": {Kind: api.JSONInteger}}, Required: []string{"sequence"}}
	var input struct {
		Sequence int64 `json:"sequence"`
	}
	if err := strictBody(body, shape, &input); err != nil || input.Sequence < 1 {
		return call, requestError()
	}
	sess, ok := auth.SessionFromContext(r.Context())
	if !ok {
		return call, sessionError()
	}
	call = proposalCall{actor: s.sessionActor(sess), project: project, proposal: item, revision: headers.revision, sequence: input.Sequence}
	call.request = proposalRequest(verb, call, headers.key, body)
	return call, nil
}

func parseProposalHeaders(r *http.Request, verb string) (mutationHeaders, *clientError) {
	if verb == verbAccept {
		return parseEvidenceHeaders(r)
	}
	key, err := parseKey(r)
	if err != nil {
		return mutationHeaders{}, err
	}
	if len(r.Header.Values("If-Match")) > 0 {
		return mutationHeaders{}, failure(400, "precondition_not_supported", "If-Match is not supported for this operation")
	}
	return mutationHeaders{key: key}, nil
}

func proposalRequest(verb string, call proposalCall, key uuid.UUID, body []byte) mutationRequest {
	operation := sha256.Sum256([]byte("aboutme.project.proposal.operation.v1\x00" + verb + "\x00" + call.project.String() + "\x00" + call.proposal.String()))
	request := append(strconv.AppendInt(nil, call.revision, 10), 0)
	request = append(append(request, call.actor.caller...), 0)
	return mutationRequest{operation: hex.EncodeToString(operation[:]), key: key, hash: sha256.Sum256(append(request, body...))}
}
