package delivery_test

import (
	"reflect"
	"slices"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type encodable struct {
	phase     protocol.Phase
	cleanup   protocol.Cleanup
	intents   int
	recovery  int
	completed bool
	change    int
}

func current(release protocol.Release) delivery.Database {
	same := contract{2, 2}.versions()
	return delivery.Database{Release: release, Known: same, Live: same}
}

func currentFor(j journal, r protocol.Recovery) delivery.Database {
	if r.ProposedInstalled != nil {
		return current(r.ProposedInstalled.Release)
	}
	return current(j.Previous.Release)
}

type builder struct {
	s          state
	j          journal
	recoveries []protocol.Recovery
	completion protocol.Completion
}

func (b builder) build(c encodable) (state, journal) {
	s, j := b.s, b.j
	s.Owner = copyOf(s.Owner)
	j.Phase, j.Cleanup = c.phase, c.cleanup
	j.Executor = ptr(executor(1))
	j.Proofs = proofs(2)
	j.QuiesceIntent, j.HostWriteIntent = c.intents&1 != 0, c.intents&2 != 0
	j.RenderIntent, j.MigrationIntent = c.intents&4 != 0, c.intents&8 != 0
	j.StartupIntent, j.ActivationIntent = c.intents&16 != 0, c.intents&32 != 0
	if j.MigrationIntent {
		j.Migration = dispatch(1, newCommit)
	}
	if c.recovery > 0 {
		r := b.recoveries[c.recovery-1]
		r.ProposedInstalled = copyOf(r.ProposedInstalled)
		j.Recovery = &r
	}
	if c.completed {
		s.Completion = ptr(b.completion)
	}
	switch c.change {
	case 1:
		s.ConfigChange = change(3, nil)
	case 2:
		s.ConfigChange = change(3, copyOf(s.Owner))
	}
	return s, j
}

func copyOf[T any](p *T) *T {
	if p == nil {
		return nil
	}
	return ptr(*p)
}

func (b builder) each(visit func(encodable)) {
	for _, phase := range protocol.Phases() {
		for _, cleanup := range protocol.Cleanups() {
			for intents := range 64 {
				for recovery := range len(b.recoveries) + 1 {
					for _, completed := range []bool{false, true} {
						for change := range 3 {
							visit(encodable{phase, cleanup, intents, recovery, completed, change})
						}
					}
				}
			}
		}
	}
}

func newBuilder(t *testing.T) builder {
	t.Helper()
	f := load(t)
	s, j := f.owned(t, protocol.ModeDeploy)
	return builder{
		s: s, j: j, completion: *f.completion(s, protocol.TerminalSucceeded),
		recoveries: []protocol.Recovery{
			plain(protocol.ActionAbortUnchanged), plain(protocol.ActionRestorePrevious), f.returning(), f.repair("v0.10.1"),
		},
	}
}

func (c encodable) exit() string {
	settled := c.phase == protocol.PhaseCommitted || c.phase == protocol.PhaseComplete
	switch {
	case c.change == 1:
		return "contradiction: an ordinary change beside an owner"
	case c.completed && c.change == 2:
		return "contradiction: an open change beside a completion"
	case c.completed && c.phase == protocol.PhaseReadyToCommit:
		return "settle"
	case c.completed && settled:
		return "release"
	case c.completed:
		return "contradiction: a completion beside an unfinished journal"
	case settled:
		return "contradiction: a settled journal without a completion"
	default:
		return "recover"
	}
}

func TestEveryEncodableState_HasItsDesignedExit(t *testing.T) {
	t.Parallel()
	b := newBuilder(t)
	counts := map[string]int{}
	b.each(func(c encodable) {
		s, j := b.build(c)
		want := c.exit()
		counts[want]++
		switch want {
		case "recover":
			requireRecovery(t, b, c, s, j)
		case "settle":
			outcome := []protocol.Outcome{
				protocol.OutcomeSucceeded, protocol.OutcomeAborted, protocol.OutcomeRestored,
				protocol.OutcomeRepaired, protocol.OutcomeRepaired,
			}[c.recovery]
			for _, next := range []protocol.Cleanup{protocol.CleanupRunning, protocol.CleanupUnknown, protocol.CleanupDone} {
				if cleaned, err := delivery.Cleanup(j, next, s.Completion, false); err == nil && !delivery.Coherent(s, &cleaned) {
					t.Fatalf("%+v: Cleanup(%s) broke a completed operation", c, next)
				}
			}
			if settled, err := delivery.Settle(j, outcome); err != nil || settled.Phase != protocol.PhaseCommitted {
				t.Fatalf("%+v: Settle = %v", c, err)
			}
		case "release":
			requireRelease(t, c, s, j)
		default:
			if actions := delivery.AllowedActions(s, j); actions != nil {
				t.Fatalf("%+v: AllowedActions = %v", c, actions)
			}
		}
		if c.change == 0 && !c.completed {
			requireNoUnsafeStep(t, b, c, j)
			sameState, sameJournal := b.build(c)
			if !reflect.DeepEqual(s, sameState) || !reflect.DeepEqual(j, sameJournal) {
				t.Fatalf("%+v: an input changed", c)
			}
		}
	})
	t.Logf("%v", counts)
}

func requireRecovery(t *testing.T, b builder, c encodable, s state, j journal) {
	t.Helper()
	if j.Cleanup != protocol.CleanupDone && j.Cleanup != protocol.CleanupUnknown {
		if actions := delivery.AllowedActions(s, j); actions != nil {
			t.Fatalf("%+v: AllowedActions before cleanup ended = %v", c, actions)
		}
		var err error
		if j, err = delivery.Cleanup(j, protocol.CleanupRunning, s.Completion, false); err != nil {
			t.Fatalf("%+v: Cleanup = %v", c, err)
		}
		if j, err = delivery.Cleanup(j, protocol.CleanupDone, s.Completion, false); err != nil {
			t.Fatalf("%+v: Cleanup = %v", c, err)
		}
	}
	want := []protocol.RecoveryAction{protocol.ActionSettleRepaired}
	if j.Cleanup == protocol.CleanupDone && c.change == 0 && c.intents&0b011110 == 0 {
		want = protocol.RecoveryActions()
		if c.intents != 0 {
			want = want[1:]
		}
	}
	if got := delivery.AllowedActions(s, j); !slices.Equal(got, want) {
		t.Fatalf("%+v: AllowedActions = %v, want %v", c, got, want)
	}
	for _, r := range b.recoveries {
		if c.change == 2 && r.ProposedInstalled != nil {
			r.ProposedInstalled = ptr(with(*r.ProposedInstalled, func(i *protocol.Installed) {
				i.ConfigRevision, i.AppliedConfigRevision = 4, 4
			}))
		}
		next, err := delivery.Recover(s, j, s.Expectation.Revision, r, currentFor(j, r))
		allowed := slices.Contains(want, r.Action)
		if (err == nil) != allowed {
			t.Fatalf("%+v: Recover(%s) = %v", c, r.Action, err)
		}
		if err == nil {
			if fault := brokenJournal(j, next); fault != "" {
				t.Fatalf("%+v: %s", c, fault)
			}
			claimed, err := delivery.Claim(next, executor(2))
			if err != nil || len(claimed.Proofs) != 0 {
				t.Fatalf("%+v: Claim after Recover = %v", c, err)
			}
			if _, err := delivery.Claim(claimed, executor(3)); err == nil {
				t.Fatalf("%+v: single_start: claimed twice", c)
			}
		}
	}
}

func requireRelease(t *testing.T, c encodable, s state, j journal) {
	t.Helper()
	if j.Phase == protocol.PhaseCommitted && j.Cleanup != protocol.CleanupDone {
		for _, next := range []protocol.Cleanup{protocol.CleanupRunning, protocol.CleanupDone} {
			cleaned, err := delivery.Cleanup(j, next, s.Completion, false)
			if err != nil || cleaned.Phase != protocol.PhaseCommitted {
				t.Fatalf("%+v: Cleanup(%s) = %v", c, next, err)
			}
			j = cleaned
		}
	}
	released, err := delivery.Release(s, j.Binding)
	if err != nil || released.Owner != nil {
		t.Fatalf("%+v: Release = %v", c, err)
	}
	if j.Phase == protocol.PhaseCommitted {
		if _, err := delivery.Finish(j, protocol.PhaseComplete, nil); err != nil {
			t.Fatalf("%+v: Finish = %v", c, err)
		}
	}
}

func requireNoUnsafeStep(t *testing.T, b builder, c encodable, j journal) {
	t.Helper()
	for _, step := range protocol.Steps() {
		var run *protocol.MigrationRun
		if step == protocol.StepMigrate {
			run = dispatch(1, newCommit)
		}
		next, err := delivery.Begin(j, step, run, current(delivery.WantedRelease(j)))
		if err != nil {
			continue
		}
		switch {
		case j.Cleanup != protocol.CleanupPending:
			t.Fatalf("%+v: %s began without a live executor", c, step)
		case step == protocol.StepMigrate && j.Migration != nil:
			t.Fatalf("%+v: one_dispatch: dispatched twice", c)
		}
		if fault := brokenJournal(j, next); fault != "" {
			t.Fatalf("%+v: %s", c, fault)
		}
	}
	for _, phase := range protocol.Phases() {
		for _, proof := range []*protocol.Hash{nil, ptr(proofHash(80))} {
			next, err := delivery.Finish(j, phase, proof)
			if err != nil {
				continue
			}
			unproved := phase == protocol.PhaseReadyToCommit && (c.recovery != 1 || c.phase != protocol.PhaseRecovering)
			if unproved || phase == protocol.PhaseCommitted || len(j.Proofs) != 2 {
				t.Fatalf("%+v: proved_commit: reached %s with %d proofs", c, phase, len(j.Proofs))
			}
			if fault := brokenJournal(j, next); fault != "" {
				t.Fatalf("%+v: %s", c, fault)
			}
		}
	}
	for _, outcome := range protocol.Outcomes() {
		if next, err := delivery.Settle(j, outcome); err == nil && next.Phase == protocol.PhaseCommitted && c.phase != protocol.PhaseReadyToCommit {
			t.Fatalf("%+v: committed: settled as %s", c, outcome)
		}
	}
}
