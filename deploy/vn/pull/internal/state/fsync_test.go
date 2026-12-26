//go:build unix

package state_test

import (
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

func TestSimulatedFsyncFailureStaysLost(t *testing.T) {
	disk := statetest.New(paths())
	path := paths().Data + "/a"
	file, err := disk.Create(path, 0o644)
	must(t, err)
	_, err = file.Write([]byte("new"))
	must(t, err)
	disk.FailAt(1)
	wantIs(t, file.Sync(), statetest.ErrInjected)
	disk.FailAt(0)
	must(t, file.Sync())
	must(t, file.Close())
	must(t, disk.SyncDir(paths().Data))
	for _, survivor := range disk.Crashes() {
		if got, _ := survivor.Get(path); len(got) == 0 {
			return
		}
	}
	t.Fatal("no power cut loses the pages of a failed fsync")
}
