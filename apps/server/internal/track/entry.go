package track

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
)

const (
	MaxEntries         = 1000
	MaxAccountBytes    = 4 << 20
	MaxRequestBytes    = 64 << 10
	MaxBodyBytes       = 8192
	MaxTitleRunes      = 120
	MaxTechnologies    = 10
	MaxTechnologyRunes = 40
	MaxLinks           = 5
	MaxLinkBytes       = 1024
	MaxLabelRunes      = 80
	DefaultPageSize    = 50
	MaxPageSize        = 100
	MaxSearchRunes     = 80
)

const (
	WriterOwner = "owner"
	WriterAgent = "agent"
)

const (
	dateLayout        = "2006-01-02"
	easternmostOffset = 14 * time.Hour
)

var (
	ErrInvalid         = errors.New("track entry is invalid")
	ErrFilter          = errors.New("track list filter is invalid")
	ErrNotFound        = errors.New("track entry not found")
	ErrProjectNotFound = errors.New("track entry project not found")
	ErrLimit           = errors.New("track limit reached")
)

type Link struct {
	URL   string `json:"url"`
	Label string `json:"label,omitempty"`
}

type Content struct {
	Date         string     `json:"date"`
	Kind         string     `json:"kind"`
	Title        string     `json:"title"`
	Body         string     `json:"body"`
	Technologies []string   `json:"technologies"`
	Links        []Link     `json:"links"`
	ProjectID    *uuid.UUID `json:"projectId"`
}

type Entry struct {
	ID       uuid.UUID `json:"id"`
	Revision int64     `json:"revision,string"`
	Content
	CreatedBy string    `json:"createdBy"`
	UpdatedBy string    `json:"updatedBy"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type RevisionMismatch struct {
	Current Entry
}

func (e *RevisionMismatch) Error() string { return "track entry revision mismatch" }

func FromRow(row store.TrackEntry) (Entry, error) {
	links := []Link{}
	if err := json.Unmarshal(row.Links, &links); err != nil || !row.EntryDate.Valid {
		return Entry{}, errors.New("track: invalid stored entry")
	}
	return Entry{
		ID: row.ID, Revision: row.Revision,
		Content: Content{
			Date: row.EntryDate.Time.Format(dateLayout), Kind: row.Kind, Title: row.Title, Body: row.Body,
			Technologies: append([]string{}, row.Technologies...), Links: links, ProjectID: row.ProjectID,
		},
		CreatedBy: row.CreatedBy, UpdatedBy: row.UpdatedBy,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}, nil
}
