package delivery_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type shape [16]byte

func classOf(j journal, release *protocol.Release) byte {
	if release == nil {
		return 0
	}
	previous, target := j.Previous.Release.Tag, j.Request.Release.Tag
	return byte(1 + 3*(1+release.Tag.Compare(previous)) + 1 + release.Tag.Compare(target))
}

func among(tag, wanted, previous protocol.Tag) int {
	switch tag {
	case "":
		return 0
	case wanted:
		return 1
	case previous:
		return 2
	default:
		return 3
	}
}

func shapeOf(w world) shape {
	j := *w.j
	installed := w.s.Expectation.Installed
	failed := j.Phase == protocol.PhaseFailed || j.Phase == protocol.PhaseComplete
	out := shape{
		byte(slices.Index(protocol.Phases(), j.Phase)),
		byte(slices.Index(protocol.Cleanups(), j.Cleanup)),
		byte(flags(j.Executor != nil, j.MaintenanceFailed, w.s.Owner != nil, w.s.Completion != nil,
			w.s.ConfigChange != nil, installed.ConfigRevision != j.Previous.ConfigRevision)),
		byte(flags(installed.MinimumTag != j.Previous.MinimumTag, w.truth.moved != "", w.truth.ran != "", w.truth.edge)),
		classOf(j, j.HighWater),
	}
	for i, intent := range intents() {
		out[5] |= byte(flags(intent.of(j)) << i)
	}
	if last := j.ProposedInstalled; last != nil {
		out[6] = classOf(j, &last.Release)
		if j.HighWater != nil {
			out[6] += 10 * byte(2+last.Release.Tag.Compare(j.HighWater.Tag))
		}
	}
	previous := j.Previous.Release.Tag
	if failed {
		out[7] = byte(among(w.truth.units, "", previous) + 4*among(w.truth.serving, "", previous))
		return out
	}
	target := host{}.wantedTag(j)
	out[7] = byte(among(w.truth.units, target, previous) + 4*among(w.truth.serving, target, previous))
	out[8] = byte(len(j.Proofs))
	if j.PendingStep != nil {
		out[9] = byte(1 + slices.Index(protocol.Steps(), *j.PendingStep))
	}
	if r := j.Recovery; r != nil {
		planned := r.ProposedInstalled != nil && r.ProposedInstalled.ConfigRevision != installed.ConfigRevision
		out[10] = byte(1 + slices.Index(protocol.RecoveryActions(), r.Action) + flags(false, false, r.Migrate, target == previous, planned))
	}
	out[11] = byte(flags(w.truth.dispatched[attemptOf(j)]))
	for i, step := range []protocol.Step{
		protocol.StepQuiesce, protocol.StepRender, protocol.StepMigrate, protocol.StepStart, protocol.StepStartTimers,
	} {
		out[12] |= byte(flags(slices.Contains(j.FinishedSteps, step)) << i)
	}
	return out
}

func flags(set ...bool) int {
	out := 0
	for i, on := range set {
		if on {
			out |= 1 << i
		}
	}
	return out
}

func TestEveryReachableState_LeadsToAReleasedOwner(t *testing.T) {
	f := load(t)
	for _, tc := range []struct {
		name          string
		mode          protocol.Mode
		sameDocuments bool
	}{
		{"deploy", protocol.ModeDeploy, false},
		{"deploy with the same documents", protocol.ModeDeploy, true},
		{"rollback", protocol.ModeRollback, false},
		{"activate", protocol.ModeActivate, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := host{tb: t, f: f, sameDocuments: tc.sameDocuments}
			s, j := f.owned(t, tc.mode)
			explore(t, h, world{s: s, j: &j, truth: untouched(j)})
		})
	}
}

func explore(t *testing.T, h host, first world) {
	t.Helper()
	ids := map[shape]int{shapeOf(first): 0}
	before := [][]int{nil}
	outcomes := map[protocol.Outcome]bool{}
	var ends []int
	queue := []world{first}
	for from := 0; len(queue) > 0; from++ {
		w := queue[0]
		queue[0] = world{}
		queue = queue[1:]
		if from%1024 == 0 {
			clone(t, w.s)
			clone(t, *w.j)
			h.twoVerbs(w)
		}
		edges := h.edges(w)
		if len(edges) == 0 {
			if w.j.Phase != protocol.PhaseComplete || w.s.Owner != nil {
				t.Fatalf("exit: no accepted way forward from %s", describe(w))
			}
			ends = append(ends, from)
			outcomes[w.j.Outcome] = true
		}
		for _, e := range edges {
			if fault := broken(w, e.next); fault != "" {
				t.Fatalf("%s during %q from %s", fault, e.name, describe(w))
			}
			key := shapeOf(e.next)
			to, seen := ids[key]
			if !seen {
				to = len(before)
				ids[key] = to
				before = append(before, nil)
				queue = append(queue, e.next)
			}
			before[to] = append(before[to], from)
		}
	}
	if stuck := len(before) - countLeadingTo(before, ends); stuck != 0 {
		t.Errorf("exit: ownership can never end from %d states", stuck)
	}
	if len(outcomes) != len(protocol.TerminalOutcomes()) {
		t.Errorf("outcomes reached = %v", outcomes)
	}
	t.Logf("%d reachable states", len(before))
}

