package state

import (
	"context"
	"io"
	"io/fs"
	"time"
)

type Files interface {
	Read(path string, limit int64) ([]byte, error)
	Create(path string, mode fs.FileMode) (File, error)
	Rename(from, to string) error
	Remove(path string) error
	Mkdir(path string, mode fs.FileMode) error
	List(dir string) ([]string, error)
	SyncDir(dir string) error
	Mounted(path string) (bool, error)
	Lock(ctx context.Context, path string, wait time.Duration) (io.Closer, error)
}

type File interface {
	io.WriteCloser
	Sync() error
}
