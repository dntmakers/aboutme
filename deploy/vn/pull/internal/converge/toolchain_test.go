package converge

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestToolchain_Build(t *testing.T) {
	root := t.TempDir()
	lock := filepath.Join(root, "lock")
	if err := os.WriteFile(lock, []byte("ansible-core==2.21.7\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var calls []Command
	var fail string
	tool := Toolchain{Root: filepath.Join(root, "ansible"), Home: root}
	hash := protocol.HashBytes([]byte("ansible-core==2.21.7\n"))
	dir := tool.Dir(hash)
	if base := filepath.Base(dir); len(base) != 64 || strings.Contains(base, ":") {
		t.Fatalf("directory name %q", base)
	}
	tool.Run = func(_ context.Context, c Command) ([]byte, error) {
		calls = append(calls, c)
		if _, err := os.Stat(filepath.Join(dir, completeName)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("complete mark exists during %s", c.Path)
		}
		if filepath.Base(c.Path) == fail {
			return nil, errors.New("exit status 1")
		}
		return nil, os.MkdirAll(dir, 0o755)
	}

	for _, broken := range []string{"python3", "pip", "sync"} {
		fail = broken
		if _, err := tool.Build(t.Context(), lock, "/wheels"); !errors.Is(err, ErrToolchain) {
			t.Fatalf("%s failed: error = %v", broken, err)
		}
		if err := tool.Ready(hash); !errors.Is(err, ErrToolchain) {
			t.Fatalf("%s failed: ready = %v", broken, err)
		}
	}

	fail, calls = "", nil
	stale := filepath.Join(dir, "stale")
	if err := os.WriteFile(stale, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := tool.Build(t.Context(), lock, "/wheels")
	if err != nil || got != dir {
		t.Fatalf("Build = %q, %v", got, err)
	}
	if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("incomplete directory was kept: %v", err)
	}
	if err := tool.Ready(hash); err != nil {
		t.Fatal(err)
	}
	want := []string{"install", "--no-index", "--find-links", "/wheels", "--require-hashes", "--only-binary", ":all:", "--no-cache-dir", "-r", lock}
	if i := slices.IndexFunc(calls, func(c Command) bool { return filepath.Base(c.Path) == "pip" }); i < 0 || !slices.Equal(calls[i].Args, want) {
		t.Errorf("calls = %+v", calls)
	}

	calls = nil
	if _, err := tool.Build(t.Context(), lock, "/wheels"); err != nil || len(calls) != 0 {
		t.Errorf("a complete directory ran %+v, %v", calls, err)
	}
}
