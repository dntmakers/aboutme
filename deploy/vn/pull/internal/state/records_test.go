//go:build unix

package state_test

import (
	"context"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func TestJournalRoundTripAndRemoval(t *testing.T) {
	d := deliveryState(t)
	j := example[protocol.Journal](t, "Journal")
	id := j.Binding.DeploymentID
	disk := newDisk(t, &d)
	s := open(disk, paths())
	ids, err := s.Journals(t.Context())
	if err != nil || len(ids) != 0 {
		t.Fatalf("Journals = %v, %v", ids, err)
	}
	must(t, inDelivery(s, func(ctx context.Context) error {
		must(t, s.PutPrivate(ctx, id, "previous-release.json", []byte("{}")))
		return s.PutJournal(ctx, j)
	}))
	got, err := s.Journal(t.Context(), id)
	must(t, err)
	if string(encode(t, got)) != string(encode(t, j)) {
		t.Fatal("journal differs")
	}
	ids, err = s.Journals(t.Context())
	if err != nil || !slices.Equal(ids, []protocol.UUID{id}) {
		t.Fatalf("Journals = %v, %v", ids, err)
	}
	must(t, inDelivery(s, func(ctx context.Context) error {
		must(t, s.RemoveJournal(ctx, id))
		return s.RemoveJournal(ctx, id)
	}))
	_, err = s.Journal(t.Context(), id)
	wantIs(t, err, fs.ErrNotExist)
}

func TestRemoveJournalKeepsTheOwners(t *testing.T) {
	d := deliveryState(t)
	j := example[protocol.Journal](t, "Journal")
	d.Owner = &j.Binding
	for name, tc := range map[string]struct {
		fence []byte
		code  protocol.ErrorCode
	}{
		"owned":  {fenceBytes(t, &d), protocol.CodeOwned},
		"broken": {[]byte("{" + floorFields + `, "delivery": 1}`), protocol.CodeUnsafeState},
	} {
		t.Run(name, func(t *testing.T) {
			disk := newDisk(t, nil)
			disk.Put(paths().Fence, tc.fence, 0o644)
			s := open(disk, paths())
			err := inDelivery(s, func(ctx context.Context) error { return s.RemoveJournal(ctx, j.Binding.DeploymentID) })
			wantCode(t, err, tc.code)
		})
	}
}

func TestPrivateFileNames(t *testing.T) {
	s := open(newDisk(t, nil), paths())
	id := example[protocol.Journal](t, "Journal").Binding.DeploymentID
	must(t, inDelivery(s, func(ctx context.Context) error {
		for _, name := range []string{"", "journal.json", "../x", "a/b", ".hidden", strings.Repeat("a", 65)} {
			wantIs(t, s.PutPrivate(ctx, id, name, nil), state.ErrUnsafe)
		}
		wantIs(t, s.PutPrivate(ctx, id, "log", make([]byte, 64<<10+1)), protocol.ErrSize)
		wantIs(t, s.PutPrivate(ctx, "../..", "log", nil), protocol.ErrInvalid)
		return s.PutPrivate(ctx, id, "recovery-1.json", []byte("x"))
	}))
}

func TestSelectedBaselineNeverChanges(t *testing.T) {
	d := deliveryState(t)
	n := d.Expectation.Installed.ConfigRevision
	baseline := example[protocol.Baseline](t, "Baseline")
	other := baseline
	other.Files = nil
	disk := newDisk(t, nil)
	s := open(disk, paths())
	put := func(revision uint64, b protocol.Baseline) error {
		return inDelivery(s, func(ctx context.Context) error { return s.PutBaseline(ctx, epoch, revision, b) })
	}
	must(t, put(n, other))
	must(t, put(n, baseline))
	disk.Put(paths().Fence, fenceBytes(t, &d), 0o644)
	must(t, put(n, baseline))
	wantCode(t, put(n, other), protocol.CodeUnsafeState)
	must(t, put(n+1, other))
	must(t, put(n+1, baseline))
	got, err := s.Baseline(t.Context(), epoch, n)
	must(t, err)
	if string(encode(t, got)) != string(encode(t, baseline)) {
		t.Fatal("selected baseline changed")
	}
	must(t, disk.Remove(filepath.Join(paths().Data, "deployment-config", string(epoch), "3.json")))
	wantCode(t, put(n, baseline), protocol.CodeUnsafeState)
}

func TestStatus(t *testing.T) {
	d := deliveryState(t)
	j := example[protocol.Journal](t, "Journal")
	d.Owner = &j.Binding
	disk := newDisk(t, &d)
	s := open(disk, paths())
	read := func() protocol.Status {
		raw, ok := disk.Get(paths().Status)
		if !ok {
			t.Fatal("no status")
		}
		status, err := protocol.Decode[protocol.Status](raw)
		must(t, err)
		return status
	}
	must(t, s.WriteStatus(t.Context()))
	if status := read(); status.Phase != nil || status.Operation == nil {
		t.Fatalf("status without a journal = %+v", status)
	}
	must(t, inDelivery(s, func(ctx context.Context) error { return s.PutJournal(ctx, j) }))
	if status := read(); status.Phase == nil || *status.Phase != j.Phase {
		t.Fatalf("status = %+v", status)
	}
	must(t, s.UpdateFence(t.Context(), func(f *state.Fence) error {
		f.Delivery = nil
		return nil
	}))
	if _, ok := disk.Get(paths().Status); ok {
		t.Fatal("status kept without enrollment")
	}
}

func TestStatusFailureDoesNotHideTheDurableWrite(t *testing.T) {
	d := deliveryState(t)
	disk := newDisk(t, &d)
	s := open(disk, paths())
	disk.Chmod(filepath.Dir(paths().Status), 0o777)
	err := s.UpdateFence(t.Context(), func(f *state.Fence) error {
		f.Delivery.Expectation.Revision++
		return nil
	})
	wantIs(t, err, state.ErrStatus)
	fence, err := s.Fence(t.Context())
	must(t, err)
	if fence.Delivery.Expectation.Revision != d.Expectation.Revision+1 {
		t.Fatal("fence not written")
	}
	wantIs(t, s.WriteStatus(t.Context()), state.ErrStatus)
	j := example[protocol.Journal](t, "Journal")
	release := disk.Hold(lockPath())
	defer release()
	err = inDelivery(s, func(ctx context.Context) error { return s.PutJournal(ctx, j) })
	wantIs(t, err, state.ErrStatus)
	_, err = s.Journal(t.Context(), j.Binding.DeploymentID)
	must(t, err)
}
