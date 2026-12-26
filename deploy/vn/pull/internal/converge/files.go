package converge

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/user"
	"strconv"
	"syscall"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func readState(path string) (FileState, error) {
	info, err := os.Lstat(path) //nolint:gosec // paths come from the signed manifest and the toolchain root
	if errors.Is(err, fs.ErrNotExist) {
		return FileState{}, nil
	}
	if err != nil {
		return FileState{}, err
	}
	sys, ok := info.Sys().(*syscall.Stat_t)
	if !info.Mode().IsRegular() || !ok {
		return FileState{}, fmt.Errorf("%s is not a regular file", path)
	}
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW, 0) //nolint:gosec // paths come from the signed manifest
	if err != nil {
		return FileState{}, err
	}
	data, err := io.ReadAll(io.LimitReader(file, fileLimit+1))
	if err = errors.Join(err, file.Close()); err != nil {
		return FileState{}, err
	}
	if len(data) > fileLimit {
		return FileState{}, fmt.Errorf("%s is too large", path)
	}
	return FileState{
		Exists: true, Content: protocol.HashBytes(data), Mode: info.Mode(), UID: sys.Uid, GID: sys.Gid,
		Inode: sys.Ino, ModifiedAt: info.ModTime().UnixNano(),
	}, nil
}

func OwnerNames(state FileState) (string, string, error) {
	owner, err := user.LookupId(strconv.FormatUint(uint64(state.UID), 10))
	if err != nil {
		return "", "", err
	}
	group, err := user.LookupGroupId(strconv.FormatUint(uint64(state.GID), 10))
	if err != nil {
		return "", "", err
	}
	return owner.Username, group.Name, nil
}
