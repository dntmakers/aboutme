//go:build unix && !linux

package state

import (
	"errors"
	"io/fs"
	"path/filepath"

	"golang.org/x/sys/unix"
)

func mounted(path string) (bool, error) {
	var st, parent unix.Stat_t
	if err := unix.Lstat(path, &st); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, pathError("stat", path, err)
	}
	if path == "/" {
		return true, nil
	}
	if err := unix.Lstat(filepath.Dir(path), &parent); err != nil {
		return false, pathError("stat", filepath.Dir(path), err)
	}
	return st.Dev != parent.Dev, nil
}
