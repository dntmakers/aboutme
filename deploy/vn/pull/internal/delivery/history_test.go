package delivery_test

import (
	"slices"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type settledHost struct {
	tag, floor protocol.Tag
	holds      contract
}

func TestHistories_NeverServeAReleaseThatTheDatabaseOutgrew(t *testing.T) {
	const last = protocol.Tag("v0.9.12")
	f := load(t)
	for _, tc := range []struct {
		name  string
		knows func(protocol.Tag) contract
	}{
		{"an earlier operation migrated", catalog(known{"v0.9.8", contract{1, 1}}, known{"v0.9.10", contract{2, 1}})},
		{"an earlier operation wrote documents", catalog(known{"v0.9.8", contract{1, 1}}, known{"v0.9.10", contract{1, 2}})},
		{"every second release changes both", catalog(
			known{"v0.9.8", contract{1, 1}}, known{"v0.9.10", contract{2, 2}}, known{"v0.9.12", contract{3, 3}},
		)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := host{tb: t, f: f, knows: tc.knows}
			first := f.installed.Release.Tag
			queue := []world{{s: f.idle(), truth: h.settled(first, h.knows(first))}}
			seen := map[settledHost]bool{}
			done := map[protocol.Outcome]int{}
			rollbacks := 0
			for len(queue) > 0 {
				w := queue[0]
				queue = queue[1:]
				installed := w.s.Expectation.Installed
				key := settledHost{installed.Release.Tag, installed.MinimumTag, w.truth.holds}
				if seen[key] {
					continue
				}
				seen[key] = true
				if !h.runs(w, installed.Release.Tag) {
					t.Fatalf("safe_release: %s is installed while the database holds %+v", installed.Release.Tag, w.truth.holds)
				}
				for _, e := range h.admissionEdges(w) {
					if e.next.j.Request.Release.Tag.Compare(last) > 0 {
						continue
					}
					end := h.finishOperation(e.next)
					if end.s.Owner != nil {
						continue
					}
					done[end.j.Outcome]++
					if end.j.Request.Mode == protocol.ModeRollback {
						rollbacks++
					}
					queue = append(queue, end)
				}
			}
			if rollbacks == 0 {
				t.Error("no rollback was ever accepted")
			}
			t.Logf("%d settled hosts, %d rollbacks, %v", len(seen), rollbacks, done)
		})
	}
}

func (h host) finishOperation(w world) world {
	order := []string{
		"write", "commit", "settle", "claim", "finish", "begin migrate with its effect", "begin",
		"release", "complete", "cleanup done", "cleanup running",
	}
	for {
		edges := h.edges(w)
		next := -1
		for _, prefix := range order {
			next = slices.IndexFunc(edges, func(e edge) bool { return hasPrefix(e.name, prefix) })
			if next >= 0 {
				break
			}
		}
		if next < 0 {
			return w
		}
		w = edges[next].next
	}
}
