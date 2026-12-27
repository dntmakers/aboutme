package sharedreviewapi

import (
	"net/http"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) listCounts(w http.ResponseWriter, r *http.Request, session store.Session) error {
	if err := requireNoBody(r); err != nil {
		return err
	}
	counts, err := s.reviews.Counts(r.Context(), session.UserID)
	if err != nil {
		return err
	}
	api.WriteData(w, http.StatusOK, Map(counts, func(count sharedreview.Count) countJSON {
		return countJSON{ResumeID: count.ResumeID, Total: count.Total, Unseen: count.Unseen}
	}))
	return nil
}

func (s *Service) listReceived(w http.ResponseWriter, r *http.Request, session store.Session) error {
	resumeID, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err = requireNoBody(r); err != nil {
		return err
	}
	received, err := s.reviews.ListReceived(r.Context(), session.UserID, resumeID)
	if err != nil {
		return err
	}
	api.WriteData(w, http.StatusOK, receivedListJSON{Reviews: Map(received.Reviews, ReceivedOf), Removed: Map(received.Removed, RemovedOf)})
	return nil
}

type seenRequest struct {
	Reviews []struct {
		ID       string `json:"id"`
		Revision string `json:"revision"`
	} `json:"reviews"`
}

func seenShape() *api.JSONShape {
	text := &api.JSONShape{Kind: api.JSONString}
	item := &api.JSONShape{Fields: map[string]*api.JSONShape{"id": text, "revision": text}, Required: []string{"id", "revision"}}
	return &api.JSONShape{Fields: map[string]*api.JSONShape{"reviews": {Items: item}}, Required: []string{"reviews"}}
}

func (s *Service) markSeen(w http.ResponseWriter, r *http.Request, session store.Session) error {
	resumeID, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var request seenRequest
	if err = decodeBody(r, maxOtherBytes, seenShape(), &request); err != nil {
		return err
	}
	if len(request.Reviews) == 0 || len(request.Reviews) > sharedreview.MaxSeenPerRequest {
		return requestInvalid()
	}
	shown := make([]sharedreview.Seen, len(request.Reviews))
	for i, item := range request.Reviews {
		id, idOK := parseID(item.ID)
		revision, revisionOK := parseRevision(item.Revision)
		if !idOK || !revisionOK {
			return requestInvalid()
		}
		shown[i] = sharedreview.Seen{ID: id, Revision: revision}
	}
	if err = s.reviews.MarkSeen(r.Context(), session.UserID, resumeID, shown); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Service) deleteReceived(w http.ResponseWriter, r *http.Request, session store.Session) error {
	ids, err := pathIDs(r, "id", "reviewId")
	if err != nil {
		return err
	}
	if err = requireNoBody(r); err != nil {
		return err
	}
	if err = s.reviews.DeleteReceived(r.Context(), session.UserID, ids[0], ids[1]); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func resolvedShape() *api.JSONShape {
	return &api.JSONShape{Fields: map[string]*api.JSONShape{"resolved": {Kind: api.JSONBoolean}}, Required: []string{"resolved"}}
}

func (s *Service) setResolved(w http.ResponseWriter, r *http.Request, session store.Session) error {
	ids, err := pathIDs(r, "id", "reviewId", "commentId")
	if err != nil {
		return err
	}
	match, err := parsePrecondition(r.Header, false)
	if err != nil {
		return err
	}
	var request struct {
		Resolved bool `json:"resolved"`
	}
	if err = decodeBody(r, maxOtherBytes, resolvedShape(), &request); err != nil {
		return err
	}
	if !match.given {
		return preconditionRequired()
	}
	review, err := s.reviews.SetResolved(r.Context(), session.UserID, ids[0], ids[1], ids[2], request.Resolved, match.match.Revision)
	if err != nil {
		return err
	}
	api.WriteData(w, http.StatusOK, ReceivedOf(review))
	return nil
}
