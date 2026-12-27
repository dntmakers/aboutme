//go:build unix

package state_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func promptly(t *testing.T, call func() error) error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- call() }()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("the call blocked")
		return nil
	}
}

func TestOSRefusesWhatIsNotARegularFile(t *testing.T) {
	root := tempRoot(t)
	files := state.OSOwnedBy(uid())
	for name, make := range map[string]func(string) error{
		"fifo":      func(path string) error { return unix.Mkfifo(path, 0o644) },
		"directory": func(path string) error { return os.Mkdir(path, 0o700) },
		"device": func(path string) error {
			if uid() != 0 {
				return nil
			}
			return unix.Mknod(path, unix.S_IFCHR|0o644, int(unix.Mkdev(1, 3))) //nolint:gosec // The null device number fits an int.
		},
	} {
		t.Run(name, func(t *testing.T) {
			if name == "device" && uid() != 0 {
				t.Skip("only root makes a device node")
			}
			path := filepath.Join(root, name)
			must(t, make(path))
			must(t, os.Chmod(path, 0o644))
			wantIs(t, promptly(t, func() error {
				_, err := files.Read(path, 1)
				return err
			}), state.ErrUnsafe)
			wantIs(t, promptly(t, func() error {
				_, err := files.Lock(t.Context(), path, time.Millisecond)
				return err
			}), state.ErrUnsafe)
		})
	}
}

func TestSingleFile(t *testing.T) {
	regular := func() unix.Stat_t {
		var st unix.Stat_t
		st.Mode, st.Nlink, st.Uid = unix.S_IFREG|0o644, 1, 7
		return st
	}
	if !state.SingleFile(7, regular()) {
		t.Fatal("refused a regular file of the owner")
	}
	for name, damage := range map[string]func(*unix.Stat_t){
		"owner":            func(st *unix.Stat_t) { st.Uid = 8 },
		"second link":      func(st *unix.Stat_t) { st.Nlink = 2 },
		"fifo":             func(st *unix.Stat_t) { st.Mode = unix.S_IFIFO | 0o644 },
		"character device": func(st *unix.Stat_t) { st.Mode = unix.S_IFCHR | 0o644 },
		"directory":        func(st *unix.Stat_t) { st.Mode = unix.S_IFDIR | 0o644 },
	} {
		st := regular()
		damage(&st)
		if state.SingleFile(7, st) {
			t.Errorf("accepted a wrong %s", name)
		}
	}
}

func TestOSSameDirectory(t *testing.T) {
	files := state.OSOwnedBy(uid())
	root := tempRoot(t)
	child, link := filepath.Join(root, "child"), filepath.Join(root, "link")
	must(t, os.Mkdir(child, 0o700))
	must(t, os.Symlink(child, link))
	for other, want := range map[string]bool{root: true, child: false, filepath.Join(root, "missing"): false} {
		got, err := files.SameDirectory(root, other)
		if err != nil || got != want {
			t.Errorf("SameDirectory(%s, %s) = %v, %v; want %v", root, other, got, err, want)
		}
	}
	for _, other := range []string{link, filepath.Join(link, "below")} {
		_, err := files.SameDirectory(root, other)
		wantIs(t, err, state.ErrUnsafe)
	}
}

func TestOSRefusesADataVolumeWithoutTheStateDirectory(t *testing.T) {
	root := tempRoot(t)
	fence := filepath.Join(root, "var")
	must(t, os.Mkdir(fence, 0o700))
	p := state.Paths{Fence: filepath.Join(fence, "fence.json"), Data: root, Status: filepath.Join(root, "status.json")}
	s := open(onlyMounted{state.OSOwnedBy(uid())}, p)
	wantIs(t, s.WithDelivery(t.Context(), func(context.Context) error { return nil }), state.ErrUnsafe)
}

type onlyMounted struct{ state.Files }

func (onlyMounted) Mounted(string) (bool, error) { return true, nil }

func TestLockFileReplacedWhileWaiting(t *testing.T) {
	files := state.OSOwnedBy(uid())
	setup := func(t *testing.T) (string, func() error) {
		t.Helper()
		dir := filepath.Join(tempRoot(t), "state")
		must(t, os.Mkdir(dir, 0o700))
		path := filepath.Join(dir, "fence.lock")
		old, err := files.Lock(t.Context(), path, time.Second)
		must(t, err)
		return path, old.Close
	}
	replace := func(t *testing.T, path string) func() error {
		t.Helper()
		must(t, os.WriteFile(path+".new", nil, 0o600))
		must(t, os.Rename(path+".new", path))
		current, err := files.Lock(t.Context(), path, time.Second)
		must(t, err)
		return current.Close
	}
	waiter := func(t *testing.T, path string, wait time.Duration) chan error {
		t.Helper()
		got := make(chan error, 1)
		go func() {
			lock, err := files.Lock(t.Context(), path, wait)
			if err == nil {
				err = lock.Close()
			}
			got <- err
		}()
		time.Sleep(100 * time.Millisecond)
		return got
	}
	t.Run("takes the new file", func(t *testing.T) {
		path, releaseOld := setup(t)
		got := waiter(t, path, 10*time.Second)
		releaseNew := replace(t, path)
		must(t, releaseOld())
		select {
		case err := <-got:
			t.Fatalf("took a lock beside the holder of the current file: %v", err)
		case <-time.After(300 * time.Millisecond):
		}
		must(t, releaseNew())
		must(t, <-got)
	})
	t.Run("polls the current file while the old one stays held", func(t *testing.T) {
		path, releaseOld := setup(t)
		got := waiter(t, path, 2*time.Second)
		must(t, os.WriteFile(path+".new", nil, 0o600))
		must(t, os.Rename(path+".new", path))
		must(t, <-got)
		must(t, releaseOld())
	})
	t.Run("takes the file of a replaced directory", func(t *testing.T) {
		path, releaseOld := setup(t)
		got := waiter(t, path, 10*time.Second)
		dir := filepath.Dir(path)
		must(t, os.Rename(dir, dir+".old"))
		must(t, os.Mkdir(dir, 0o700))
		current, err := files.Lock(t.Context(), path, time.Second)
		must(t, err)
		must(t, releaseOld())
		select {
		case err := <-got:
			t.Fatalf("took a lock beside the holder of the current file: %v", err)
		case <-time.After(300 * time.Millisecond):
		}
		must(t, current.Close())
		must(t, <-got)
	})
	t.Run("within the same wait", func(t *testing.T) {
		path, releaseOld := setup(t)
		got := waiter(t, path, 500*time.Millisecond)
		releaseNew := replace(t, path)
		must(t, releaseOld())
		wantCode(t, <-got, protocol.CodeBusy)
		must(t, releaseNew())
	})
}
