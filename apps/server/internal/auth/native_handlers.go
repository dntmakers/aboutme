package auth

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5/pgconn"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/store"
)

type nativeAuthorizationState struct {
	Platform       string `json:"platform"`
	Purpose        string `json:"purpose"`
	ReauthRequired bool   `json:"reauthRequired"`
}

type nativeDecisionResult struct {
	RedirectTo string `json:"redirectTo"`
}

func (s *Service) handleNativeAuthorization(w http.ResponseWriter, r *http.Request) {
	authorization, err := s.native.parseAuthorizationQuery(r.URL.RawQuery)
	if err != nil {
		s.writeNativeError(w, r, "read_native_authorization", err)
		return
	}
	RequireSession(s.sessionMgr)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := SessionFromContext(r.Context())
		if !ok {
			rejectSession(w)
			return
		}
		gateErr := s.recheckSensitiveSession(r.Context(), sess)
		if gateErr != nil && !errors.Is(gateErr, ErrReauthRequired) {
			s.writeNativeError(w, r, "read_native_authorization", gateErr)
			return
		}
		api.WriteData(w, http.StatusOK, nativeAuthorizationState{
			Platform: authorization.Platform, Purpose: authorization.Purpose, ReauthRequired: gateErr != nil,
		})
	})).ServeHTTP(w, r)
}

func (s *Service) handleNativeDecision(w http.ResponseWriter, r *http.Request) {
	sess, ok := SessionFromContext(r.Context())
	if !ok {
		rejectSession(w)
		return
	}
	authorization, approved, err := s.native.readDecision(w, r)
	if err != nil {
		s.writeNativeError(w, r, "decide_native_authorization", err)
		return
	}
	result := url.Values{"state": {authorization.State}, "iss": {s.publicOrigin}}
	if approved {
		s.reapExpiredNativeCodes(r)
		code, approveErr := s.approveNative(r.Context(), sess, authorization)
		if approveErr != nil {
			s.writeNativeError(w, r, "decide_native_authorization", approveErr)
			return
		}
		result.Set("code", code)
	} else {
		result.Set("error", "access_denied")
	}
	api.WriteData(w, http.StatusOK, nativeDecisionResult{RedirectTo: authorization.RedirectURI + "?" + result.Encode()})
}

func (s *Service) reapExpiredNativeCodes(r *http.Request) {
	if _, err := s.q.DeleteExpiredNativeAuthorizationCodes(r.Context(), store.DeleteExpiredNativeAuthorizationCodesParams{
		Cutoff: s.sessionMgr.now().Add(-NativeCodeRetention), MaxRows: nativeCleanupBatch,
	}); err != nil {
		s.logNativeFailure(r, "reap_native_codes", err)
	}
}

func readNativeCodeAttempt(w http.ResponseWriter, r *http.Request) (nativeCodeAttempt, error) {
	var attempt nativeCodeAttempt
	err := readNativeFields(w, r, map[string]*string{
		"clientId":     &attempt.ClientID,
		"code":         &attempt.Code,
		"codeVerifier": &attempt.CodeVerifier,
		"redirectUri":  &attempt.RedirectURI,
	})
	return attempt, err
}

func (s *Service) handleNativeToken(w http.ResponseWriter, r *http.Request) {
	attempt, err := readNativeCodeAttempt(w, r)
	if err != nil {
		s.writeNativeError(w, r, "exchange_native_code", err)
		return
	}
	clientIP, _ := api.ClientIP(r, s.trustedProxies)
	tokens, err := s.exchangeNative(r.Context(), attempt, r.UserAgent(), clientIP)
	if err != nil {
		s.writeNativeError(w, r, "exchange_native_code", err)
		return
	}
	api.WriteData(w, http.StatusOK, tokens)
}

func (s *Service) handleNativeRefresh(w http.ResponseWriter, r *http.Request) {
	var clientID, refreshToken string
	err := readNativeFields(w, r, map[string]*string{"clientId": &clientID, "refreshToken": &refreshToken})
	if err == nil && clientID != NativeClientID {
		err = errNativeRequestInvalid
	}
	if err != nil {
		s.writeNativeError(w, r, "refresh_native_session", err)
		return
	}
	tokens, err := s.refreshNative(r.Context(), refreshToken)
	if err != nil {
		s.writeNativeError(w, r, "refresh_native_session", err)
		return
	}
	api.WriteData(w, http.StatusOK, tokens)
}

func (s *Service) handleNativeReauth(w http.ResponseWriter, r *http.Request) {
	sess, ok := SessionFromContext(r.Context())
	if !ok {
		rejectSession(w)
		return
	}
	attempt, err := readNativeCodeAttempt(w, r)
	if err == nil {
		err = s.reauthNative(r.Context(), sess, attempt)
	}
	if err != nil {
		s.writeNativeError(w, r, "reauth_native_session", err)
		return
	}
	writeNoContent(w)
}

func (s *Service) writeNativeError(w http.ResponseWriter, r *http.Request, op string, err error) {
	var limited *nativeRateLimitedError
	switch {
	case writeSensitiveGateError(w, err):
	case errors.Is(err, errNativeRequestInvalid):
		api.WriteError(w, http.StatusBadRequest, "native_request_invalid", "the app request is invalid")
	case errors.Is(err, errNativeCodeInvalid):
		api.WriteError(w, http.StatusBadRequest, "native_code_invalid", "the sign-in code is invalid or expired")
	case errors.Is(err, errNativeSessionEnded):
		api.WriteError(w, http.StatusUnauthorized, "native_session_ended", "this session has ended; sign in again")
	case errors.Is(err, errNativePlatformOff):
		api.WriteError(w, http.StatusNotFound, notFoundCode, "resource not found")
	case errors.Is(err, errPasswordBodyTooLarge):
		writePasswordBodyTooLarge(w)
	case errors.As(err, &limited):
		writePasswordRateLimited(w, limited.retryAfterSeconds)
	case errors.Is(err, context.Canceled) && errors.Is(r.Context().Err(), context.Canceled):
		w.WriteHeader(statusClientClosedRequest)
	default:
		s.logNativeFailure(r, op, err)
		writePasswordUnavailable(w)
	}
}

func (s *Service) logNativeFailure(r *http.Request, op string, err error) {
	if s.logger == nil {
		return
	}
	attrs := []any{"request_id", api.RequestIDFromContext(r.Context()), "op", op}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		attrs = append(attrs, "sqlstate", pgErr.Code)
	}
	s.logger.ErrorContext(r.Context(), "auth: native app request failed", attrs...)
}
