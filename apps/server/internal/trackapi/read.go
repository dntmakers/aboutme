package trackapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/track"
)

type listData struct {
	Entries      []track.Entry `json:"entries"`
	NextCursor   *string       `json:"nextCursor"`
	Total        int64         `json:"total"`
	Technologies []string      `json:"technologies"`
}

func (s *Service) read(w http.ResponseWriter, r *http.Request) {
	item := r.PathValue("id") != ""
	if !bodiless(r) || item && (r.URL.RawQuery != "" || r.URL.ForceQuery) {
		writeError(w, requestError())
		return
	}
	sess, ok := auth.SessionFromContext(r.Context())
	if !ok {
		writeError(w, sessionError())
		return
	}
	if item {
		s.readOne(r.Context(), w, sess.UserID, r.PathValue("id"))
		return
	}
	filter, err := track.ParseFilter(r.URL.RawQuery)
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	s.list(r.Context(), w, sess.UserID, filter)
}

func bodiless(r *http.Request) bool {
	return r.ContentLength == 0 && len(r.TransferEncoding) == 0 && len(r.Header.Values("Authorization")) == 0
}

func (s *Service) list(ctx context.Context, w http.ResponseWriter, owner uuid.UUID, filter track.Filter) {
	var page track.Page
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, options, func(tx pgx.Tx) error {
		var listErr error
		page, listErr = s.tracks.ListTx(ctx, s.q.WithTx(tx), owner, filter)
		return listErr
	})
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	api.WriteData(w, http.StatusOK, listData{Entries: page.Entries, NextCursor: page.Next, Total: page.Total, Technologies: page.Technologies})
}

func (s *Service) readOne(ctx context.Context, w http.ResponseWriter, owner uuid.UUID, rawID string) {
	id, err := uuid.Parse(rawID)
	if err != nil {
		writeError(w, requestError())
		return
	}
	entry, err := s.tracks.GetTx(ctx, s.q, owner, id)
	if err != nil {
		writeError(w, mapError(err))
		return
	}
	w.Header().Set("ETag", revisionTag(entry.Revision))
	api.WriteData(w, http.StatusOK, entry)
}
