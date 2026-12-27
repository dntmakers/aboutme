package trackapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/track"
)

type mutationActor struct {
	owner     uuid.UUID
	caller    string
	writer    string
	authorize func(context.Context, *store.Queries) (mayLinkProject bool, err error)
}

type deleteResult struct {
	ID      uuid.UUID `json:"id"`
	Deleted bool      `json:"deleted"`
}

func (s *Service) sessionActor(sess store.Session) mutationActor {
	return mutationActor{
		owner: sess.UserID, caller: resumeapi.SessionCaller, writer: track.WriterOwner,
		authorize: func(ctx context.Context, q *store.Queries) (bool, error) {
			return true, s.reauthenticate(ctx, q, sess)
		},
	}
}

func (s *Service) mutate(w http.ResponseWriter, r *http.Request) {
	s.mutateAs(w, r, func(ctx context.Context) (mutationActor, bool) {
		sess, ok := auth.SessionFromContext(ctx)
		if !ok {
			return mutationActor{}, false
		}
		return s.sessionActor(sess), true
	})
}

func (s *Service) mutateAs(w http.ResponseWriter, r *http.Request, actorOf func(context.Context) (mutationActor, bool)) {
	headers, headerErr := parseHeaders(r)
	if headerErr != nil {
		writeError(w, headerErr)
		return
	}
	if r.URL.RawQuery != "" || r.URL.ForceQuery || len(r.Header.Values("Authorization")) > 0 {
		writeError(w, requestError())
		return
	}
	var id uuid.UUID
	if r.Method != http.MethodPost {
		var err error
		if id, err = uuid.Parse(r.PathValue("id")); err != nil {
			writeError(w, requestError())
			return
		}
	}
	body, input, inputErr := decodeInput(r)
	if inputErr != nil {
		writeError(w, inputErr)
		return
	}
	actor, ok := actorOf(r.Context())
	if !ok {
		writeError(w, sessionError())
		return
	}
	operation, fingerprint := identity(r.Method, id, headers.revision, actor.caller, body)
	cached, replayed, err := s.idempotency.Inspect(r.Context(), actor.owner, operation, headers.key, fingerprint)
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	if replayed {
		writeStored(w, cached)
		return
	}
	call := mutation{method: r.Method, actor: actor, id: id, revision: headers.revision, input: input}
	ctx := r.Context()
	result, err := s.idempotency.Execute(ctx, actor.owner, operation, headers.key, fingerprint,
		func(q *store.Queries) (resume.StoredResponse, error) { return s.apply(ctx, q, call) })
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	writeStored(w, result.Response)
}

type mutation struct {
	method   string
	actor    mutationActor
	id       uuid.UUID
	revision int64
	input    track.Content
}

func (s *Service) apply(ctx context.Context, q *store.Queries, m mutation) (resume.StoredResponse, error) {
	mayLink, err := m.actor.authorize(ctx, q)
	if err != nil {
		return resume.StoredResponse{}, err
	}
	switch m.method {
	case http.MethodDelete:
		if err = s.tracks.DeleteTx(ctx, q, m.actor.owner, m.id, m.revision); err != nil {
			return resume.StoredResponse{}, err
		}
		return stored(http.StatusOK, deleteResult{ID: m.id, Deleted: true}, nil)
	case http.MethodPut:
		if !mayLink && m.input.ProjectID != nil {
			current, getErr := s.tracks.GetTx(ctx, q, m.actor.owner, m.id)
			if getErr != nil {
				return resume.StoredResponse{}, getErr
			}
			if current.ProjectID == nil || *current.ProjectID != *m.input.ProjectID {
				return resume.StoredResponse{}, resumeapi.ErrAgentScopeDenied
			}
		}
		entry, replaceErr := s.tracks.ReplaceTx(ctx, q, m.actor.owner, m.id, m.revision, m.input, m.actor.writer, s.now())
		if replaceErr != nil {
			return resume.StoredResponse{}, replaceErr
		}
		return stored(http.StatusOK, entry, map[string]string{"ETag": revisionTag(entry.Revision)})
	default:
		if !mayLink && m.input.ProjectID != nil {
			return resume.StoredResponse{}, resumeapi.ErrAgentScopeDenied
		}
		entry, createErr := s.tracks.CreateTx(ctx, q, m.actor.owner, m.input, m.actor.writer, s.now())
		if createErr != nil {
			return resume.StoredResponse{}, createErr
		}
		return stored(http.StatusCreated, entry, map[string]string{"Location": tracksPath + "/" + entry.ID.String(), "ETag": revisionTag(entry.Revision)})
	}
}

func decodeInput(r *http.Request) ([]byte, track.Content, *clientError) {
	if r.Body == nil {
		r.Body = http.NoBody
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, track.MaxRequestBytes+1))
	if err != nil {
		return nil, track.Content{}, requestError()
	}
	if len(body) > track.MaxRequestBytes {
		return nil, track.Content{}, failure(http.StatusRequestEntityTooLarge, "body_too_large", "request body exceeds the 65536 byte limit")
	}
	if r.Method == http.MethodDelete {
		if len(body) > 0 {
			return nil, track.Content{}, requestError()
		}
		return body, track.Content{}, nil
	}
	var input track.Content
	if err = track.Decode(body, &input); err != nil {
		return nil, track.Content{}, decodeError(err)
	}
	return body, input, nil
}

func stored(status int, data any, headers map[string]string) (resume.StoredResponse, error) {
	body, err := json.Marshal(struct {
		Data any `json:"data"`
	}{Data: data})
	if err != nil {
		return resume.StoredResponse{}, err
	}
	return resume.StoredResponse{Status: status, Body: body, Headers: headers}, nil
}

func writeStored(w http.ResponseWriter, response resume.StoredResponse) {
	for name, value := range response.Headers {
		w.Header().Set(name, value)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(response.Status)
	if _, err := w.Write(response.Body); err != nil {
		return
	}
}
