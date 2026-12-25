package statetest

import (
	"maps"
	"slices"
)

const maxSubsets = 8

func (d *Disk) FailAt(n int) { d.arm(n, 0) }

func (d *Disk) CutAt(n int) { d.arm(0, n) }

func (d *Disk) Calls() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.calls
}

func (d *Disk) arm(failAt, cutAt int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls, d.failAt, d.cutAt, d.off = 0, failAt, cutAt, false
}

func (d *Disk) step() error {
	d.calls++
	if d.cutAt > 0 && d.calls >= d.cutAt {
		d.off = true
	}
	if d.off {
		return ErrPowerCut
	}
	if d.calls == d.failAt {
		return ErrInjected
	}
	return nil
}

type tear int

const (
	tearEmpty tear = iota
	tearHalf
	tearWhole
)

type pendingChange struct {
	dir   *node
	index int
}

func (d *Disk) Crashes() []*Disk {
	d.mu.Lock()
	defer d.mu.Unlock()
	var pending []pendingChange
	collect(d.root, map[*node]bool{}, &pending)
	var out []*Disk
	for _, lost := range losses(len(pending)) {
		kept := map[pendingChange]bool{}
		for i, p := range pending {
			kept[p] = !lost[i]
		}
		for _, t := range []tear{tearEmpty, tearHalf, tearWhole} {
			survivor := &Disk{
				mounts: maps.Clone(d.mounts),
				apart:  maps.Clone(d.apart),
				locks:  map[string]chan struct{}{},
				held:   map[string]bool{},
			}
			survivor.root = survive(d.root, kept, t, map[*node]*node{})
			out = append(out, survivor)
		}
	}
	return out
}

func collect(n *node, seen map[*node]bool, out *[]pendingChange) {
	if n == nil || !n.dir || seen[n] {
		return
	}
	seen[n] = true
	for i, c := range n.pending {
		*out = append(*out, pendingChange{n, i})
		for _, name := range slices.Sorted(maps.Keys(c)) {
			collect(c[name], seen, out)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(n.durable)) {
		collect(n.durable[name], seen, out)
	}
}

func losses(n int) []map[int]bool {
	var out []map[int]bool
	if n <= maxSubsets {
		for mask := range 1 << n {
			lost := map[int]bool{}
			for i := range n {
				lost[i] = mask&(1<<i) != 0
			}
			out = append(out, lost)
		}
		return out
	}
	for first := range n + 1 {
		lost := map[int]bool{}
		for i := first; i < n; i++ {
			lost[i] = true
		}
		out = append(out, lost)
	}
	for i := range n {
		out = append(out, map[int]bool{i: true})
	}
	return out
}

func survive(n *node, kept map[pendingChange]bool, t tear, done map[*node]*node) *node {
	if c, ok := done[n]; ok {
		return c
	}
	c := &node{dir: n.dir, symlink: n.symlink, mode: n.mode, uid: n.uid}
	done[n] = c
	if n.dir {
		entries := maps.Clone(n.durable)
		for i, change := range n.pending {
			if kept[pendingChange{n, i}] {
				applyTo(entries, change)
			}
		}
		c.entries = map[string]*node{}
		for name, child := range entries {
			survivor := survive(child, kept, t, done)
			survivor.links++
			c.entries[name] = survivor
		}
		c.durable = maps.Clone(c.entries)
		return c
	}
	content := n.synced
	if !slices.Equal(n.data, n.synced) {
		switch t {
		case tearHalf:
			content = n.data[:len(n.data)/2]
		case tearWhole:
			content = n.data
		}
	}
	c.data, c.synced = slices.Clone(content), slices.Clone(content)
	return c
}
