package delivery_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type shape [16]byte

func classOf(j journal, tag protocol.Tag) byte {
	if tag == "" {
		return 0
	}
	previous, target := j.Previous.Release.Tag, j.Request.Release.Tag
	return byte(1 + 3*(1+tag.Compare(previous)) + 1 + tag.Compare(target))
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

func (h host) shapeOf(w world) shape {
	j := *w.j
	installed := w.s.Expectation.Installed
	failed := j.Phase == protocol.PhaseFailed || j.Phase == protocol.PhaseComplete
	out := shape{
		byte(slices.Index(protocol.Phases(), j.Phase)),
		byte(slices.Index(protocol.Cleanups(), j.Cleanup)),
		byte(flags(j.Executor != nil, j.MaintenanceFailed, w.s.Owner != nil, w.s.Completion != nil,
			w.s.ConfigChange != nil, installed.ConfigRevision != j.Previous.ConfigRevision)),
		byte(flags(w.truth.edge)),
		classOf(j, installed.MinimumTag),
	}
	for i, intent := range intents() {
		out[5] |= byte(flags(intent.of(j)) << i)
	}
	out[6] = byte(16*w.truth.holds.migrations + w.truth.holds.documents)
	out[13] = byte(h.unwritten(w.truth))
	previous := j.Previous.Release.Tag
	if failed {
		out[7] = byte(among(w.truth.units, "", previous) + 4*among(w.truth.serving, "", previous))
		return out
	}
	if live := j.Cleanup == protocol.CleanupPending; live {
		out[15] = byte(1 + 2*flags(w.truth.config == installed.ConfigRevision,
			w.truth.renewed.stopped, w.truth.renewed.rendered, w.truth.renewed.started))
	}
	target := h.wantedTag(j)
	out[7] = byte(among(w.truth.units, target, previous) + 4*among(w.truth.serving, target, previous))
	out[8] = byte(len(j.Proofs))
	if j.PendingStep != nil {
		out[9] = byte(1 + slices.Index(protocol.Steps(), *j.PendingStep))
	}
	if r := j.Recovery; r != nil {
		planned := r.ProposedInstalled != nil && r.ProposedInstalled.ConfigRevision != installed.ConfigRevision
		out[10] = byte(1 + slices.Index(protocol.RecoveryActions(), r.Action) + flags(false, false, r.Migrate, target == previous, planned))
		out[14] = classOf(j, target)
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

type known struct {
	from protocol.Tag
	contract
}

func catalog(entries ...known) func(protocol.Tag) contract {
	return func(tag protocol.Tag) contract {
		out := entries[0].contract
		for _, e := range entries[1:] {
			if tag.Compare(e.from) >= 0 {
				out = e.contract
			}
		}
		return out
	}
}

func TestEveryReachableState_LeadsToAReleasedOwner(t *testing.T) {
	f := load(t)
	older, previous, between, target := protocol.Tag("v0.9.8"), protocol.Tag("v0.9.9"), protocol.Tag("v0.9.10"), protocol.Tag("v0.10.0")
	for _, tc := range []struct {
		name   string
		mode   protocol.Mode
		knows  func(protocol.Tag) contract
		rules  rules
		denies protocol.Tag
	}{
		{"deploy a release that changes the database", protocol.ModeDeploy, catalog(
			known{older, contract{1, 1}}, known{previous, contract{2, 2}}, known{between, contract{2, 3}},
			known{target, contract{3, 3}}, known{"v0.10.1", contract{4, 3}},
		), rules{denied: []protocol.Tag{between}}, ""},
		{"deploy after a denied release was rolled back", protocol.ModeDeploy, catalog(
			known{older, contract{1, 1}}, known{previous, contract{2, 2}},
		), rules{}, between},
		{"roll back over new documents", protocol.ModeRollback, catalog(
			known{older, contract{1, 1}}, known{previous, contract{1, 2}}, known{"v0.9.10", contract{2, 2}},
		), rules{}, ""},
		{"activate", protocol.ModeActivate, catalog(known{older, contract{1, 1}}, known{"v0.9.10", contract{2, 2}}), rules{}, ""},
		{"repair a host that never ran its migrations", protocol.ModeDeploy, catalog(
			known{older, contract{2, 1}}, known{previous, contract{3, 1}},
		), rules{floors: map[protocol.Tag]protocol.Tag{older: older}, tracked: "v0.9.7"}, ""},
		{"leave a denied release", protocol.ModeRollback, catalog(known{older, contract{1, 1}}, known{"v0.9.10", contract{2, 2}}), rules{}, previous},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := host{tb: t, f: f, knows: tc.knows, rules: tc.rules}
			if tc.denies != "" {
				h.f = f.denying(tc.denies)
			}
			s, j := h.f.owned(t, tc.mode)
			first := h.settled(previous, contract{tc.knows(previous).migrations, 1})
			if tc.rules.floors != nil {
				first = stopped(first)
				first.holds.migrations = 1
			}
			explore(t, h, world{s: s, j: &j, truth: first, first: first, denied: h.f.policy.DeniedCommits})
		})
	}
}

func (f fixture) denying(tag protocol.Tag) fixture {
	commit := source(tag)
	if tag == f.installed.Release.Tag {
		commit = f.installed.Release.SourceCommit
	}
	f.policy.DeniedCommits = []protocol.SHA{commit}
	kept := protocol.ObserverState{Tag: tag, SourceCommit: commit, Digest: proofHash(33)}
	f.installed.Maintenance, f.installed.Observer = kept, &kept
	f.request.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: &kept}
	return f
}

