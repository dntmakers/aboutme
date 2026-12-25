package track

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"danny.vn/aboutme/apps/server/internal/store"
)

type Store struct{}

func NewStore() *Store { return &Store{} }

type Page struct {
	Entries      []Entry
	Next         *string
	Total        int64
	Technologies []string
}

func (s *Store) GetTx(ctx context.Context, q *store.Queries, owner, id uuid.UUID) (Entry, error) {
	row, err := s.row(ctx, q, owner, id)
	if err != nil {
		return Entry{}, err
	}
	return FromRow(row)
}

func (s *Store) MatchTx(ctx context.Context, q *store.Queries, owner, id uuid.UUID, revision int64) (Entry, error) {
	current, err := s.GetTx(ctx, q, owner, id)
	if err != nil {
		return Entry{}, err
	}
	if current.Revision != revision {
		return Entry{}, &RevisionMismatch{Current: current}
	}
	return current, nil
}

func (s *Store) CreateTx(ctx context.Context, q *store.Queries, owner uuid.UUID, content Content, writer string, now time.Time) (Entry, error) {
	prepared, err := s.admit(ctx, q, owner, content, now)
	if err != nil {
		return Entry{}, err
	}
	usage, err := q.GetTrackUsage(ctx, owner)
	if err != nil {
		return Entry{}, fmt.Errorf("track: read usage: %w", err)
	}
	if usage.Entries >= MaxEntries || usage.Bytes+int64(prepared.size) > MaxAccountBytes {
		return Entry{}, ErrLimit
	}
	row, err := q.CreateTrackEntry(ctx, store.CreateTrackEntryParams{
		UserID: owner, EntryDate: prepared.date, Kind: prepared.content.Kind, Title: prepared.content.Title,
		Body: prepared.content.Body, Technologies: prepared.content.Technologies, Links: prepared.links,
		ProjectID: prepared.content.ProjectID, Writer: writer, ByteSize: prepared.size, WrittenAt: now,
	})
	if err != nil {
		return Entry{}, fmt.Errorf("track: create: %w", err)
	}
	return FromRow(row)
}

func (s *Store) ReplaceTx(ctx context.Context, q *store.Queries, owner, id uuid.UUID, revision int64, content Content, writer string, now time.Time) (Entry, error) {
	current, err := s.row(ctx, q, owner, id)
	if err != nil {
		return Entry{}, err
	}
	if current.Revision != revision {
		entry, rowErr := FromRow(current)
		if rowErr != nil {
			return Entry{}, rowErr
		}
		return Entry{}, &RevisionMismatch{Current: entry}
	}
	prepared, err := s.admit(ctx, q, owner, content, now)
	if err != nil {
		return Entry{}, err
	}
	usage, err := q.GetTrackUsage(ctx, owner)
	if err != nil {
		return Entry{}, fmt.Errorf("track: read usage: %w", err)
	}
	if usage.Bytes-int64(current.ByteSize)+int64(prepared.size) > MaxAccountBytes {
		return Entry{}, ErrLimit
	}
	row, err := q.ReplaceTrackEntryCAS(ctx, store.ReplaceTrackEntryCASParams{
		ID: id, UserID: owner, ExpectedRevision: revision,
		EntryDate: prepared.date, Kind: prepared.content.Kind, Title: prepared.content.Title,
		Body: prepared.content.Body, Technologies: prepared.content.Technologies, Links: prepared.links,
		ProjectID: prepared.content.ProjectID, Writer: writer, ByteSize: prepared.size, WrittenAt: now,
	})
	if err != nil {
		return Entry{}, fmt.Errorf("track: replace: %w", err)
	}
	return FromRow(row)
}

func (s *Store) DeleteTx(ctx context.Context, q *store.Queries, owner, id uuid.UUID, revision int64) error {
	if _, err := s.MatchTx(ctx, q, owner, id, revision); err != nil {
		return err
	}
	n, err := q.DeleteTrackEntryCAS(ctx, store.DeleteTrackEntryCASParams{ID: id, UserID: owner, Revision: revision})
	if err != nil {
		return fmt.Errorf("track: delete: %w", err)
	}
	if n != 1 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ListTx(ctx context.Context, q *store.Queries, owner uuid.UUID, filter Filter) (Page, error) {
	params := store.ListTrackEntriesParams{
		UserID: owner, ProjectID: filter.ProjectID, PageLimit: filter.Limit + 1,
		Kind: optional(filter.Kind), Technology: optional(filter.Technology),
		FromDate: optionalDate(filter.From), ToDate: optionalDate(filter.To),
	}
	if filter.Text != "" {
		params.Pattern = optional(likePattern(filter.Text))
	}
	if filter.After != nil {
		params.AfterDate, params.AfterID = optionalDate(filter.After.Date), &filter.After.ID
	}
	rows, err := q.ListTrackEntries(ctx, params)
	if err != nil {
		return Page{}, fmt.Errorf("track: list: %w", err)
	}
	page := Page{Entries: []Entry{}, Technologies: []string{}}
	more := len(rows) > int(filter.Limit)
	if more {
		rows = rows[:filter.Limit]
	}
	for _, row := range rows {
		entry, rowErr := FromRow(row)
		if rowErr != nil {
			return Page{}, rowErr
		}
		page.Entries = append(page.Entries, entry)
	}
	if more {
		last := page.Entries[len(page.Entries)-1]
		page.Next = optional(Cursor{Date: last.Date, ID: last.ID}.String())
	}
	usage, err := q.GetTrackUsage(ctx, owner)
	if err != nil {
		return Page{}, fmt.Errorf("track: read usage: %w", err)
	}
	page.Total = usage.Entries
	names, err := q.ListTrackTechnologyNames(ctx, owner)
	if err != nil {
		return Page{}, fmt.Errorf("track: list technologies: %w", err)
	}
	page.Technologies = append(page.Technologies, names...)
	return page, nil
}

func (s *Store) row(ctx context.Context, q *store.Queries, owner, id uuid.UUID) (store.TrackEntry, error) {
	row, err := q.GetTrackEntryForUser(ctx, store.GetTrackEntryForUserParams{ID: id, UserID: owner})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.TrackEntry{}, ErrNotFound
	}
	if err != nil {
		return store.TrackEntry{}, fmt.Errorf("track: read: %w", err)
	}
	return row, nil
}

type admitted struct {
	content Content
	date    pgtype.Date
	links   json.RawMessage
	size    int32
}

func (s *Store) admit(ctx context.Context, q *store.Queries, owner uuid.UUID, content Content, now time.Time) (admitted, error) {
	prepared, size, err := Prepare(content, now)
	if err != nil {
		return admitted{}, err
	}
	if size < 0 || size > math.MaxInt32 {
		return admitted{}, ErrInvalid
	}
	if prepared.ProjectID != nil {
		owned, countErr := q.CountOwnedProjects(ctx, store.CountOwnedProjectsParams{UserID: owner, Ids: []uuid.UUID{*prepared.ProjectID}})
		if countErr != nil {
			return admitted{}, fmt.Errorf("track: check project: %w", countErr)
		}
		if owned != 1 {
			return admitted{}, ErrProjectNotFound
		}
	}
	links, err := json.Marshal(prepared.Links)
	if err != nil {
		return admitted{}, ErrInvalid
	}
	return admitted{content: prepared, date: optionalDate(prepared.Date), links: links, size: int32(size)}, nil
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func optionalDate(value string) pgtype.Date {
	date, ok := parseDate(value)
	return pgtype.Date{Time: date, Valid: ok}
}
