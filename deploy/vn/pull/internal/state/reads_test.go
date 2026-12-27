//go:build unix

package state_test

import (
	"context"
	"io/fs"
	"path/filepath"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

func unsyncedWrite(t *testing.T, disk *statetest.Disk, path string, data []byte, mode fs.FileMode) {
	t.Helper()
	temp := path + ".other"
	file, err := disk.Create(temp, mode)
	must(t, err)
	_, err = file.Write(data)
	must(t, err)
	must(t, file.Sync())
	must(t, file.Close())
	must(t, disk.Rename(temp, path))
}

func survives(t *testing.T, disk *statetest.Disk, path, want string) {
	t.Helper()
	for _, survivor := range disk.Crashes() {
		got, found := survivor.Get(path)
		if found != (want != "") || string(got) != want {
			t.Fatalf("after a power cut %s holds %q, want %q", path, got, want)
		}
	}
}

func TestReadsReportOnlyWhatAPowerCutKeeps(t *testing.T) {
	d := deliveryState(t)
	journal := example[protocol.Journal](t, "Journal")
	id := journal.Binding.DeploymentID
	journalPath := filepath.Join(paths().Data, "deployments", string(id), "journal.json")
	withJournal := func(t *testing.T) *statetest.Disk {
		t.Helper()
		disk := newDisk(t, &d)
		s := open(disk, paths())
		must(t, inDelivery(s, func(ctx context.Context) error { return s.PutJournal(ctx, journal) }))
		return disk
	}

	t.Run("fence", func(t *testing.T) {
		disk := newDisk(t, &d)
		next := fenceBytes(t, nil)
		unsyncedWrite(t, disk, paths().Fence, next, 0o644)
		fence, err := open(disk, paths()).Fence(t.Context())
		must(t, err)
		if fence.Delivery != nil {
			t.Fatal("read the replaced fence")
		}
		survives(t, disk, paths().Fence, string(next))
	})
	t.Run("journal", func(t *testing.T) {
		disk := withJournal(t)
		next := journal
		next.Phase = protocol.PhaseFailed
		raw := encode(t, next)
		unsyncedWrite(t, disk, journalPath, raw, 0o600)
		got, err := open(disk, paths()).Journal(t.Context(), id)
		must(t, err)
		if got.Phase != protocol.PhaseFailed {
			t.Fatal("read the replaced journal")
		}
		survives(t, disk, journalPath, string(raw))
	})
	t.Run("removed journal", func(t *testing.T) {
		disk := withJournal(t)
		must(t, disk.Remove(journalPath))
		_, err := open(disk, paths()).Journal(t.Context(), id)
		wantIs(t, err, fs.ErrNotExist)
		survives(t, disk, journalPath, "")
	})
	t.Run("no journal directory", func(t *testing.T) {
		_, err := open(newDisk(t, &d), paths()).Journal(t.Context(), id)
		wantIs(t, err, fs.ErrNotExist)
	})
}

type stuckFiles struct {
	*statetest.Disk
	dir string
}

func (f stuckFiles) SyncDir(dir string) error {
	if dir == f.dir {
		return fs.ErrPermission
	}
	return f.Disk.SyncDir(dir)
}

func TestWriteStatus_KeepsTheOldStatusWhenTheJournalCannotBeRead(t *testing.T) {
	d := deliveryState(t)
	journal := example[protocol.Journal](t, "Journal")
	d.Owner = &journal.Binding
	disk := newDisk(t, &d)
	s := open(disk, paths())
	must(t, inDelivery(s, func(ctx context.Context) error { return s.PutJournal(ctx, journal) }))
	before, _ := disk.Get(paths().Status)
	dir := filepath.Join(paths().Data, "deployments", string(journal.Binding.DeploymentID))
	wantIs(t, open(stuckFiles{disk, dir}, paths()).WriteStatus(t.Context()), state.ErrStatus)
	if after, _ := disk.Get(paths().Status); string(after) != string(before) || len(before) == 0 {
		t.Errorf("status = %s, want %s", after, before)
	}
	disk.Put(filepath.Join(dir, "journal.json"), []byte("{"), 0o600)
	must(t, s.WriteStatus(t.Context()))
}
