package statetest

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

type Subject struct {
	Files   state.Files
	Root    string
	Symlink func(path string) error
	Link    func(old, path string) error
	Chmod   func(path string, mode fs.FileMode) error
}

func Contract(t *testing.T, subject func(t *testing.T) Subject) {
	t.Helper()
	setup := func(t *testing.T) (Subject, string) {
		t.Helper()
		s := subject(t)
		dir := filepath.Join(s.Root, "private")
		check(t, s.Files.Mkdir(dir, 0o700))
		return s, dir
	}

	t.Run("write and read back", func(t *testing.T) {
		s, dir := setup(t)
		path := filepath.Join(dir, "a")
		write(t, s.Files, path+".tmp", "one", 0o600)
		check(t, s.Files.Rename(path+".tmp", path))
		check(t, s.Files.SyncDir(dir))
		write(t, s.Files, path+".tmp", "two", 0o600)
		check(t, s.Files.Rename(path+".tmp", path))
		got, err := s.Files.Read(path, 3)
		if err != nil || string(got) != "two" {
			t.Fatalf("Read = %q, %v", got, err)
		}
		names, err := s.Files.List(dir)
		if err != nil || !slices.Equal(names, []string{"a"}) {
			t.Fatalf("List = %v, %v", names, err)
		}
		check(t, s.Files.Remove(path))
		_, err = s.Files.Read(path, 3)
		want(t, err, fs.ErrNotExist)
		want(t, s.Files.Remove(path), fs.ErrNotExist)
		check(t, s.Files.Remove(dir))
	})

	t.Run("create makes a new file only", func(t *testing.T) {
		s, dir := setup(t)
		write(t, s.Files, filepath.Join(dir, "a"), "one", 0o600)
		_, err := s.Files.Create(filepath.Join(dir, "a"), 0o600)
		want(t, err, fs.ErrExist)
		want(t, s.Files.Mkdir(dir, 0o700), fs.ErrExist)
	})

	t.Run("mode follows the directory", func(t *testing.T) {
		s, dir := setup(t)
		_, err := s.Files.Create(filepath.Join(dir, "public"), 0o644)
		want(t, err, state.ErrUnsafe)
		_, err = s.Files.Create(filepath.Join(s.Root, "private-in-public"), 0o600)
		want(t, err, state.ErrUnsafe)
		write(t, s.Files, filepath.Join(s.Root, "public"), "one", 0o644)
		for _, mode := range []fs.FileMode{0o640, 0o660, 0o666, 0o700, 0o644} {
			path := filepath.Join(dir, "a")
			write(t, s.Files, path, "one", 0o600)
			check(t, s.Chmod(path, mode))
			_, err = s.Files.Read(path, 3)
			want(t, err, state.ErrUnsafe)
			check(t, s.Files.Remove(path))
		}
		check(t, s.Chmod(filepath.Join(s.Root, "public"), 0o600))
		_, err = s.Files.Read(filepath.Join(s.Root, "public"), 3)
		want(t, err, state.ErrUnsafe)
	})

	t.Run("writable directory", func(t *testing.T) {
		s, dir := setup(t)
		write(t, s.Files, filepath.Join(dir, "a"), "one", 0o600)
		check(t, s.Chmod(dir, 0o770))
		_, err := s.Files.Read(filepath.Join(dir, "a"), 3)
		want(t, err, state.ErrUnsafe)
		want(t, s.Files.SyncDir(dir), state.ErrUnsafe)
	})

	t.Run("size limit", func(t *testing.T) {
		s, dir := setup(t)
		write(t, s.Files, filepath.Join(dir, "a"), "four", 0o600)
		_, err := s.Files.Read(filepath.Join(dir, "a"), 3)
		want(t, err, protocol.ErrSize)
	})

	t.Run("links", func(t *testing.T) {
		s, dir := setup(t)
		path := filepath.Join(dir, "a")
		write(t, s.Files, path, "one", 0o600)
		check(t, s.Link(path, filepath.Join(dir, "hard")))
		_, err := s.Files.Read(path, 3)
		want(t, err, state.ErrUnsafe)
		check(t, s.Symlink(filepath.Join(dir, "soft")))
		_, err = s.Files.Read(filepath.Join(dir, "soft"), 3)
		want(t, err, state.ErrUnsafe)
		_, err = s.Files.Lock(t.Context(), filepath.Join(dir, "soft"), time.Millisecond)
		want(t, err, state.ErrUnsafe)
		check(t, s.Symlink(filepath.Join(s.Root, "linked")))
		_, err = s.Files.Read(filepath.Join(s.Root, "linked", "a"), 3)
		want(t, err, state.ErrUnsafe)
		_, err = s.Files.List(filepath.Join(s.Root, "linked"))
		want(t, err, state.ErrUnsafe)
	})

	t.Run("lock is exclusive and bounded", func(t *testing.T) {
		s, dir := setup(t)
		path := filepath.Join(dir, ".lock")
		first, err := s.Files.Lock(t.Context(), path, time.Second)
		check(t, err)
		_, err = s.Files.Lock(t.Context(), path, 50*time.Millisecond)
		var refusal delivery.Refusal
		if !errors.As(err, &refusal) || refusal.Code != protocol.CodeBusy {
			t.Fatalf("second Lock = %v, want busy", err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		_, err = s.Files.Lock(ctx, path, time.Minute)
		want(t, err, context.Canceled)
		check(t, first.Close())
		second, err := s.Files.Lock(t.Context(), path, time.Second)
		check(t, err)
		check(t, second.Close())
	})
}

func write(t *testing.T, files state.Files, path, data string, mode fs.FileMode) {
	t.Helper()
	f, err := files.Create(path, mode)
	check(t, err)
	_, err = f.Write([]byte(data))
	check(t, err)
	check(t, f.Sync())
	check(t, f.Close())
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func want(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want %v", err, target)
	}
}
