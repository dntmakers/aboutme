package sharedreviewapi

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/store"
)

type Dependencies struct {
	Reviews        *sharedreview.Service
	Sessions       *auth.SessionManager
	PublicOrigin   string
	TrustedProxies api.TrustedProxies
	ReadLimit      api.Middleware
	WriteLimit     api.Middleware
	Now            func() time.Time
	Logger         *slog.Logger
}

type Service struct {
	reviews    *sharedreview.Service
	sessions   *auth.SessionManager
	origin     string
	readLimit  api.Middleware
	writeLimit api.Middleware
	saveLimit  api.Middleware
	logger     *slog.Logger
}

func New(deps Dependencies) (*Service, error) {
	if deps.Reviews == nil || deps.Sessions == nil || deps.PublicOrigin == "" || deps.ReadLimit == nil || deps.WriteLimit == nil {
		return nil, errors.New("sharedreviewapi: missing dependency")
	}
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	return &Service{
		reviews: deps.Reviews, sessions: deps.Sessions, origin: deps.PublicOrigin,
		readLimit: deps.ReadLimit, writeLimit: deps.WriteLimit, logger: deps.Logger,
		saveLimit: api.RateLimit(api.RateLimiterConfig{
			Requests: sharedreview.SavesPerHour, Window: time.Hour, TrustedProxies: deps.TrustedProxies,
			Clock: deps.Now, Key: api.AccountKeyFunc, Logger: deps.Logger,
		}),
	}, nil
}

type limitClass uint8

const (
	readLimit limitClass = iota
	writeLimit
	saveLimit
)

type operation func(*Service, http.ResponseWriter, *http.Request, store.Session) error

type routeSpec struct {
	Method  string
	Pattern string
	Class   string
	Limit   limitClass
	Run     operation
}

func registeredRoutes() []routeSpec {
	const (
		target   = "/api/v1/review-targets/{slug}"
		reviews  = "/api/v1/reviews"
		received = "/api/v1/resumes/{id}/reviews"
		blocks   = "/api/v1/review-blocks"
	)
	return []routeSpec{
		{http.MethodGet, target, "review_target", readLimit, (*Service).getTarget},
		{http.MethodPut, target, "review_target", saveLimit, (*Service).saveReview},
		{http.MethodGet, reviews, "written_reviews", readLimit, (*Service).listWritten},
		{http.MethodGet, reviews + "/{reviewId}", "written_review", readLimit, (*Service).getWritten},
		{http.MethodDelete, reviews + "/{reviewId}", "written_review", writeLimit, (*Service).deleteWritten},
		{http.MethodGet, "/api/v1/review-counts", "review_counts", readLimit, (*Service).listCounts},
		{http.MethodGet, received, "received_reviews", readLimit, (*Service).listReceived},
		{http.MethodPost, received + "/seen", "received_reviews_seen", writeLimit, (*Service).markSeen},
		{http.MethodDelete, received + "/{reviewId}", "received_review", writeLimit, (*Service).deleteReceived},
		{http.MethodPatch, received + "/{reviewId}/comments/{commentId}", "received_review_comment", writeLimit, (*Service).setResolved},
		{http.MethodPost, received + "/{reviewId}/block", "received_review_block", writeLimit, (*Service).blockWriter},
		{http.MethodGet, blocks, "review_blocks", readLimit, (*Service).listBlocks},
		{http.MethodDelete, blocks + "/{blockId}", "review_block", writeLimit, (*Service).deleteBlock},
	}
}

func (s *Service) RegisterRoutes(mux *http.ServeMux) {
	patterns := make(map[string][]routeSpec)
	for _, route := range registeredRoutes() {
		patterns[route.Pattern] = append(patterns[route.Pattern], route)
	}
	for pattern, routes := range patterns {
		mux.Handle(pattern, s.dispatch(routes))
	}
}

func (s *Service) dispatch(routes []routeSpec) http.Handler {
	handlers := make(map[string]http.Handler, len(routes))
	methods := make([]string, len(routes))
	for i, route := range routes {
		handlers[route.Method] = s.chain(route)
		methods[i] = route.Method
	}
	slices.Sort(methods)
	allow := strings.Join(methods, ", ")
	if read, ok := handlers[http.MethodGet]; ok {
		handlers[http.MethodHead] = read
	}
	class := routes[0].Class
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.SetLogRoute(r.Context(), class)
		w.Header().Set("Cache-Control", api.CacheControlNoStore)
		handler, ok := handlers[r.Method]
		if !ok {
			w.Header().Set("Allow", allow)
			api.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		handler.ServeHTTP(w, r)
	})
}

func (s *Service) chain(route routeSpec) http.Handler {
	handler := s.run(route)
	session := auth.RequireSession(s.sessions)
	csrf := auth.RequireCSRF(s.origin)
	switch route.Limit {
	case saveLimit:
		return session(csrf(s.saveLimit(handler)))
	case writeLimit:
		return session(csrf(s.writeLimit(handler)))
	default:
		return session(s.readLimit(handler))
	}
}

func (s *Service) run(route routeSpec) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := auth.SessionFromContext(r.Context())
		if !ok {
			writeError(w, sessionRequired())
			return
		}
		if err := route.Run(s, w, r, session); err != nil {
			s.fail(w, r, route.Class, err)
		}
	})
}
