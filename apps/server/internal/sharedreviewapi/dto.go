package sharedreviewapi

import (
	"strconv"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/sharedreview"
)

type AnchorJSON struct {
	SectionKey  string     `json:"sectionKey"`
	SectionType string     `json:"sectionType"`
	EntryID     *uuid.UUID `json:"entryId"`
}

type CommentJSON struct {
	ID       uuid.UUID   `json:"id"`
	Anchor   *AnchorJSON `json:"anchor"`
	Body     string      `json:"body"`
	Resolved bool        `json:"resolved"`
}

type WrittenSummaryJSON struct {
	ID            uuid.UUID `json:"id"`
	Slug          string    `json:"slug"`
	Open          bool      `json:"open"`
	Revision      string    `json:"revision"`
	CommentCount  int       `json:"commentCount"`
	ResolvedCount int       `json:"resolvedCount"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
	ExpiresAt     time.Time `json:"expiresAt"`
}

type WrittenJSON struct {
	WrittenSummaryJSON
	ReviewerName string        `json:"reviewerName"`
	Comments     []CommentJSON `json:"comments"`
}

type ReceivedJSON struct {
	ID           uuid.UUID          `json:"id"`
	ReviewerName string             `json:"reviewerName"`
	State        sharedreview.State `json:"state"`
	Revision     string             `json:"revision"`
	CreatedAt    time.Time          `json:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt"`
	ExpiresAt    time.Time          `json:"expiresAt"`
	Comments     []CommentJSON      `json:"comments"`
}

type RemovedJSON struct {
	ID           uuid.UUID              `json:"id"`
	ReviewerName string                 `json:"reviewerName"`
	RemovedBy    sharedreview.RemovedBy `json:"removedBy"`
	CreatedAt    time.Time              `json:"createdAt"`
	RemovedAt    time.Time              `json:"removedAt"`
	ExpiresAt    time.Time              `json:"expiresAt"`
}

type receivedListJSON struct {
	Reviews []ReceivedJSON `json:"reviews"`
	Removed []RemovedJSON  `json:"removed"`
}

type BlockJSON struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

type countJSON struct {
	ResumeID uuid.UUID `json:"resumeId"`
	Total    int64     `json:"total"`
	Unseen   int64     `json:"unseen"`
}

type targetJSON struct {
	Review *WrittenJSON `json:"review"`
}

func commentsOf(comments []sharedreview.Comment) []CommentJSON {
	out := make([]CommentJSON, len(comments))
	for i, comment := range comments {
		out[i] = CommentJSON{ID: comment.ID, Body: comment.Body, Resolved: comment.Resolved}
		if anchor := comment.Anchor; anchor != nil {
			out[i].Anchor = &AnchorJSON{SectionKey: anchor.SectionKey, SectionType: anchor.SectionType, EntryID: anchor.EntryID}
		}
	}
	return out
}

func writtenSummaryOf(written sharedreview.Written) WrittenSummaryJSON {
	resolved := 0
	for _, comment := range written.Comments {
		if comment.Resolved {
			resolved++
		}
	}
	return WrittenSummaryJSON{
		ID: written.ID, Slug: written.Slug, Open: written.Open, Revision: strconv.FormatInt(written.Revision, 10),
		CommentCount: len(written.Comments), ResolvedCount: resolved,
		CreatedAt: written.CreatedAt, UpdatedAt: written.UpdatedAt, ExpiresAt: written.ExpiresAt(),
	}
}

func WrittenOf(written sharedreview.Written) WrittenJSON {
	return WrittenJSON{
		WrittenSummaryJSON: writtenSummaryOf(written), ReviewerName: written.ReviewerName, Comments: commentsOf(written.Comments),
	}
}

func ReceivedOf(review sharedreview.Review) ReceivedJSON {
	return ReceivedJSON{
		ID: review.ID, ReviewerName: review.ReviewerName, State: review.State, Revision: strconv.FormatInt(review.Revision, 10),
		CreatedAt: review.CreatedAt, UpdatedAt: review.UpdatedAt, ExpiresAt: review.ExpiresAt(), Comments: commentsOf(review.Comments),
	}
}

func RemovedOf(removal sharedreview.Removal) RemovedJSON {
	return RemovedJSON{
		ID: removal.ID, ReviewerName: removal.ReviewerName, RemovedBy: removal.By,
		CreatedAt: removal.CreatedAt, RemovedAt: removal.RemovedAt, ExpiresAt: removal.ExpiresAt(),
	}
}

func BlockOf(block sharedreview.Block) BlockJSON {
	return BlockJSON{ID: block.ID, Name: block.Name, CreatedAt: block.CreatedAt}
}

func Map[In, Out any](items []In, convert func(In) Out) []Out {
	out := make([]Out, len(items))
	for i, item := range items {
		out[i] = convert(item)
	}
	return out
}
