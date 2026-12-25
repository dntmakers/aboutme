package auth

import (
	"errors"
	"net/http"
	"time"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/config"
)

const (
	NativeAuthorizationPath = "/api/v1/auth/native/authorization"
	NativeTokenPath         = "/api/v1/auth/native/token"
	NativeRefreshPath       = "/api/v1/auth/native/refresh"
	NativeReauthPath        = "/api/v1/auth/native/reauth"

	NativeCallbackPath          = "/oauth/native/callback"
	AppleAppSiteAssociationPath = "/.well-known/apple-app-site-association"
	AndroidAssetLinksPath       = "/.well-known/assetlinks.json"
)

const (
	NativeClientID            = "vn.aboutme.app"
	nativeDevelopmentRedirect = "vn.aboutme.app.dev:/oauth/native/callback"
)

const (
	nativePlatformIOS     = "ios"
	nativePlatformAndroid = "android"

	nativePurposeSignIn = "sign_in"
	nativePurposeReauth = "reauth"

	nativeSessionClient = "native"
)

const (
	nativeAccessLifetime   = 15 * time.Minute
	nativeSessionLimit     = 10
	nativeCodeRetention    = 24 * time.Hour
	nativeSessionPairLimit = 10000
	nativeLastSeenThrottle = time.Minute
	nativeCleanupBatch     = 200
	nativeMaxBodyBytes     = 4096
)

const (
	nativeAdmissionRequests = 120
	nativeRefreshRequests   = 10
	nativeRateWindow        = time.Minute
)

var (
	errNativeRequestInvalid = errors.New("auth: native request invalid")
	errNativePlatformOff    = errors.New("auth: native platform is off")
	errNativeCodeInvalid    = errors.New("auth: native code invalid")
	errNativeSessionEnded   = errors.New("auth: native session ended")
)

type nativeRateLimitedError struct{ retryAfterSeconds int }

func (e *nativeRateLimitedError) Error() string { return "auth: native refresh rate limited" }

type nativeApp struct {
	config    config.NativeAppConfig
	redirects []string
	refreshes *api.BoundedRateLimiter
}

func newNativeApp(cfg config.Config) *nativeApp {
	if !cfg.NativeApp.Enabled {
		return nil
	}
	redirects := []string{cfg.PublicOrigin + NativeCallbackPath}
	if cfg.NativeApp.DevelopmentRedirect {
		redirects = append(redirects, nativeDevelopmentRedirect)
	}
	return &nativeApp{
		config:    cfg.NativeApp,
		redirects: redirects,
		refreshes: api.NewBoundedRateLimiter(api.RateLimiterConfig{Requests: nativeRefreshRequests, Window: nativeRateWindow}),
	}
}

func (n *nativeApp) platformEnabled(platform string) bool {
	switch platform {
	case nativePlatformIOS:
		return n.config.IOSAppID != ""
	case nativePlatformAndroid:
		return len(n.config.AndroidCertSHA256) != 0
	default:
		return false
	}
}

func (s *Service) registerNativeRoutes(mux *http.ServeMux, startLimit api.Middleware) {
	admission := api.RateLimit(api.RateLimiterConfig{
		Requests:       nativeAdmissionRequests,
		Window:         nativeRateWindow,
		TrustedProxies: s.trustedProxies,
		Key:            api.IPKeyFunc,
		Logger:         s.logger,
	})
	open := func(handler http.HandlerFunc) http.HandlerFunc {
		return route(http.MethodPost, admission(requireNativeJSON(handler)).ServeHTTP)
	}
	decide := RequireSession(s.sessionMgr)(startLimit(RequireExactJSONCSRF(s.publicOrigin)(http.HandlerFunc(s.handleNativeDecision))))
	reauth := admission(RequireNativeSession(s.sessionMgr)(requireNativeJSON(http.HandlerFunc(s.handleNativeReauth))))

	mux.Handle(NativeAuthorizationPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			s.handleNativeAuthorization(w, r)
		case http.MethodPost:
			decide.ServeHTTP(w, r)
		default:
			w.Header().Set("Allow", "GET, POST")
			api.WriteError(w, http.StatusMethodNotAllowed, "method_not_allowed",
				"method not allowed on "+r.URL.Path+"; use GET or POST")
		}
	}))
	mux.Handle(NativeTokenPath, open(s.handleNativeToken))
	mux.Handle(NativeRefreshPath, open(s.handleNativeRefresh))
	mux.Handle(NativeReauthPath, route(http.MethodPost, reauth.ServeHTTP))

	mux.Handle(NativeCallbackPath, http.HandlerFunc(handleNativeCallback))
	if s.native.platformEnabled(nativePlatformIOS) {
		mux.Handle(AppleAppSiteAssociationPath, appleAssociationHandler(s.native.config.IOSAppID))
	}
	if s.native.platformEnabled(nativePlatformAndroid) {
		mux.Handle(AndroidAssetLinksPath, androidAssociationHandler(s.native.config.AndroidCertSHA256))
	}
}

func requireNativeJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !exactJSONContentTypeAllowed(r.Header) {
			rejectExactJSONMediaType(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}
