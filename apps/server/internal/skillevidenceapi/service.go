package skillevidenceapi

import (
	"context"
	"net/http"
	"net/url"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/project"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/skillevidence"
	"danny.vn/aboutme/apps/server/internal/store"
)

const Path = "/api/v1/skill-evidence"

const resumeIDParameter = "resumeId"

type Documents interface {
	SkillDocumentsTx(context.Context, *store.Queries, uuid.UUID) ([]resumeapi.SkillDocument, error)
}

type EvidenceCapability interface {
	Enabled() bool
}

type Options struct {
	Sessions  *auth.SessionManager
	ReadLimit api.Middleware
	Documents Documents
	Evidence  EvidenceCapability
	Aliases   *skillevidence.Aliases
}

type Service struct {
	pool      *store.Pool
	q         *store.Queries
	projects  *project.Store
	sessions  *auth.SessionManager
	readLimit api.Middleware
	documents Documents
	evidence  EvidenceCapability
	aliases   *skillevidence.Aliases
	readHook  func()
}

func New(pool *store.Pool, opts Options) *Service {
	return &Service{
		pool: pool, q: store.New(pool), projects: project.NewStore(), sessions: opts.Sessions,
		readLimit: opts.ReadLimit, documents: opts.Documents, evidence: opts.Evidence, aliases: opts.Aliases,
	}
}

func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle(Path, http.HandlerFunc(s.dispatch))
}

func (s *Service) dispatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", api.CacheControlNoStore)
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		api.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed on this route")
		return
	}
	if s.readLimit == nil || !s.ready() {
		writeError(w, internalError())
		return
	}
	auth.RequireSession(s.sessions)(s.readLimit(http.HandlerFunc(s.read))).ServeHTTP(w, r)
}

func (s *Service) ready() bool { return s.documents != nil && s.aliases != nil }

func (s *Service) read(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.SessionFromContext(r.Context())
	if !ok {
		writeError(w, sessionError())
		return
	}
	resumeID, ok := resumeFilter(r)
	if !ok {
		writeError(w, requestError())
		return
	}
	s.readFor(r.Context(), w, sess.UserID, resumeID)
}

func (s *Service) readFor(ctx context.Context, w http.ResponseWriter, owner uuid.UUID, resumeID *uuid.UUID) {
	view, err := s.view(ctx, owner, resumeID)
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	api.WriteData(w, http.StatusOK, view)
}

func resumeFilter(r *http.Request) (*uuid.UUID, bool) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		return nil, false
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return nil, false
	}
	if len(query) == 0 {
		return nil, true
	}
	values := query[resumeIDParameter]
	if len(query) != 1 || len(values) != 1 {
		return nil, false
	}
	return parseResumeID(values[0])
}

func parseResumeID(raw string) (*uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	if err != nil || len(raw) != len(uuid.Nil.String()) {
		return nil, false
	}
	return &id, true
}
