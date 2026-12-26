//go:build unix

package state

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const lockRetry = 20 * time.Millisecond

type osFiles struct{ uid uint32 }

func OS() Files { return osFiles{uid: 0} }

func (o osFiles) Read(path string, limit int64) (data []byte, err error) {
	dir, base, private, err := o.parent(path)
	if err != nil {
		return nil, err
	}
	defer closeInto(&err, dir)
	f, st, err := openAt(dir, base, path, unix.O_RDONLY|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer closeInto(&err, f)
	perm := modeBits(st) & 0o7777
	allowed := perm == 0o644
	if private {
		allowed = perm == 0o600 || perm == 0o400
	}
	if !o.singleFile(st) || !allowed {
		return nil, unsafePath(path, "type, owner, mode or link count")
	}
	if st.Size > limit {
		return nil, fmt.Errorf("%s: %w", path, protocol.ErrSize)
	}
	data, err = io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s: %w", path, protocol.ErrSize)
	}
	return data, nil
}

func (o osFiles) Create(path string, mode fs.FileMode) (_ File, err error) {
	dir, base, private, err := o.parent(path)
	if err != nil {
		return nil, err
	}
	defer closeInto(&err, dir)
	if private && mode != 0o600 && mode != 0o400 || !private && mode != 0o644 {
		return nil, unsafePath(path, "mode does not match its directory")
	}
	fd, err := unix.Openat(fdOf(dir), base, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, uint32(mode))
	if err != nil {
		return nil, pathError("create", path, err)
	}
	f := os.NewFile(uintptr(fd), path)
	// The process umask narrows the mode that open applies (POSIX open).
	if err := f.Chmod(mode); err != nil {
		return nil, errors.Join(err, f.Close())
	}
	return f, nil
}

func (o osFiles) Rename(from, to string) (err error) {
	if filepath.Dir(from) != filepath.Dir(to) {
		return unsafePath(to, "rename across directories")
	}
	dir, base, _, err := o.parent(from)
	if err != nil {
		return err
	}
	defer closeInto(&err, dir)
	if err := unix.Renameat(fdOf(dir), base, fdOf(dir), filepath.Base(to)); err != nil {
		return pathError("rename", to, err)
	}
	return nil
}

func (o osFiles) Remove(path string) (err error) {
	dir, base, _, err := o.parent(path)
	if err != nil {
		return err
	}
	defer closeInto(&err, dir)
	var st unix.Stat_t
	if err := unix.Fstatat(fdOf(dir), base, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
		return pathError("remove", path, err)
	}
	flags := 0
	if modeBits(st)&unix.S_IFMT == unix.S_IFDIR {
		flags = unix.AT_REMOVEDIR
	}
	if err := unix.Unlinkat(fdOf(dir), base, flags); err != nil {
		return pathError("remove", path, err)
	}
	return nil
}

func (o osFiles) Mkdir(path string, mode fs.FileMode) (err error) {
	dir, base, _, err := o.parent(path)
	if err != nil {
		return err
	}
	defer closeInto(&err, dir)
	if err = unix.Mkdirat(fdOf(dir), base, uint32(mode.Perm())); err != nil {
		return pathError("mkdir", path, err)
	}
	f, _, err := openAt(dir, base, path, unix.O_RDONLY|unix.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	defer closeInto(&err, f)
	return f.Chmod(mode.Perm())
}

func (o osFiles) List(dir string) (names []string, err error) {
	f, _, err := o.directory(dir)
	if err != nil {
		return nil, err
	}
	defer closeInto(&err, f)
	names, err = f.Readdirnames(-1)
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	return names, nil
}

func (o osFiles) SyncDir(dir string) (err error) {
	f, _, err := o.directory(dir)
	if err != nil {
		return err
	}
	defer closeInto(&err, f)
	return f.Sync()
}

func (o osFiles) Mounted(path string) (bool, error) { return mounted(path) }

func (o osFiles) SameDirectory(a, b string) (bool, error) {
	first, err := o.identity(a)
	if err == nil {
		var second unix.Stat_t
		if second, err = o.identity(b); err == nil {
			return first.Dev == second.Dev && first.Ino == second.Ino, nil
		}
	}
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return false, err
}

func (o osFiles) identity(path string) (st unix.Stat_t, err error) {
	dir, _, err := o.directory(path)
	if err != nil {
		return st, err
	}
	defer closeInto(&err, dir)
	if err := unix.Fstat(fdOf(dir), &st); err != nil {
		return st, pathError("stat", path, err)
	}
	return st, nil
}

func (o osFiles) Lock(ctx context.Context, path string, wait time.Duration) (io.Closer, error) {
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	for {
		f, st, err := o.openLockFile(path)
		if err != nil {
			return nil, err
		}
		err = unix.Flock(fdOf(f), unix.LOCK_EX|unix.LOCK_NB)
		switch {
		case err == nil:
			current, statErr := o.stillNamed(path, st)
			if statErr != nil {
				return nil, errors.Join(statErr, f.Close())
			}
			if current {
				return f, nil
			}
		case !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EINTR):
			return nil, errors.Join(pathError("lock", path, err), f.Close())
		}
		if err = f.Close(); err != nil {
			return nil, pathError("lock", path, err)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline.C:
			return nil, delivery.Refusal{Code: protocol.CodeBusy}
		case <-time.After(lockRetry):
		}
	}
}

