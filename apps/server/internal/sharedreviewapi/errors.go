package sharedreviewapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
)

type clientError struct {
	status  int
	code    string
	message string
	details any
}

func (e *clientError) Error() string { return e.code }

func failure(status int, code, message string) *clientError {
	return &clientError{status: status, code: code, message: message}
}

func sessionRequired() *clientError {
	return failure(http.StatusUnauthorized, "session_required", "a valid session is required")
}

func requestInvalid() *clientError {
	return failure(http.StatusBadRequest, "request_invalid", "invalid review request")
}

func preconditionMalformed() *clientError {
	return failure(http.StatusBadRequest, "precondition_malformed", "the review precondition is malformed")
}

func preconditionRequired() *clientError {
	return failure(http.StatusPreconditionRequired, "precondition_required", "this mutation requires a review precondition")
}

type invalidDetails struct {
	Issues []issueJSON `json:"issues"`
}

type issueJSON struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func issueMessage(code string) string {
	switch code {
	case sharedreview.CodeRequired:
		return "a value is required"
	case sharedreview.CodeTooLong:
		return "the text is too long"
	case sharedreview.CodeTooMany:
		return "there are too many comments"
	case sharedreview.CodeTooLarge:
		return "the comments are too large together"
	case sharedreview.CodeDuplicate:
		return "this is given twice"
	case sharedreview.CodeInvalidCharacters:
		return "some characters are not allowed"
	case sharedreview.CodeLinkNotAllowed:
		return "links are not allowed"
	case sharedreview.CodeAnchorUnknown:
		return "this part is not on the resume"
	case sharedreview.CodeCommentUnknown:
		return "this comment is not in the review"
	default:
		return "the value is not valid"
	}
}

func reviewInvalid(invalid *sharedreview.InvalidError) *clientError {
	issues := make([]issueJSON, len(invalid.Issues))
	for i, issue := range invalid.Issues {
		issues[i] = issueJSON{Path: issue.Path, Code: issue.Code, Message: issueMessage(issue.Code)}
	}
	e := failure(http.StatusUnprocessableEntity, "review_invalid", "review is not valid")
	e.details = invalidDetails{Issues: issues}
	return e
}

func mapError(err error) *clientError {
	var client *clientError
	if errors.As(err, &client) {
		return client
	}
	var invalid *sharedreview.InvalidError
	if errors.As(err, &invalid) {
		return reviewInvalid(invalid)
	}
	switch {
	case errors.Is(err, sharedreview.ErrAccountGone):
		return sessionRequired()
	case errors.Is(err, sharedreview.ErrOwnResume):
		return failure(http.StatusForbidden, "review_own_resume", "this resume belongs to the caller")
	case errors.Is(err, sharedreview.ErrUnavailable):
		return failure(http.StatusNotFound, "review_unavailable", "this resume is not taking reviews")
	case errors.Is(err, sharedreview.ErrNotFound):
		return failure(http.StatusNotFound, "review_not_found", "review not found")
	case errors.Is(err, sharedreview.ErrResumeNotFound):
		return failure(http.StatusNotFound, "resume_not_found", "resume not found")
	case errors.Is(err, sharedreview.ErrChanged):
		return failure(http.StatusPreconditionFailed, "review_changed", "the review was saved since it was read")
	case errors.Is(err, sharedreview.ErrAccountFull):
		return failure(http.StatusConflict, "review_account_full", "too many reviews written")
	case errors.Is(err, sharedreview.ErrDailyLimit):
		return failure(http.StatusConflict, "review_daily_limit", "too many new reviews today")
	case errors.Is(err, sharedreview.ErrBlockLimit):
		return failure(http.StatusConflict, "review_block_limit", "too many blocks")
	default:
		return nil
	}
}

func (s *Service) fail(w http.ResponseWriter, r *http.Request, class string, err error) {
	client := mapError(err)
	if client == nil {
		attrs := []any{"route", class, "request_id", api.RequestIDFromContext(r.Context())}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			attrs = append(attrs, "sqlstate", pgErr.Code)
		}
		s.logger.ErrorContext(r.Context(), "review request failed", attrs...)
		client = failure(http.StatusInternalServerError, "internal_error", "an internal error occurred")
	}
	writeError(w, client)
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func writeError(w http.ResponseWriter, e *clientError) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(e.status)
	if err := json.NewEncoder(w).Encode(struct {
		Error errorBody `json:"error"`
	}{errorBody{Code: e.code, Message: e.message, Details: e.details}}); err != nil {
		return
	}
}
