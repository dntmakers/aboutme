package state

import (
	"context"
	"errors"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var errNotImplemented = errors.New("not implemented")

type Fence struct {
	MinimumTag  protocol.Tag
	Operation   *Operation
	Delivery    *protocol.DeliveryState
	DeliveryErr error
}

type Operation struct{ ID, Kind, Tag, StartedAt, CheckedAt string }

type Paths struct{ Fence, Data, Run, Status string }

type Store struct {
	files Files
	paths Paths
	now   func() time.Time
}

func Open(f Files, paths Paths, now func() time.Time) *Store {
	return &Store{files: f, paths: paths, now: now}
}

func (s *Store) Fence(context.Context) (Fence, error) { return Fence{}, errNotImplemented }

func (s *Store) UpdateFence(context.Context, func(*Fence) error) error { return errNotImplemented }

func (s *Store) WithBundle(context.Context, func(context.Context) error) error {
	return errNotImplemented
}

func (s *Store) WithDelivery(context.Context, func(context.Context) error) error {
	return errNotImplemented
}

func (s *Store) Journal(context.Context, protocol.UUID) (protocol.Journal, error) {
	return protocol.Journal{}, errNotImplemented
}

func (s *Store) PutJournal(context.Context, protocol.Journal) error { return errNotImplemented }

func (s *Store) Journals(context.Context) ([]protocol.UUID, error) { return nil, errNotImplemented }

func (s *Store) RemoveJournal(context.Context, protocol.UUID) error { return errNotImplemented }

func (s *Store) PutPrivate(ctx context.Context, id protocol.UUID, name string, data []byte) error {
	return errNotImplemented
}

func (s *Store) Baseline(ctx context.Context, epoch protocol.UUID, n uint64) (protocol.Baseline, error) {
	return protocol.Baseline{}, errNotImplemented
}

func (s *Store) PutBaseline(ctx context.Context, epoch protocol.UUID, n uint64, b protocol.Baseline) error {
	return errNotImplemented
}

func (s *Store) WriteStatus(context.Context) error { return errNotImplemented }
