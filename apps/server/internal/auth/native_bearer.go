package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/store"
)

type nativeAccessKey struct{}

func NativeAccessExpiry(ctx context.Context) (time.Time, bool) {
	expiresAt, ok := ctx.Value(nativeAccessKey{}).(time.Time)
	return expiresAt, ok
}

func (m *SessionManager) SetNativeAccess(enabled bool) {
	m.nativeAccess = enabled
}

func RequireNativeSession(m *SessionManager) api.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w = &nativeResponse{ResponseWriter: w}
			sess, accessExpiresAt, err := m.authenticateNativeRequest(r)
			if err != nil {
				if errors.Is(err, ErrSessionInvalid) {
					api.WriteError(w, http.StatusUnauthorized, sessionRequiredCode, "a valid session is required")
					return
				}
				if errors.Is(err, context.Canceled) && errors.Is(r.Context().Err(), context.Canceled) {
					w.WriteHeader(statusClientClosedRequest)
					return
				}
				api.WriteError(w, http.StatusInternalServerError, "internal_error", "an internal error occurred")
				return
			}
			ctx := ContextWithSession(r.Context(), sess)
			ctx = api.WithAccountID(ctx, sess.UserID.String())
			ctx = context.WithValue(ctx, nativeAccessKey{}, accessExpiresAt)
			authenticated := r.WithContext(ctx)
			authenticated.Header = r.Header.Clone()
			authenticated.Header.Del("Authorization")
			next.ServeHTTP(w, authenticated)
		})
	}
}

func (m *SessionManager) authenticateNativeRequest(r *http.Request) (sess store.Session, accessExpiresAt time.Time, err error) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return store.Session{}, time.Time{}, ErrSessionInvalid
	}
	if len(r.CookiesNamed(sessionCookieName)) != 0 {
		return store.Session{}, time.Time{}, ErrSessionInvalid
	}
	raw, found := strings.CutPrefix(values[0], "Bearer ")
	if !found {
		return store.Session{}, time.Time{}, ErrSessionInvalid
	}
	return m.AuthenticateNative(r.Context(), raw)
}

func (m *SessionManager) AuthenticateNative(ctx context.Context, rawToken string) (sess store.Session, accessExpiresAt time.Time, err error) {
	digest, ok := parseNativeSecret(nativeAccessPrefix, rawToken)
	if !ok || !m.nativeAccess {
		return store.Session{}, time.Time{}, ErrSessionInvalid
	}
	row, err := m.q.GetNativeSessionByAccessDigest(ctx, digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Session{}, time.Time{}, ErrSessionInvalid
	}
	if err != nil {
		return store.Session{}, time.Time{}, fmt.Errorf("auth: authenticate native: %w", err)
	}
	sess = row.Session
	tokens := row.NativeSessionToken
	now := m.now()
	if subtle.ConstantTimeCompare(tokens.AccessDigest, digest) != 1 || !now.Before(tokens.AccessExpiresAt) || sessionDead(sess, now) {
		return store.Session{}, time.Time{}, ErrSessionInvalid
	}
	if tokens.UsedAt == nil {
		_, err = m.q.MarkNativeSessionTokensUsed(ctx, store.MarkNativeSessionTokensUsedParams{ID: tokens.ID, UsedAt: now})
		if errors.Is(err, pgx.ErrNoRows) {
			return store.Session{}, time.Time{}, ErrSessionInvalid
		}
		if err != nil {
			return store.Session{}, time.Time{}, fmt.Errorf("auth: mark native tokens used: %w", err)
		}
	}
	if err = m.touchLastSeenAt(ctx, &sess, now); err != nil {
		return store.Session{}, time.Time{}, err
	}
	return sess, tokens.AccessExpiresAt, nil
}

type nativeResponse struct {
	http.ResponseWriter
	started bool
}

func (w *nativeResponse) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *nativeResponse) WriteHeader(status int) {
	if !w.started {
		w.started = true
		w.Header().Del("Set-Cookie")
		w.Header().Del("Clear-Site-Data")
		if status == http.StatusUnauthorized {
			w.Header().Set("WWW-Authenticate", "Bearer")
		}
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *nativeResponse) Write(body []byte) (int, error) {
	if !w.started {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(body)
}
