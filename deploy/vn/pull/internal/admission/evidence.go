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
	Known             protocol.Versions
	Publication       *protocol.Publication
	RollbackEvidence  *protocol.Hash
	OldestRead        time.Time
}

type EvidenceSource interface {
	ForRequest(context.Context, protocol.Request) (Evidence, error)
	ForRelease(ctx context.Context, tag protocol.Tag, mode protocol.Mode) (Evidence, error)
	Known(ctx context.Context, source protocol.SHA) (protocol.Versions, error)
}

type RefusingSource struct{}

func (RefusingSource) ForRequest(context.Context, protocol.Request) (Evidence, error) {
	return Evidence{}, ErrRefused
}

func (RefusingSource) ForRelease(context.Context, protocol.Tag, protocol.Mode) (Evidence, error) {
	return Evidence{}, ErrRefused
}

func (RefusingSource) Known(context.Context, protocol.SHA) (protocol.Versions, error) {
	return protocol.Versions{}, ErrRefused
}
