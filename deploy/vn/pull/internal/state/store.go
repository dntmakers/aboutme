package state

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sync/atomic"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const lockWait = 30 * time.Second

var (
	errLockOrder  = errors.New("state: lock taken twice or out of order")
	errNoDelivery = errors.New("state: the delivery lock is not held")
)

type Paths struct{ Fence, Data, Status string }

func DefaultPaths() Paths {
	return Paths{
		Fence:  "/var/lib/aboutme/fence.json",
		Data:   "/srv/data",
		Status: "/var/lib/aboutme/deploy-status/deploy-status.json",
	}
}

type Store struct {
	files Files
	paths Paths
	now   func() time.Time
	view  func(protocol.DeliveryState, *protocol.Journal, protocol.Time) (protocol.Status, error)
}

func Open(f Files, paths Paths, now func() time.Time) *Store {
	return &Store{files: f, paths: paths, now: now, view: delivery.View}
}

type (
	bundleHeld   struct{ store *Store }
	deliveryHeld struct{ store *Store }
)

func holds(ctx context.Context, key any) bool {
	held, ok := ctx.Value(key).(*atomic.Bool)
	return ok && held.Load()
}

func (s *Store) WithBundle(ctx context.Context, fn func(context.Context) error) error {
	if holds(ctx, bundleHeld{s}) || holds(ctx, deliveryHeld{s}) {
		return errLockOrder
	}
	if err := s.mountedData(); err != nil {
		return err
	}
	path := filepath.Join(s.paths.Data, "host-operations", ".bundle.lock")
	return s.locked(ctx, path, bundleHeld{s}, fn)
}

func (s *Store) WithDelivery(ctx context.Context, fn func(context.Context) error) error {
	if holds(ctx, deliveryHeld{s}) {
		return errLockOrder
	}
	if err := s.mountedData(); err != nil {
		return err
	}
	dir, err := s.ensureDir(s.paths.Data, deploymentsDir)
	if err != nil {
		return err
	}
	return s.locked(ctx, filepath.Join(dir, ".lock"), deliveryHeld{s}, fn)
}

func (s *Store) locked(ctx context.Context, path string, key any, fn func(context.Context) error) (err error) {
	lock, err := s.files.Lock(ctx, path, lockWait)
	if err != nil {
		return err
	}
	defer closeInto(&err, lock)
	if err := s.mountedData(); err != nil {
		return err
	}
	held := &atomic.Bool{}
	held.Store(true)
	defer held.Store(false)
	return fn(context.WithValue(ctx, key, held))
}

func (s *Store) mountedData() error {
	for _, path := range []string{s.paths.Data, filepath.Dir(s.paths.Fence)} {
		ok, err := s.files.Mounted(path)
		if err != nil {
			return fmt.Errorf("state: check mount: %w", err)
		}
		if !ok {
			return fmt.Errorf("%w: %s is not mounted", ErrUnsafe, path)
		}
	}
	fenceDir, bound := filepath.Dir(s.paths.Fence), filepath.Join(s.paths.Data, "aboutme")
	same, err := s.files.SameDirectory(bound, fenceDir)
	if err != nil {
		return fmt.Errorf("state: check directory: %w", err)
	}
	if !same {
		return fmt.Errorf("%w: %s is not %s on the data volume", ErrUnsafe, fenceDir, bound)
	}
	return nil
}

func (s *Store) unmounted(dir string) error {
	ok, err := s.files.Mounted(dir)
	if err != nil {
		return fmt.Errorf("state: check mount: %w", err)
	}
	if ok {
		return fmt.Errorf("%w: unexpected mount at %s", ErrUnsafe, dir)
	}
	return nil
}

func (s *Store) ensureDir(parent, name string) (string, error) {
	dir := filepath.Join(parent, name)
	if err := s.files.Mkdir(dir, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	if err := s.unmounted(dir); err != nil {
		return "", err
	}
	return dir, s.files.SyncDir(parent)
}

func (s *Store) read(path string, limit int64) ([]byte, error) {
	data, err := s.files.Read(path, limit)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	switch syncErr := s.files.SyncDir(filepath.Dir(path)); {
	case syncErr == nil:
		return data, err
	case err != nil && errors.Is(syncErr, fs.ErrNotExist):
		return nil, err
	default:
		return nil, syncErr
	}
}

func (s *Store) replace(path string, data []byte, mode fs.FileMode) error {
	dir := filepath.Dir(path)
	temp := filepath.Join(dir, "."+filepath.Base(path)+".tmp")
	if err := s.files.Remove(temp); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	file, err := s.files.Create(temp, mode)
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = s.files.Rename(temp, path)
	}
	if err != nil {
		if removeErr := s.files.Remove(temp); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
		return err
	}
	return s.files.SyncDir(dir)
}
