package state

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

var ErrStatus = errors.New("state: public status not written")

func Damaged(err error) bool {
	for _, cause := range []error{
		fs.ErrNotExist, ErrUnsafe,
		protocol.ErrSize, protocol.ErrSyntax, protocol.ErrCanonical, protocol.ErrInvalid,
	} {
		if errors.Is(err, cause) {
			return true
		}
	}
	return false
}

func (s *Store) WriteStatus(ctx context.Context) (err error) {
	if err = s.mountedData(); err != nil {
		return err
	}
	lock, err := s.lockFence(ctx)
	if err != nil {
		return err
	}
	defer closeInto(&err, lock)
	fence, err := s.readFence()
	if err != nil {
		return err
	}
	return s.statusAfter(ctx, fence)
}

func (s *Store) statusAfter(ctx context.Context, fence Fence) error {
	if err := s.publish(ctx, fence); err != nil {
		return fmt.Errorf("%w: %s", ErrStatus, err.Error())
	}
	return nil
}

func (s *Store) publish(ctx context.Context, fence Fence) error {
	if fence.Delivery == nil {
		return s.removeStatus()
	}
	var journal *protocol.Journal
	if owner := fence.Delivery.Owner; owner != nil {
		j, err := s.Journal(ctx, owner.DeploymentID)
		if err != nil && !Damaged(err) {
			return err
		}
		if err == nil && j.Binding == *owner {
			journal = &j
		}
	}
	status, err := s.view(*fence.Delivery, journal, protocol.NewTime(s.now()))
	if err != nil {
		return err
	}
	raw, err := protocol.Encode(status)
	if err != nil {
		return err
	}
	return s.replace(s.paths.Status, raw, 0o644)
}

func (s *Store) removeStatus() error {
	if err := s.files.Remove(s.paths.Status); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := s.files.SyncDir(filepath.Dir(s.paths.Status)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
