package trackapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume"
	"danny.vn/aboutme/apps/server/internal/resumeapi"
	"danny.vn/aboutme/apps/server/internal/track"
)

type clientError struct {
	status        int
	code, message string
	details       any
	retryAfter    int64
}

func (e *clientError) Error() string { return e.code }

func failure(status int, code, message string) *clientError {
	return &clientError{status: status, code: code, message: message}
}

func requestError() *clientError {
	return failure(http.StatusBadRequest, "request_invalid", "request does not match the operation")
}

func decodeError(err error) *clientError {
	var pathErr *api.JSONPathError
	if errors.As(err, &pathErr) {
		return failure(http.StatusBadRequest, "request_invalid", pathErr.Error())
	}
	return requestError()
}

func internalError() *clientError {
	return failure(http.StatusInternalServerError, "internal_error", "an internal error occurred")
}

func sessionError() *clientError {
	return failure(http.StatusUnauthorized, "session_required", "a valid session is required")
}

func agentUnavailable() *clientError {
	return failure(http.StatusServiceUnavailable, "agent_access_unavailable", "agent access is unavailable")
}

func mapError(err error) *clientError {
	var client *clientError
	if errors.As(err, &client) {
		return client
	}
	var mismatch *track.RevisionMismatch
	if errors.As(err, &mismatch) {
		e := failure(http.StatusPreconditionFailed, "revision_mismatch", "track entry revision has changed")
		e.details = struct {
			Revision string      `json:"revision"`
			Entry    track.Entry `json:"entry"`
		}{Revision: strconv.FormatInt(mismatch.Current.Revision, 10), Entry: mismatch.Current}
		return e
	}
	var capacity *resume.IdempotencyCapacityError
	if errors.As(err, &capacity) {
		return &clientError{status: http.StatusTooManyRequests, code: "rate_limited", message: "idempotency capacity exceeded", retryAfter: capacity.RetryAfterSeconds}
	}
	switch {
	case errors.Is(err, track.ErrNotFound):
		return failure(http.StatusNotFound, "track_entry_not_found", "track entry not found")
	case errors.Is(err, track.ErrProjectNotFound):
		return failure(http.StatusNotFound, "project_not_found", "project not found")
	case errors.Is(err, track.ErrLimit):
		return failure(http.StatusConflict, "track_limit", "account track limit reached")
	case errors.Is(err, track.ErrInvalid):
		return failure(http.StatusUnprocessableEntity, "document_invalid", "track entry is invalid")
	case errors.Is(err, track.ErrFilter):
		return requestError()
	case errors.Is(err, resume.ErrIdempotencyKeyReuse):
		return failure(http.StatusConflict, "idempotency_key_reuse", "Idempotency-Key was already used with a different request")
	case errors.Is(err, auth.ErrSessionInvalid):
		return sessionError()
	case errors.Is(err, resumeapi.ErrAgentScopeDenied):
		return failure(http.StatusForbidden, "scope_denied", "the grant does not allow this change")
	case errors.Is(err, resumeapi.ErrAgentAccessUnavailable):
		return agentUnavailable()
	default:
		return internalError()
	}
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

func writeError(w http.ResponseWriter, e *clientError) {
	if e.retryAfter > 0 {
		w.Header().Set("Retry-After", strconv.FormatInt(e.retryAfter, 10))
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(e.status)
	if err := json.NewEncoder(w).Encode(errorEnvelope{Error: errorBody{Code: e.code, Message: e.message, Details: e.details}}); err != nil {
		return
	}
}
