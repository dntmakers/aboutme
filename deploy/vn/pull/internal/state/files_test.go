//go:build unix

package state_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

func uid() uint32 { return uint32(os.Getuid()) } //nolint:gosec // A user ID fits 32 bits.

func tempRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	must(t, os.Chmod(filepath.Dir(root), 0o755))
	must(t, os.Chmod(root, 0o755))
	return root
}

func TestContractRealFiles(t *testing.T) {
	statetest.Contract(t, func(t *testing.T) statetest.Subject {
		return statetest.Subject{
			Files:   state.OSOwnedBy(uid()),
			Root:    tempRoot(t),
			Symlink: func(path string) error { return os.Symlink(filepath.Dir(path)+"/private", path) },
			Link:    os.Link,
			Chmod:   os.Chmod,
		}
	})
}

func TestContractSimulatedFiles(t *testing.T) {
	statetest.Contract(t, func(*testing.T) statetest.Subject {
		disk := statetest.New(paths())
		return statetest.Subject{
			Files: disk,
			Root:  paths().Data,
			Symlink: func(path string) error {
				disk.Symlink(path)
				return nil
			},
			Link: func(old, path string) error {
				disk.Link(old, path)
				return nil
			},
			Chmod: func(path string, mode fs.FileMode) error {
				disk.Chmod(path, mode)
				return nil
			},
		}
	})
}

func TestOSRefusesAnotherOwner(t *testing.T) {
	root := tempRoot(t)
	path := filepath.Join(root, "a")
	must(t, os.WriteFile(path, []byte("x"), 0o644))
	must(t, os.Chmod(path, 0o644))
	_, err := state.OSOwnedBy(uid()+1).Read(path, 1)
	wantIs(t, err, state.ErrUnsafe)
	if uid() != 0 {
		_, err = state.OS().Read(path, 1)
		wantIs(t, err, state.ErrUnsafe)
	}
}

func TestOSCreateIgnoresUmask(t *testing.T) {
	root := tempRoot(t)
	file, err := state.OSOwnedBy(uid()).Create(filepath.Join(root, "a"), 0o644)
	must(t, err)
	must(t, file.Close())
	info, err := os.Stat(filepath.Join(root, "a"))
	must(t, err)
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("mode = %o", info.Mode().Perm())
	}
}

func TestOSMounted(t *testing.T) {
	files := state.OSOwnedBy(uid())
	for path, want := range map[string]bool{"/": true, tempRoot(t): false, "/no-such-directory": false} {
		got, err := files.Mounted(path)
		if err != nil || got != want {
			t.Errorf("Mounted(%s) = %v, %v; want %v", path, got, err, want)
		}
	}
}
