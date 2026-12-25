package statetest

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

var (
	ErrInjected = errors.New("statetest: injected failure")
	ErrPowerCut = errors.New("statetest: power is off")
)

type node struct {
	dir     bool
	symlink bool
	mode    fs.FileMode
	uid     int
	links   int
	data    []byte
	synced  []byte
	lost    bool
	entries map[string]*node
	durable map[string]*node
	pending []change
}

type change map[string]*node

type Disk struct {
	mu     sync.Mutex
	root   *node
	mounts map[string]bool
	locks  map[string]chan struct{}
	held   map[string]bool
	calls  int
	failAt int
	cutAt  int
	off    bool
}

func New(paths state.Paths) *Disk {
	d := &Disk{root: newDir(0o755), mounts: map[string]bool{}, locks: map[string]chan struct{}{}, held: map[string]bool{}}
	d.mkdirAll(filepath.Dir(paths.Fence), 0o755)
	d.mkdirAll(filepath.Dir(paths.Status), 0o755)
	d.mkdirAll(paths.Data, 0o755)
	d.mkdirAll(filepath.Join(paths.Data, "host-operations"), 0o700)
	d.mkdirAll(paths.Run, 0o700)
	d.mounts[paths.Data] = true
	d.mounts[filepath.Dir(paths.Fence)] = true
	d.bind(filepath.Dir(paths.Fence), filepath.Join(paths.Data, "aboutme"))
	return d
}

func newDir(mode fs.FileMode) *node {
	return &node{dir: true, mode: mode, links: 1, entries: map[string]*node{}, durable: map[string]*node{}}
}

func (d *Disk) mkdirAll(path string, mode fs.FileMode) {
	current := d.root
	names := split(path)
	for i, name := range names {
		next, ok := current.entries[name]
		if !ok {
			perm := fs.FileMode(0o755)
			if i == len(names)-1 {
				perm = mode
			}
			next = newDir(perm)
			current.entries[name] = next
			current.durable[name] = next
		}
		current = next
	}
}

func (d *Disk) bind(source, target string) {
	if source == target {
		return
	}
	n, parent := d.must(source), d.must(filepath.Dir(target))
	parent.entries[filepath.Base(target)] = n
	parent.durable[filepath.Base(target)] = n
}

func (d *Disk) Put(path string, data []byte, mode fs.FileMode) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.mkdirAll(filepath.Dir(path), dirMode(mode))
	parent := d.must(filepath.Dir(path))
	n := &node{mode: mode, links: 1, data: slices.Clone(data), synced: slices.Clone(data)}
	parent.entries[filepath.Base(path)] = n
	parent.durable[filepath.Base(path)] = n
}

func dirMode(fileMode fs.FileMode) fs.FileMode {
	if fileMode == 0o644 {
		return 0o755
	}
	return 0o700
}

func (d *Disk) Get(path string) ([]byte, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := d.find(path)
	if n == nil || n.dir {
		return nil, false
	}
	return slices.Clone(n.data), true
}

func (d *Disk) Chmod(path string, mode fs.FileMode) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.must(path).mode = mode
}

func (d *Disk) Chown(path string, uid int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.must(path).uid = uid
}

func (d *Disk) Symlink(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := &node{symlink: true, mode: 0o777, links: 1}
	d.must(filepath.Dir(path)).entries[filepath.Base(path)] = n
}

func (d *Disk) Link(old, path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := d.must(old)
	n.links++
	d.must(filepath.Dir(path)).entries[filepath.Base(path)] = n
}

func (d *Disk) Mount(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.mounts[path] = true
}

func (d *Disk) Unmount(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.mounts, path)
}

func (d *Disk) Unbind(path string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	parent := d.must(filepath.Dir(path))
	n := newDir(0o755)
	parent.entries[filepath.Base(path)] = n
	parent.durable[filepath.Base(path)] = n
}

func (d *Disk) SameDirectory(a, b string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := d.find(a)
	return n != nil && n == d.find(b), d.step()
}

