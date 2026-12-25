package admission

import (
	"context"
	"errors"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var (
	ErrUnavailable = errors.New("admission: evidence unavailable")
	ErrRefused     = errors.New("admission: evidence refused")
)

type Evidence struct {
	Release           protocol.Release
	Images            protocol.Images
	Observer          protocol.Observer
	BundleHash        protocol.Hash
	SchemaFloor       *protocol.Tag
	MigrationManifest protocol.Hash
	MigrationHead     int64
	DocumentVersions  []uint64
	OldestRead        time.Time
}

type EvidenceSource interface {
	ForRequest(context.Context, protocol.Request) (Evidence, error)
	ForRelease(context.Context, protocol.Tag, protocol.Mode) (Evidence, error)
	SameDocumentVersions(ctx context.Context, a, b protocol.SHA) (bool, error)
}

type RefusingSource struct{}

func (RefusingSource) ForRequest(context.Context, protocol.Request) (Evidence, error) {
	return Evidence{}, ErrRefused
}

func (RefusingSource) ForRelease(context.Context, protocol.Tag, protocol.Mode) (Evidence, error) {
	return Evidence{}, ErrRefused
}

func (RefusingSource) SameDocumentVersions(ctx context.Context, a, b protocol.SHA) (bool, error) {
	return false, ErrRefused
}
