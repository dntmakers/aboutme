package sharedreviewapi

import (
	"net/http"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/api"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (s *Service) getTarget(w http.ResponseWriter, r *http.Request, session store.Session) error {
	slug, err := pathSlug(r)
	if err != nil {
		return err
	}
	if err = requireNoBody(r); err != nil {
		return err
	}
	stored, err := s.reviews.Target(r.Context(), session.UserID, slug)
	if err != nil {
		return err
	}
	target := targetJSON{}
	if stored != nil {
		written := WrittenOf(*stored)
		target.Review = &written
	}
	api.WriteData(w, http.StatusOK, target)
	return nil
}

func (s *Service) saveReview(w http.ResponseWriter, r *http.Request, session store.Session) error {
	slug, err := pathSlug(r)
	if err != nil {
		return err
	}
	match, err := parsePrecondition(r.Header, true)
	if err != nil {
		return err
	}
	draft, err := decodeSave(r)
	if err != nil {
		return err
	}
	if !match.given {
		return preconditionRequired()
	}
	written, err := s.reviews.Save(r.Context(), session.UserID, slug, draft, match.match)
	if err != nil {
		return err
	}
	api.WriteData(w, http.StatusOK, WrittenOf(written))
	return nil
}

type saveRequest struct {
	ReviewerName string               `json:"reviewerName"`
	Comments     []saveCommentRequest `json:"comments"`
}

type saveCommentRequest struct {
	ID     *string            `json:"id"`
	Anchor *saveAnchorRequest `json:"anchor"`
	Body   string             `json:"body"`
}

type saveAnchorRequest struct {
	SectionKey string  `json:"sectionKey"`
	EntryID    *string `json:"entryId"`
}

func saveShape() *api.JSONShape {
	text := &api.JSONShape{Kind: api.JSONString}
	anchor := &api.JSONShape{
		Fields:   map[string]*api.JSONShape{"sectionKey": text, "entryId": {Kind: api.JSONString, Nullable: true}},
		Required: []string{"sectionKey", "entryId"}, Nullable: true,
	}
	comment := &api.JSONShape{
		Fields:   map[string]*api.JSONShape{"id": text, "anchor": anchor, "body": text},
		Required: []string{"anchor", "body"},
	}
	return &api.JSONShape{
		Fields:   map[string]*api.JSONShape{"reviewerName": text, "comments": {Items: comment}},
		Required: []string{"reviewerName", "comments"},
	}
}

func decodeSave(r *http.Request) (sharedreview.Draft, error) {
	var request saveRequest
	if err := decodeBody(r, maxSaveBytes, saveShape(), &request); err != nil {
		return sharedreview.Draft{}, err
	}
	draft := sharedreview.Draft{ReviewerName: request.ReviewerName, Comments: make([]sharedreview.DraftComment, len(request.Comments))}
	for i, comment := range request.Comments {
		id, err := optionalID(comment.ID)
		if err != nil {
			return sharedreview.Draft{}, err
		}
		draft.Comments[i] = sharedreview.DraftComment{ID: id, Body: comment.Body}
		if comment.Anchor == nil {
			continue
		}
		entryID, err := optionalID(comment.Anchor.EntryID)
		if err != nil {
			return sharedreview.Draft{}, err
		}
		draft.Comments[i].Anchor = &sharedreview.AnchorRef{SectionKey: comment.Anchor.SectionKey, EntryID: entryID}
	}
	return draft, nil
}

func optionalID(raw *string) (*uuid.UUID, error) {
	if raw == nil {
		return nil, nil
	}
	id, ok := parseID(*raw)
	if !ok {
		return nil, requestInvalid()
	}
	return &id, nil
}
