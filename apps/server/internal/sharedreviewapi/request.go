package sharedreviewapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/publicroots"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
)

const (
	maxSaveBytes  = 32 * 1024
	maxOtherBytes = 8 * 1024
)

func pathSlug(r *http.Request) (string, error) {
	slug := r.PathValue("slug")
	if !publicroots.ValidSlug(slug) && !publicroots.Reserved(slug) {
		return "", requestInvalid()
	}
	return slug, nil
}

func pathID(r *http.Request, name string) (uuid.UUID, error) {
	id, ok := parseID(r.PathValue(name))
	if !ok {
		return uuid.Nil, requestInvalid()
	}
	return id, nil
}

func pathIDs(r *http.Request, names ...string) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, len(names))
	for i, name := range names {
		id, err := pathID(r, name)
		if err != nil {
			return nil, err
		}
		ids[i] = id
	}
	return ids, nil
}

func parseID(raw string) (uuid.UUID, bool) {
	id, err := uuid.Parse(raw)
	return id, err == nil && strings.EqualFold(id.String(), raw)
}

func requireNoBody(r *http.Request) error {
	if r.ContentLength > 0 {
		return requestInvalid()
	}
	if r.Body == nil {
		return nil
	}
	var probe [1]byte
	if n, err := r.Body.Read(probe[:]); n != 0 || !errors.Is(err, io.EOF) {
		return requestInvalid()
	}
	return nil
}

func decodeBody(r *http.Request, limit int64, shape *api.JSONShape, target any) error {
	if !jsonContentType(r.Header.Values("Content-Type")) {
		return requestInvalid()
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil {
		return requestInvalid()
	}
	if int64(len(raw)) > limit {
		return failure(http.StatusRequestEntityTooLarge, "body_too_large", fmt.Sprintf("request body exceeds the %d byte limit", limit))
	}
	if shapeErr := api.CheckJSONShape(raw, shape); shapeErr != nil {
		return requestInvalid()
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return requestInvalid()
	}
	return nil
}

func jsonContentType(values []string) bool {
	if len(values) != 1 {
		return false
	}
	mediaType, params, err := mime.ParseMediaType(values[0])
	if err != nil || mediaType != "application/json" {
		return false
	}
	delete(params, "charset")
	return len(params) == 0
}

type precondition struct {
	given bool
	match sharedreview.Precondition
}

func parsePrecondition(header http.Header, allowCreate bool) (precondition, error) {
	match, none := header.Values("If-Match"), header.Values("If-None-Match")
	if len(match) != 0 && len(none) != 0 {
		return precondition{}, requestInvalid()
	}
	if len(match) != 0 {
		revision, ok := parseRevisionTag(match)
		if !ok {
			return precondition{}, preconditionMalformed()
		}
		return precondition{given: true, match: sharedreview.Precondition{Revision: revision}}, nil
	}
	if len(none) == 0 || !allowCreate {
		return precondition{}, nil
	}
	if len(none) != 1 || none[0] != "*" {
		return precondition{}, preconditionMalformed()
	}
	return precondition{given: true, match: sharedreview.Precondition{Create: true}}, nil
}

func parseRevisionTag(values []string) (int64, bool) {
	if len(values) != 1 {
		return 0, false
	}
	digits, prefixed := strings.CutPrefix(values[0], `"r`)
	digits, suffixed := strings.CutSuffix(digits, `"`)
	if !prefixed || !suffixed {
		return 0, false
	}
	return parseRevision(digits)
}

func parseRevision(digits string) (int64, bool) {
	revision, err := strconv.ParseInt(digits, 10, 64)
	return revision, err == nil && revision >= 1 && strconv.FormatInt(revision, 10) == digits
}