func (d *Disk) Snapshot() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out strings.Builder
	var walk func(path string, n *node)
	walk = func(path string, n *node) {
		fmt.Fprintf(&out, "%s %o %d %d %q\n", path, n.mode, n.uid, n.links, n.data)
		for _, name := range slices.Sorted(maps.Keys(n.entries)) {
			walk(path+"/"+name, n.entries[name])
		}
	}
	walk("", d.root)
	return out.String()
}

func (d *Disk) Hold(path string) (release func()) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.held[path] = true
	return func() {
		d.mu.Lock()
		defer d.mu.Unlock()
		delete(d.held, path)
	}
}

func (d *Disk) Read(path string, limit int64) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return nil, err
	}
	parent, n, err := d.lookup(path)
	if err != nil {
		return nil, err
	}
	if n == nil {
		return nil, notExist("read", path)
	}
	allowed := n.mode == 0o644
	if private(parent) {
		allowed = n.mode == 0o600 || n.mode == 0o400
	}
	if n.dir || n.symlink || n.uid != 0 || n.links != 1 || !allowed {
		return nil, unsafePath(path)
	}
	if int64(len(n.data)) > limit {
		return nil, fmt.Errorf("%s: %w", path, protocol.ErrSize)
	}
	return append([]byte{}, n.data...), nil
}

type file struct {
	disk   *Disk
	node   *node
	closed bool
}

func (d *Disk) Create(path string, mode fs.FileMode) (state.File, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return nil, err
	}
	parent, existing, err := d.lookup(path)
	if err != nil {
		return nil, err
	}
	if private(parent) && mode != 0o600 && mode != 0o400 || !private(parent) && mode != 0o644 {
		return nil, unsafePath(path)
	}
	if existing != nil {
		return nil, &fs.PathError{Op: "create", Path: path, Err: fs.ErrExist}
	}
	n := &node{mode: mode, links: 1}
	parent.apply(change{filepath.Base(path): n})
	return &file{disk: d, node: n}, nil
}

func (f *file) Write(p []byte) (int, error) {
	f.disk.mu.Lock()
	defer f.disk.mu.Unlock()
	if f.closed {
		return 0, fs.ErrClosed
	}
	if err := f.disk.step(); err != nil {
		if errors.Is(err, ErrInjected) {
			f.node.data = append(f.node.data, p[:len(p)/2]...)
			return len(p) / 2, err
		}
		return 0, err
	}
	f.node.data = append(f.node.data, p...)
	return len(p), nil
}

func (f *file) Sync() error {
	f.disk.mu.Lock()
	defer f.disk.mu.Unlock()
	if f.closed {
		return fs.ErrClosed
	}
	if err := f.disk.step(); err != nil {
		// Linux drops the dirty pages of a failed fsync, and a later one succeeds (fsync(2)).
		f.node.lost = f.node.lost || errors.Is(err, ErrInjected)
		return err
	}
	if f.node.lost {
		return nil
	}
	f.node.synced = slices.Clone(f.node.data)
	return nil
}

func (f *file) Close() error {
	f.disk.mu.Lock()
	defer f.disk.mu.Unlock()
	if f.closed {
		return fs.ErrClosed
	}
	f.closed = true
	return f.disk.step()
}

func (d *Disk) Rename(from, to string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return err
	}
	if filepath.Dir(from) != filepath.Dir(to) {
		return unsafePath(to)
	}
	parent, n, err := d.lookup(from)
	if err != nil {
		return err
	}
	if n == nil {
		return notExist("rename", from)
	}
	if target := parent.entries[filepath.Base(to)]; target != nil && target.dir {
		return &fs.PathError{Op: "rename", Path: to, Err: fs.ErrExist}
	}
	parent.apply(change{filepath.Base(from): nil, filepath.Base(to): n})
	return nil
}

func (d *Disk) Remove(path string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return err
	}
	parent, n, err := d.lookup(path)
	if err != nil {
		return err
	}
	if n == nil {
		return notExist("remove", path)
	}
	if n.dir && len(n.entries) > 0 {
		return &fs.PathError{Op: "remove", Path: path, Err: errors.New("directory not empty")}
	}
	if !n.dir {
		n.links--
	}
	parent.apply(change{filepath.Base(path): nil})
	return nil
}