func explore(t *testing.T, h host, first world) {
	t.Helper()
	ids := map[shape]int{h.shapeOf(first): 0}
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
		}
		for _, e := range edges {
			if fault := broken(w, e.next); fault != "" {
				t.Fatalf("%s during %q from %s", fault, e.name, describe(w))
			}
			if e.next.j.Phase == protocol.PhaseComplete {
				outcomes[e.next.j.Outcome] = true
			}
			key := h.shapeOf(e.next)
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
	restorable := h.runs(first, first.j.Previous.Release.Tag) && !runsDenied(first.j.Previous, first.denied)
	if outcomes[protocol.OutcomeRestored] != restorable || !outcomes[protocol.OutcomeSucceeded] ||
		!outcomes[protocol.OutcomeAborted] || !outcomes[protocol.OutcomeRepaired] {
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
		h := host{tb: t, f: f, knows: history(seed)}
		first := f.installed.Release.Tag
		w := world{s: f.idle(), truth: h.settled(first, h.knows(first))}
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

func history(seed uint64) func(protocol.Tag) contract {
	return func(tag protocol.Tag) contract {
		number := 0
		for part := range strings.SplitSeq(strings.TrimPrefix(string(tag), "v"), ".") {
			n, err := strconv.Atoi(part)
			if err != nil {
				return contract{}
			}
			number = number*1000 + n
		}
		number -= 9000
		return contract{1 + (number+int(seed%4))/4, 1 + (number+int(seed%3))/6}
	}
}

func choose(random *rand.Rand, edges []edge) edge {
	var ahead, level []edge
	for _, e := range edges {
		if hasPrefix(e.name, "admit", "claim", "finish", "commit", "settle", "release", "complete", "cleanup done",
			"begin host_apply", "begin render", "begin migrate", "begin start", "begin switch_edge", "begin ban", "begin activate") {
			ahead = append(ahead, e)
		}
		if !hasPrefix(e.name, "cleanup running", "record", "maintenance failed", "begin config", "deny") {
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
	begun, err := h.beginConfig(w, revision, *change(installed.ConfigRevision, nil))
	add("begin ordinary config", begun, err)
	for _, applied := range []bool{false, true} {
		finished, finishErr := h.finishConfig(w, revision, delivery.FinishedConfig{
			ChangeID: changeID, BundleHash: installed.BundleHash, Applied: applied,
		})
		add("finish ordinary config", finished, finishErr)
		if finishErr == nil && applied {
			out[len(out)-1].next.truth.config = finished.Expectation.Installed.ConfigRevision
		}
	}
	idle := w.j == nil || (w.j.Cleanup == protocol.CleanupDone || w.j.Cleanup == protocol.CleanupUnknown) && w.j.Phase != protocol.PhaseRecovering
	if commit := installed.Release.SourceCommit; idle && !slices.Contains(w.denied, commit) {
		next := w
		next.denied = append(slices.Clone(w.denied), commit)
		out = append(out, edge{"deny the installed release", next})
	}
	if w.j != nil && w.j.Phase != protocol.PhaseComplete {
		return out
	}
	h.writeEdge(w, func(name string, next world) { out = append(out, edge{name, next}) })
	return append(out, h.admissionEdges(w)...)
}

func (h host) admissionEdges(w world) []edge {
	var out []edge
	installed := w.s.Expectation.Installed
	for _, mode := range protocol.Modes() {
		for _, github := range []bool{false, true} {
			for _, tag := range h.targets(installed, mode) {
				r := h.f.requestFor(h.tb, w.s, mode)
				r.Release.Tag = tag
				if mode != protocol.ModeActivate {
					r.Release.SourceCommit = source(tag)
					r.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: installed.Observer}
				}
				if github {
					r.Authorization = h.f.request.Authorization
					r.Observer = protocol.Observer{Action: protocol.ObserverReplace, Image: observerOf(tag)}
				}
				b := bind(h.tb, r)
				admitted, err := delivery.Admit(w.s, r, b)
				target, permitted := h.admits(w, r)
				if err != nil || !permitted {
					continue
				}
				j := delivery.NewJournal(r, b, installed, target, now)
				next := world{s: admitted, j: &j, truth: w.truth, denied: w.denied}
				next.truth.dispatched, next.truth.renewed = nil, renewal{}
				next.first = next.truth
				out = append(out, edge{"admit " + string(mode), next})
			}
		}
	}
	return out
}

func (h host) targets(installed protocol.Installed, mode protocol.Mode) []protocol.Tag {
	switch mode {
	case protocol.ModeDeploy:
		return []protocol.Tag{nextTag(h.tb, installed.Release.Tag)}
	case protocol.ModeRollback:
		out := []protocol.Tag{}
		for tag := installed.MinimumTag; tag.Compare(installed.Release.Tag) < 0 && len(out) < 8; tag = nextTag(h.tb, tag) {
			out = append(out, tag)
		}
		return out
	default:
		return []protocol.Tag{installed.Release.Tag}
	}
}
