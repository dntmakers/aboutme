package sharedreviewapi

import (
	"net/http"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) blockWriter(w http.ResponseWriter, r *http.Request, session store.Session) error {
	ids, err := pathIDs(r, "id", "reviewId")
	if err != nil {
		return err
	}
	if err = requireNoBody(r); err != nil {
		return err
	}
	if err = s.reviews.Block(r.Context(), session.UserID, ids[0], ids[1]); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Service) listBlocks(w http.ResponseWriter, r *http.Request, session store.Session) error {
	if err := requireNoBody(r); err != nil {
		return err
	}
	blocks, err := s.reviews.ListBlocks(r.Context(), session.UserID)
	if err != nil {
		return err
	}
	api.WriteData(w, http.StatusOK, Map(blocks, BlockOf))
	return nil
}

func (s *Service) deleteBlock(w http.ResponseWriter, r *http.Request, session store.Session) error {
	id, err := pathID(r, "blockId")
	if err != nil {
		return err
	}
	if err = requireNoBody(r); err != nil {
		return err
	}
	if err = s.reviews.Unblock(r.Context(), session.UserID, id); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
