package sharedreview

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

var (
	ErrOwnResume      = errors.New("sharedreview: the caller owns the resume")
	ErrUnavailable    = errors.New("sharedreview: the resume takes no review from the caller")
	ErrNotFound       = errors.New("sharedreview: review not found")
	ErrResumeNotFound = errors.New("sharedreview: resume not found")
	ErrChanged        = errors.New("sharedreview: the stored review differs")
	ErrAccountFull    = errors.New("sharedreview: the writer has too many reviews")
	ErrDailyLimit     = errors.New("sharedreview: the writer created too many reviews today")
	ErrBlockLimit     = errors.New("sharedreview: the owner has too many blocks")
	ErrAccountGone    = errors.New("sharedreview: the account no longer exists")
)

type State string

const (
	StateNew    State = "new"
	StateEdited State = "edited"
	StateSeen   State = "seen"
)

type Anchor struct {
	SectionKey  string
	SectionType string
	EntryID     *uuid.UUID
}

type Comment struct {
	ID       uuid.UUID
	Anchor   *Anchor
	Body     string
	Resolved bool
}

type Review struct {
	ID           uuid.UUID
	ReviewerName string
	Revision     int64
	State        State
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Comments     []Comment
}

func (r Review) ExpiresAt() time.Time { return r.UpdatedAt.Add(SweepAge) }

type Written struct {
	Review
	Slug string
	Open bool
}

type RemovedBy string

const (
	RemovedByWriter RemovedBy = "writer"
	RemovedByOwner  RemovedBy = "owner"
)

type Removal struct {
	ID           uuid.UUID
	ReviewerName string
	By           RemovedBy
	CreatedAt    time.Time
	RemovedAt    time.Time
}

func (r Removal) ExpiresAt() time.Time { return r.RemovedAt.Add(RemovalAge) }

type Received struct {
	Reviews []Review
	Removed []Removal
}

type Count struct {
	ResumeID uuid.UUID
	Total    int64
	Unseen   int64
}

type Block struct {
	ID        uuid.UUID
	Name      string
	CreatedAt time.Time
}

type Draft struct {
	ReviewerName string
	Comments     []DraftComment
}

type DraftComment struct {
	ID     *uuid.UUID
	Anchor *AnchorRef
	Body   string
}

type AnchorRef struct {
	SectionKey string
	EntryID    *uuid.UUID
}

type Precondition struct {
	Create   bool
	Revision int64
}

type Seen struct {
	ID       uuid.UUID
	Revision int64
}

type Service struct {
	pool        *store.Pool
	q           *store.Queries
	projector   *docmigrate.Projector
	now         func() time.Time
	beforeLocks func()
}

func New(pool *store.Pool, projector *docmigrate.Projector, now func() time.Time) (*Service, error) {
	if pool == nil || projector == nil {
		return nil, errors.New("sharedreview: missing dependency")
	}
	if now == nil {
		now = time.Now
	}
	return &Service{pool: pool, q: store.New(pool), projector: projector, now: now}, nil
}

func snapshot() pgx.TxOptions {
	return pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
}

func (s *Service) instant() time.Time { return s.now().UTC().Truncate(time.Microsecond) }

func (s *Service) reachLocks() {
	if s.beforeLocks != nil {
		s.beforeLocks()
	}
}

func reviewOf(row store.ResumeReview, comments []Comment) Review {
	state := StateSeen
	switch {
	case row.SeenRevision == 0:
		state = StateNew
	case row.Revision > row.SeenRevision:
		state = StateEdited
	}
	return Review{
		ID: row.ID, ReviewerName: row.ReviewerName, Revision: row.Revision, State: state,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(), Comments: comments,
	}
}

func commentOf(row store.ResumeReviewComment) Comment {
	comment := Comment{ID: row.ID, Body: row.Body, Resolved: row.Resolved}
	if row.SectionKey != nil && row.SectionType != nil {
		comment.Anchor = &Anchor{SectionKey: *row.SectionKey, SectionType: *row.SectionType, EntryID: row.EntryID}
	}
	return comment
}