func countLeadingTo(before [][]int, ends []int) int {
	ends = slices.Clone(ends)
	leads := make([]bool, len(before))
	for _, end := range ends {
		leads[end] = true
	}
	for i := 0; i < len(ends); i++ {
		for _, from := range before[ends[i]] {
			if !leads[from] {
				leads[from] = true
				ends = append(ends, from)
			}
		}
	}
	return len(ends)
}

func describe(w world) string {
	j := w.j
	return fmt.Sprintf(
		"phase %s, cleanup %s, step %v, recovery %+v, %d proofs, change %v, truth %+v",
		j.Phase, j.Cleanup, j.PendingStep, j.Recovery, len(j.Proofs), w.s.ConfigChange, w.truth,
	)
}

func TestRandomWalks_KeepTheInvariants(t *testing.T) {
	t.Parallel()
	const (
		walks = 8
		steps = 1500
	)
	f := load(t)
	var admissions, releases int
	for seed := range uint64(walks) {
		random := rand.New(rand.NewPCG(seed, 20261225))
		h := host{tb: t, f: f, sameDocuments: seed%2 == 0}
		w := world{s: f.idle()}
		was := hash(t, w.s.Expectation)
		used := map[protocol.Hash]bool{was: true}
		for n := range steps {
			edges := append(h.edges(w), h.administrativeEdges(w)...)
			if len(edges) == 0 {
				t.Fatalf("exit: seed %d step %d has no accepted way forward", seed, n)
			}
			e := choose(random, edges)
			if fault := broken(w, e.next); fault != "" {
				t.Fatalf("seed %d step %d: %s during %q", seed, n, fault, e.name)
			}
			if n%128 == 0 && e.next.j != nil {
				clone(t, *e.next.j)
				h.twoVerbs(e.next)
			}
			if w.s.Expectation != e.next.s.Expectation {
				is := hash(t, e.next.s.Expectation)
				if used[is] && is != was {
					t.Fatalf("seed %d step %d: fresh_state: %q returned to an earlier expected state", seed, n, e.name)
				}
				used[is], was = true, is
			}
			if w.s.Owner == nil && e.next.s.Owner != nil {
				admissions++
			}
			if w.s.Owner != nil && e.next.s.Owner == nil {
				releases++
			}
			w = e.next
		}
	}
	if releases < 5*walks {
		t.Errorf("%d admissions and %d releases are too few", admissions, releases)
	}
	t.Logf("%d admissions, %d releases", admissions, releases)
}

func choose(random *rand.Rand, edges []edge) edge {
	var ahead, level []edge
	for _, e := range edges {
		if hasPrefix(e.name, "admit", "claim", "finish", "commit", "settle", "release", "complete", "cleanup done",
			"begin switch_edge", "begin start_timers", "begin ban", "begin activate") {
			ahead = append(ahead, e)
		}
		if !hasPrefix(e.name, "cleanup running", "record", "maintenance failed", "begin config") {
			level = append(level, e)
		}
	}
	draw := random.IntN(100)
	switch {
	case draw < 60 && len(ahead) > 0:
		edges = ahead
	case draw < 97 && len(level) > 0:
		edges = level
	}
	return edges[random.IntN(len(edges))]
}

func hasPrefix(name string, prefixes ...string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) })
}

func (h host) administrativeEdges(w world) []edge {
	var out []edge
	add := func(name string, s state, err error) {
		if err == nil {
			next := w
			next.s = s
			out = append(out, edge{name, next})
		}
	}
	revision, installed := w.s.Expectation.Revision, w.s.Expectation.Installed
	if !w.s.Expectation.Paused {
		paused, err := delivery.Pause(w.s, epoch, revision)
		add("pause", paused, err)
		add("hold", delivery.Hold(w.s), nil)
	}
	resumed, err := delivery.Resume(w.s, epoch, revision, proofHash(70))
	add("resume", resumed, err)
	begun, err := delivery.BeginConfig(w.s, epoch, revision, *change(installed.ConfigRevision, nil))
	add("begin ordinary config", begun, err)
	for _, applied := range []bool{false, true} {
		finished, finishErr := delivery.FinishConfig(w.s, epoch, revision, delivery.FinishedConfig{
			ChangeID: changeID, BundleHash: installed.BundleHash, Applied: applied,
		})
		add("finish ordinary config", finished, finishErr)
	}
	if w.j != nil && w.j.Phase != protocol.PhaseComplete {
		return out
	}
	return append(out, h.admissionEdges(w)...)
}

func (h host) admissionEdges(w world) []edge {
	var out []edge
	for _, mode := range protocol.Modes() {
		for _, github := range []bool{false, true} {
			r := h.f.requestFor(h.tb, w.s, mode)
			if mode == protocol.ModeDeploy {
				r.Release.Tag = nextTag(h.tb, w.s.Expectation.Installed.Release.Tag)
			}
			if github {
				r.Authorization = h.f.request.Authorization
			}
			b := bind(h.tb, r)
			admitted, err := delivery.Admit(w.s, r, b)
			if err != nil {
				continue
			}
			j := delivery.NewJournal(r, b, w.s.Expectation.Installed, now)
			out = append(out, edge{"admit " + string(mode), world{s: admitted, j: &j, truth: untouched(j)}})
		}
	}
	return out
}
