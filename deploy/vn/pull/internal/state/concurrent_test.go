//go:build unix

package state_test

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

type mountedFiles struct{ state.Files }

func (mountedFiles) Mounted(string) (bool, error) { return true, nil }

func (mountedFiles) SameDirectory(string, string) (bool, error) { return true, nil }

func TestTwoUpdatersUnderTheRealLock(t *testing.T) {
	root := tempRoot(t)
	p := state.Paths{
		Fence:  filepath.Join(root, "fence.json"),
		Data:   root,
		Run:    root,
		Status: filepath.Join(root, "status.json"),
	}
	d := deliveryState(t)
	must(t, os.WriteFile(p.Fence, fenceBytes(t, &d), 0o644))
	must(t, os.Chmod(p.Fence, 0o644))

	const each = 20
	var group sync.WaitGroup
	for range 2 {
		s := open(mountedFiles{state.OSOwnedBy(uid())}, p)
		group.Go(func() {
			for range each {
				err := s.UpdateFence(t.Context(), func(f *state.Fence) error {
					f.Delivery.Expectation.Revision++
					return nil
				})
				if err != nil {
					t.Error(err)
					return
				}
			}
		})
	}
	group.Wait()
	s := open(mountedFiles{state.OSOwnedBy(uid())}, p)
	fence, err := s.Fence(t.Context())
	must(t, err)
	if got := fence.Delivery.Expectation.Revision; got != d.Expectation.Revision+2*each {
		t.Fatalf("revision = %d, want %d", got, d.Expectation.Revision+2*each)
	}
	_, err = os.Stat(p.Status)
	must(t, err)
}
