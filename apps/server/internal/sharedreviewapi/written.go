package sharedreviewapi

import (
	"net/http"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) listWritten(w http.ResponseWriter, r *http.Request, session store.Session) error {
	if err := requireNoBody(r); err != nil {
		return err
	}
	written, err := s.reviews.ListWritten(r.Context(), session.UserID)
	if err != nil {
		return err
	}
	api.WriteData(w, http.StatusOK, Map(written, writtenSummaryOf))
	return nil
}

func (s *Service) getWritten(w http.ResponseWriter, r *http.Request, session store.Session) error {
	id, err := pathID(r, "reviewId")
	if err != nil {
		return err
	}
	if err = requireNoBody(r); err != nil {
		return err
	}
	written, err := s.reviews.GetWritten(r.Context(), session.UserID, id)
	if err != nil {
		return err
	}
	api.WriteData(w, http.StatusOK, WrittenOf(written))
	return nil
}

func (s *Service) deleteWritten(w http.ResponseWriter, r *http.Request, session store.Session) error {
	id, err := pathID(r, "reviewId")
	if err != nil {
		return err
	}
	if err = requireNoBody(r); err != nil {
		return err
	}
	if err = s.reviews.DeleteWritten(r.Context(), session.UserID, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
