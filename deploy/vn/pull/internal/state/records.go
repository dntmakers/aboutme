package state

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	recordLimit = 64 << 10

	deploymentsDir = "deployments"
	baselinesDir   = "deployment-config"
	journalName    = "journal.json"
)

var privateName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

func (s *Store) Journal(_ context.Context, id protocol.UUID) (protocol.Journal, error) {
	dir, err := s.journalDir(id)
	if err != nil {
		return protocol.Journal{}, err
	}
	raw, err := s.files.Read(filepath.Join(dir, journalName), recordLimit)
	if err != nil {
		return protocol.Journal{}, fmt.Errorf("state: read journal: %w", err)
	}
	journal, err := protocol.Decode[protocol.Journal](raw)
	if err != nil {
		return protocol.Journal{}, fmt.Errorf("state: decode journal: %w", err)
	}
	if journal.Binding.DeploymentID != id {
		return protocol.Journal{}, fmt.Errorf("%w: journal belongs to another deployment", ErrUnsafe)
	}
	return journal, nil
}

func (s *Store) PutJournal(ctx context.Context, j protocol.Journal) (err error) {
	if !holds(ctx, deliveryHeld{s}) {
		return errNoDelivery
	}
	raw, err := protocol.Encode(j)
	if err != nil {
		return fmt.Errorf("state: encode journal: %w", err)
	}
	if err := s.putInJournal(j.Binding.DeploymentID, journalName, raw); err != nil {
		return err
	}
	if err := s.WriteStatus(ctx); err != nil {
		if errors.Is(err, ErrStatus) {
			return err
		}
		return fmt.Errorf("%w: %s", ErrStatus, err.Error())
	}
	return nil
}

func (s *Store) PutPrivate(ctx context.Context, id protocol.UUID, name string, data []byte) error {
	if !holds(ctx, deliveryHeld{s}) {
		return errNoDelivery
	}
	if !privateName.MatchString(name) || name == journalName {
		return fmt.Errorf("%w: private file name", ErrUnsafe)
	}
	if len(data) > recordLimit {
		return fmt.Errorf("state: write private file: %w", protocol.ErrSize)
	}
	return s.putInJournal(id, name, data)
}

func (s *Store) putInJournal(id protocol.UUID, name string, data []byte) error {
	if err := id.Validate(); err != nil {
		return err
	}
	if err := s.mountedData(); err != nil {
		return err
	}
	parent, err := s.ensureDir(s.paths.Data, deploymentsDir)
	if err != nil {
		return err
	}
	dir, err := s.ensureDir(parent, string(id))
	if err != nil {
		return err
	}
	if err := s.replace(filepath.Join(dir, name), data, 0o600); err != nil {
		return fmt.Errorf("state: write %s: %w", name, err)
	}
	return nil
}

func (s *Store) Journals(context.Context) ([]protocol.UUID, error) {
	if err := s.mountedData(); err != nil {
		return nil, err
	}
	dir := filepath.Join(s.paths.Data, deploymentsDir)
	if err := s.unmounted(dir); err != nil {
		return nil, err
	}
	names, err := s.files.List(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("state: list journals: %w", err)
	}
	var ids []protocol.UUID
	for _, name := range names {
		if id := protocol.UUID(name); id.Validate() == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (s *Store) RemoveJournal(ctx context.Context, id protocol.UUID) error {
	if !holds(ctx, deliveryHeld{s}) {
		return errNoDelivery
	}
	dir, err := s.journalDir(id)
	if err != nil {
		return err
	}
	fence, err := s.readFence()
	if err != nil {
		return err
	}
	if fence.DeliveryErr != nil {
		return delivery.Refusal{Code: protocol.CodeUnsafeState}
	}
	if d := fence.Delivery; d != nil && d.Owner != nil && d.Owner.DeploymentID == id {
		return delivery.Refusal{Code: protocol.CodeOwned}
	}
	if err = s.removeDir(dir); err != nil {
		return fmt.Errorf("state: remove journal: %w", err)
	}
	err = s.files.SyncDir(filepath.Dir(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

func (s *Store) removeDir(dir string) error {
	names, err := s.files.List(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := s.files.Remove(filepath.Join(dir, journalName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := s.files.SyncDir(dir); err != nil {
		return err
	}
	for _, name := range names {
		if name == journalName {
			continue
		}
		if err := s.files.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	if err := s.files.SyncDir(dir); err != nil {
		return err
	}
	return s.files.Remove(dir)
}

func (s *Store) Baseline(_ context.Context, epoch protocol.UUID, n uint64) (protocol.Baseline, error) {
	dir, err := s.baselineDir(epoch)
	if err != nil {
		return protocol.Baseline{}, err
	}
	raw, err := s.files.Read(filepath.Join(dir, baselineName(n)), recordLimit)
	if err != nil {
		return protocol.Baseline{}, fmt.Errorf("state: read baseline: %w", err)
	}
	baseline, err := protocol.Decode[protocol.Baseline](raw)
	if err != nil {
		return protocol.Baseline{}, fmt.Errorf("state: decode baseline: %w", err)
	}
	return baseline, nil
}

func (s *Store) PutBaseline(ctx context.Context, epoch protocol.UUID, n uint64, b protocol.Baseline) error {
	if !holds(ctx, deliveryHeld{s}) {
		return errNoDelivery
	}
	if err := epoch.Validate(); err != nil {
		return err
	}
	if n > protocol.MaxInteger {
		return fmt.Errorf("%w: baseline revision", protocol.ErrInvalid)
	}
	raw, err := protocol.Encode(b)
	if err != nil {
		return fmt.Errorf("state: encode baseline: %w", err)
	}
	if err = s.mountedData(); err != nil {
		return err
	}
	fence, err := s.readFence()
	if err != nil {
		return err
	}
	parent, err := s.ensureDir(s.paths.Data, baselinesDir)
	if err != nil {
		return err
	}
	dir, err := s.ensureDir(parent, string(epoch))
	if err != nil {
		return err
	}
	path := filepath.Join(dir, baselineName(n))
	if d := fence.Delivery; d != nil && d.Expectation.Epoch == epoch && d.Expectation.Installed.ConfigRevision == n {
		existing, err := s.files.Read(path, recordLimit)
		if err != nil || !bytes.Equal(existing, raw) {
			return errors.Join(delivery.Refusal{Code: protocol.CodeUnsafeState}, err)
		}
		return s.files.SyncDir(dir)
	}
	if err := s.replace(path, raw, 0o600); err != nil {
		return fmt.Errorf("state: write baseline: %w", err)
	}
	return nil
}

func (s *Store) journalDir(id protocol.UUID) (string, error) {
	return s.recordDir(deploymentsDir, id)
}

func (s *Store) baselineDir(epoch protocol.UUID) (string, error) {
	return s.recordDir(baselinesDir, epoch)
}

func (s *Store) recordDir(kind string, id protocol.UUID) (string, error) {
	if err := id.Validate(); err != nil {
		return "", err
	}
	if err := s.mountedData(); err != nil {
		return "", err
	}
	parent := filepath.Join(s.paths.Data, kind)
	dir := filepath.Join(parent, string(id))
	for _, path := range []string{parent, dir} {
		if err := s.unmounted(path); err != nil {
			return "", err
		}
	}
	return dir, nil
}

func baselineName(n uint64) string { return strconv.FormatUint(n, 10) + ".json" }
