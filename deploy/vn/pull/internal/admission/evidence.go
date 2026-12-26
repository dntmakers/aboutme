package admission

import (
	"context"
	"errors"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var (
	ErrUnavailable = errors.New("admission: evidence unavailable")
	ErrRefused     = errors.New("admission: evidence refused")
)

type EvidenceSource interface {
	ForRequest(context.Context, protocol.Request) (delivery.Evidence, error)
	ForRelease(ctx context.Context, tag protocol.Tag, mode protocol.Mode) (delivery.Evidence, error)
	Known(ctx context.Context, source protocol.SHA) (protocol.Versions, error)
}

type RefusingSource struct{}

func (RefusingSource) ForRequest(context.Context, protocol.Request) (delivery.Evidence, error) {
	return delivery.Evidence{}, ErrRefused
}

func (RefusingSource) ForRelease(context.Context, protocol.Tag, protocol.Mode) (delivery.Evidence, error) {
	return delivery.Evidence{}, ErrRefused
}

func (RefusingSource) Known(context.Context, protocol.SHA) (protocol.Versions, error) {
	return protocol.Versions{}, ErrRefused
}
