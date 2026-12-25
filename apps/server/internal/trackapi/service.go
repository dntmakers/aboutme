package trackapi

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/track"
)

const tracksPath = "/api/v1/tracks"

type Options struct {
	Sessions     *auth.SessionManager
	PublicOrigin string
	ReadLimit    api.Middleware
	WriteLimit   api.Middleware
	Clock        func() time.Time
}

type idempotencyStore interface {
	Inspect(context.Context, uuid.UUID, string, uuid.UUID, [32]byte) (resume.StoredResponse, bool, error)
	Execute(context.Context, uuid.UUID, string, uuid.UUID, [32]byte, func(*store.Queries) (resume.StoredResponse, error)) (resume.ExecuteResult, error)
}

type Service struct {
	pool        *store.Pool
	q           *store.Queries
	tracks      *track.Store
	idempotency idempotencyStore
	sessions    *auth.SessionManager
	origin      string
	readLimit   api.Middleware
	writeLimit  api.Middleware
	now         func() time.Time
}

func New(pool *store.Pool, idem *resume.IdempotencyStore, opts Options) *Service {
	if opts.Clock == nil {
		opts.Clock = time.Now
	}
	return &Service{pool: pool, q: store.New(pool), tracks: track.NewStore(), idempotency: idem, sessions: opts.Sessions, origin: opts.PublicOrigin, readLimit: opts.ReadLimit, writeLimit: opts.WriteLimit, now: opts.Clock}
}

func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	for _, path := range []string{tracksPath, tracksPath + "/{id}"} {
		mux.Handle(path, http.HandlerFunc(s.dispatch))
	}
}

func (s *Service) dispatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", api.CacheControlNoStore)
	if s.readLimit == nil || s.writeLimit == nil {
		writeError(w, internalError())
		return
	}
	item := r.PathValue("id") != ""
	var handler http.Handler
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		operation := "listTrackEntries"
		if item {
			operation = "getTrackEntry"
		}
		handler = auth.RequireOperationSession(s.sessions, operation)(s.readLimit(http.HandlerFunc(s.read)))
	case http.MethodPost:
		if !item {
			handler = auth.RequireOperationSession(s.sessions, "createTrackEntry")(auth.RequireCSRF(s.origin)(s.writeLimit(http.HandlerFunc(s.mutate))))
		}
	case http.MethodPut, http.MethodDelete:
		if item {
			operation := "replaceTrackEntry"
			if r.Method == http.MethodDelete {
				operation = "deleteTrackEntry"
			}
			handler = auth.RequireOperationSession(s.sessions, operation)(auth.RequireCSRF(s.origin)(s.writeLimit(http.HandlerFunc(s.mutate))))
		}
	}
	if handler == nil {
		allow := "GET, POST"
		if item {
			allow = "DELETE, GET, PUT"
		}
		w.Header().Set("Allow", allow)
		api.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed on this route")
		return
	}
	handler.ServeHTTP(w, r)
}

func (s *Service) reauthenticate(ctx context.Context, q *store.Queries, sess store.Session) error {
	user, err := q.GetUserForUpdate(ctx, sess.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrSessionInvalid
	}
	if err != nil {
		return err
	}
	current, err := q.GetSessionByIDForUpdate(ctx, sess.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.ErrSessionInvalid
	}
	if err != nil {
		return err
	}
	if current.UserID != user.ID || current.AuthEpoch != user.AuthEpoch || subtle.ConstantTimeCompare(current.CSRFSecret, sess.CSRFSecret) != 1 {
		return auth.ErrSessionInvalid
	}
	return auth.RequireLiveSession(current, s.now())
}