func (o osFiles) openLockFile(path string) (_ *os.File, st unix.Stat_t, err error) {
	dir, base, private, err := o.parent(path)
	if err != nil {
		return nil, st, err
	}
	defer closeInto(&err, dir)
	f, st, err := openLock(dir, base, path)
	if err != nil {
		return nil, st, err
	}
	perm := modeBits(st) & 0o7777
	if !o.singleFile(st) || perm != 0o600 && (private || perm != 0o644) {
		return nil, st, errors.Join(unsafePath(path, "lock type, owner, mode or link count"), f.Close())
	}
	return f, st, nil
}

func (o osFiles) stillNamed(path string, held unix.Stat_t) (_ bool, err error) {
	dir, base, _, err := o.parent(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer closeInto(&err, dir)
	var named unix.Stat_t
	err = unix.Fstatat(fdOf(dir), base, &named, unix.AT_SYMLINK_NOFOLLOW)
	if errors.Is(err, unix.ENOENT) {
		return false, nil
	}
	if err != nil {
		return false, pathError("lock", path, err)
	}
	return named.Dev == held.Dev && named.Ino == held.Ino, nil
}

func openLock(dir *os.File, base, path string) (f *os.File, st unix.Stat_t, err error) {
	// Darwin can answer ENOENT when two callers create one file at once.
	for range 100 {
		f, st, err = openAt(dir, base, path, unix.O_RDWR|unix.O_CREAT|unix.O_NONBLOCK, 0o600)
		if !errors.Is(err, fs.ErrNotExist) {
			break
		}
	}
	return f, st, err
}

func (o osFiles) singleFile(st unix.Stat_t) bool {
	return modeBits(st)&unix.S_IFMT == unix.S_IFREG && st.Uid == o.uid && st.Nlink == 1
}

func (o osFiles) parent(path string) (*os.File, string, bool, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return nil, "", false, unsafePath(path, "path is not clean and absolute")
	}
	dir, private, err := o.directory(filepath.Dir(path))
	if err != nil {
		return nil, "", false, err
	}
	return dir, filepath.Base(path), private, nil
}

func (o osFiles) directory(path string) (*os.File, bool, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, false, unsafePath(path, "path is not clean and absolute")
	}
	fd, err := unix.Open("/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, false, pathError("open", "/", err)
	}
	current := os.NewFile(uintptr(fd), "/")
	walked := "/"
	for _, name := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if name == "" {
			continue
		}
		walked = filepath.Join(walked, name)
		next, _, err := openAt(current, name, walked, unix.O_RDONLY|unix.O_DIRECTORY, 0)
		if closeErr := current.Close(); closeErr != nil && err == nil {
			err = errors.Join(closeErr, next.Close())
		}
		if err != nil {
			return nil, false, err
		}
		current = next
		var st unix.Stat_t
		if err := unix.Fstat(fdOf(current), &st); err != nil {
			return nil, false, errors.Join(pathError("stat", walked, err), current.Close())
		}
		writable := modeBits(st)&0o022 != 0 && modeBits(st)&unix.S_ISVTX == 0
		last := walked == path
		if st.Uid != o.uid && (last || st.Uid != 0) || writable || last && modeBits(st)&0o022 != 0 {
			return nil, false, errors.Join(unsafePath(walked, "directory owner or mode"), current.Close())
		}
		if last {
			return current, modeBits(st)&0o077 == 0, nil
		}
	}
	return current, false, nil
}

func openAt(dir *os.File, name, path string, flags int, mode uint32) (*os.File, unix.Stat_t, error) {
	var st unix.Stat_t
	fd, err := unix.Openat(fdOf(dir), name, flags|unix.O_NOFOLLOW|unix.O_CLOEXEC, mode)
	if err != nil {
		if errors.Is(err, unix.ELOOP) || errors.Is(err, unix.ENOTDIR) || errors.Is(err, unix.EISDIR) {
			return nil, st, unsafePath(path, "link or wrong file type")
		}
		return nil, st, pathError("open", path, err)
	}
	f := os.NewFile(uintptr(fd), path)
	if err := unix.Fstat(fd, &st); err != nil {
		return nil, st, errors.Join(pathError("stat", path, err), f.Close())
	}
	return f, st, nil
}

func modeBits(st unix.Stat_t) uint32 {
	return uint32(st.Mode) //nolint:unconvert // Mode has 16 bits on Darwin and 32 on Linux.
}

func fdOf(f *os.File) int { return int(f.Fd()) } //nolint:gosec // A file descriptor fits an int.

func closeInto(err *error, c io.Closer) {
	if closeErr := c.Close(); closeErr != nil && *err == nil {
		*err = closeErr
	}
}

func pathError(op, path string, err error) error {
	return &fs.PathError{Op: op, Path: path, Err: err}
}

func unsafePath(path, why string) error {
	return fmt.Errorf("%w: %s: %s", ErrUnsafe, path, why)
}
