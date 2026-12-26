package converge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const (
	completeName = ".complete"
	lockName     = "requirements.lock"
	systemPython = "/usr/bin/python3"
)

type Toolchain struct {
	Root, Home string
	Run        Runner
}

func (t Toolchain) Dir(lock protocol.Hash) string {
	return filepath.Join(t.Root, strings.TrimPrefix(string(lock), "sha256:"))
}

func (t Toolchain) Ready(lock protocol.Hash) error {
	if err := lock.Validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrToolchain, err)
	}
	dir := t.Dir(lock)
	mark, err := readState(filepath.Join(dir, completeName))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrToolchain, err)
	}
	copied, err := readState(filepath.Join(dir, lockName))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrToolchain, err)
	}
	if !mark.Exists || copied.Content != lock {
		return ErrToolchain
	}
	return nil
}

func (t Toolchain) Build(ctx context.Context, lockPath, wheels string) (string, error) {
	raw, err := os.ReadFile(lockPath) //nolint:gosec // the caller names the lock of the control package
	if err != nil {
		return "", fmt.Errorf("%w: read lock: %w", ErrToolchain, err)
	}
	hash := protocol.HashBytes(raw)
	dir := t.Dir(hash)
	if t.Ready(hash) == nil {
		return dir, nil
	}
	if err := t.build(ctx, dir, lockPath, wheels, raw); err != nil {
		return "", fmt.Errorf("%w: %w", ErrToolchain, err)
	}
	return dir, nil
}

func (t Toolchain) build(ctx context.Context, dir, lockPath, wheels string, lock []byte) error {
	if err := os.RemoveAll(dir); err != nil { //nolint:gosec // the directory name is a checked hash
		return err
	}
	if err := os.MkdirAll(t.Root, 0o755); err != nil { //nolint:gosec // the toolchain holds public packages
		return err
	}
	env := append(baseEnvironment(t.Home), "PIP_CONFIG_FILE=/dev/null", "PIP_DISABLE_PIP_VERSION_CHECK=1")
	for _, command := range []Command{
		{Path: systemPython, Args: []string{"-m", "venv", dir}, Env: env},
		{Path: filepath.Join(dir, "bin", "pip"), Args: []string{
			"install", "--no-index", "--find-links", wheels, "--require-hashes",
			"--only-binary", ":all:", "--no-cache-dir", "-r", lockPath,
		}, Env: env},
	} {
		if _, err := t.Run(ctx, command); err != nil {
			return err
		}
	}
	if err := writeSynced(filepath.Join(dir, lockName), lock); err != nil {
		return err
	}
	if _, err := t.Run(ctx, Command{Path: "/usr/bin/sync", Args: []string{"-f", dir}, Env: env}); err != nil {
		return err
	}
	if err := writeSynced(filepath.Join(dir, completeName), nil); err != nil {
		return err
	}
	return errors.Join(syncDir(dir), syncDir(t.Root))
}

func writeSynced(path string, data []byte) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) //nolint:gosec // public content
	if err != nil {
		return err
	}
	_, err = file.Write(data)
	return errors.Join(err, file.Sync(), file.Close())
}

func syncDir(path string) error {
	dir, err := os.OpenFile(path, os.O_RDONLY, fs.ModeDir) //nolint:gosec // a directory this package made
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}