func (d *Disk) Mkdir(path string, mode fs.FileMode) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return err
	}
	parent, n, err := d.lookup(path)
	if err != nil {
		return err
	}
	if n != nil {
		return &fs.PathError{Op: "mkdir", Path: path, Err: fs.ErrExist}
	}
	parent.apply(change{filepath.Base(path): newDir(mode)})
	return nil
}

func (d *Disk) List(dir string) ([]string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return nil, err
	}
	n, err := d.directory(dir)
	if err != nil {
		return nil, err
	}
	return slices.Sorted(maps.Keys(n.entries)), nil
}

func (d *Disk) SyncDir(dir string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return err
	}
	n, err := d.directory(dir)
	if err != nil {
		return err
	}
	n.durable = maps.Clone(n.entries)
	n.pending = nil
	return nil
}

func (d *Disk) Mounted(path string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return false, err
	}
	return d.mounts[path], nil
}

type lock struct {
	once sync.Once
	ch   chan struct{}
}

func (l *lock) Close() error {
	l.once.Do(func() { <-l.ch })
	return nil
}

func (d *Disk) Lock(ctx context.Context, path string, wait time.Duration) (io.Closer, error) {
	ch, err := d.lockFile(path)
	if err != nil {
		return nil, err
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case ch <- struct{}{}:
		return &lock{ch: ch}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		return nil, delivery.Refusal{Code: protocol.CodeBusy}
	}
}

func (d *Disk) lockFile(path string) (chan struct{}, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if err := d.step(); err != nil {
		return nil, err
	}
	parent, n, err := d.lookup(path)
	if err != nil {
		return nil, err
	}
	if n == nil {
		parent.apply(change{filepath.Base(path): {mode: 0o600, links: 1}})
	} else if n.dir || n.symlink || n.uid != 0 || n.links != 1 || n.mode != 0o600 && (private(parent) || n.mode != 0o644) {
		return nil, unsafePath(path)
	}
	if d.held[path] {
		return nil, delivery.Refusal{Code: protocol.CodeBusy}
	}
	if d.locks[path] == nil {
		d.locks[path] = make(chan struct{}, 1)
	}
	return d.locks[path], nil
}

func (n *node) apply(c change) {
	applyTo(n.entries, c)
	n.pending = append(n.pending, c)
}

func applyTo(entries map[string]*node, c change) {
	for name, target := range c {
		if target == nil {
			delete(entries, name)
		} else {
			entries[name] = target
		}
	}
}

func (d *Disk) directory(path string) (*node, error) {
	current := d.root
	for _, name := range split(path) {
		next, ok := current.entries[name]
		if !ok {
			return nil, notExist("open", path)
		}
		if !next.dir || next.uid != 0 || next.mode&0o022 != 0 {
			return nil, unsafePath(path)
		}
		current = next
	}
	return current, nil
}

func (d *Disk) lookup(path string) (parent, n *node, err error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return nil, nil, unsafePath(path)
	}
	parent, err = d.directory(filepath.Dir(path))
	if err != nil {
		return nil, nil, err
	}
	return parent, parent.entries[filepath.Base(path)], nil
}

func (d *Disk) find(path string) *node {
	current := d.root
	for _, name := range split(path) {
		if current == nil {
			return nil
		}
		current = current.entries[name]
	}
	return current
}

func (d *Disk) must(path string) *node {
	n := d.find(path)
	if n == nil {
		panic("statetest: no such path " + path)
	}
	return n
}

func split(path string) []string {
	return strings.FieldsFunc(path, func(r rune) bool { return r == '/' })
}

func private(dir *node) bool { return dir.mode&0o077 == 0 }

func notExist(op, path string) error {
	return &fs.PathError{Op: op, Path: path, Err: fs.ErrNotExist}
}

func unsafePath(path string) error {
	return fmt.Errorf("%w: %s", state.ErrUnsafe, path)
}
