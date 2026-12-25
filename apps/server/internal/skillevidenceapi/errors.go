package skillevidenceapi

import (
	"errors"
	"net/http"

	"danny.vn/aboutme/apps/server/internal/api"
)

var errResumeNotFound = errors.New("skillevidenceapi: resume not found")

type clientError struct {
	status        int
	code, message string
}

func requestError() clientError {
	return clientError{http.StatusBadRequest, "request_invalid", "request is invalid"}
}

func sessionError() clientError {
	return clientError{http.StatusUnauthorized, "session_required", "a valid session is required"}
}

func internalError() clientError {
	return clientError{http.StatusInternalServerError, "internal_error", "an internal error occurred"}
}

func agentUnavailable() clientError {
	return clientError{http.StatusServiceUnavailable, "agent_access_unavailable", "agent access is unavailable"}
}

func mapError(err error) clientError {
	if errors.Is(err, errResumeNotFound) {
		return clientError{http.StatusNotFound, "resume_not_found", "resume not found"}
	}
	return internalError()
}

func writeError(w http.ResponseWriter, e clientError) {
	api.WriteError(w, e.status, e.code, e.message)
}
