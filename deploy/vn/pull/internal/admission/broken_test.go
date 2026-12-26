package admission_test

import (
	"bytes"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type brokenState struct {
	name          string
	contradictory bool
	owned         bool
	prepare       func(*fixture)
}

func (x *fixture) complete() {
	x.state.Completion = &protocol.Completion{
		Binding: *x.state.Owner, Installed: x.state.Expectation.Installed,
		Outcome: protocol.TerminalSucceeded, CommittedAt: "2026-12-25T01:50:00Z",
	}
}

func brokenStates() []brokenState {
	settled := func(phase protocol.Phase) func(*fixture) {
		return func(x *fixture) {
			j := x.own()
			j.Phase, j.Outcome, j.Cleanup = phase, protocol.OutcomeSucceeded, protocol.CleanupDone
			x.putJournal(j)
		}
	}
	return []brokenState{
		{"committed journal without its completion", false, true, settled(protocol.PhaseCommitted)},
		{"complete journal without its completion", false, true, settled(protocol.PhaseComplete)},
		{"completion beside a failed journal", false, true, func(x *fixture) {
			settled(protocol.PhaseFailed)(x)
			x.complete()
		}},
		{"open change beside a completion", true, true, func(x *fixture) {
			settled(protocol.PhaseCommitted)(x)
			x.complete()
			x.state.ConfigChange = openChange()
			x.state.ConfigChange.RecoveryBinding = x.state.Owner
		}},
		{"ordinary change beside an owner", true, true, func(x *fixture) {
			x.putJournal(x.own())
			x.state.ConfigChange = openChange()
		}},
		{"change of another revision", true, false, func(x *fixture) {
			x.state.ConfigChange = openChange()
			x.state.ConfigChange.PreviousRevision, x.state.ConfigChange.NextRevision = 7, 8
		}},
		{"repair change without an owner", true, false, func(x *fixture) {
			x.own()
			x.state.ConfigChange = openChange()
			x.state.ConfigChange.RecoveryBinding, x.state.Owner = x.state.Owner, nil
		}},
	}
}

func (b brokenState) build(t *testing.T) *fixture {
	t.Helper()
	x := newFixture(t)
	b.prepare(x)
	if b.owned {
		return x.seed(x.ownerOperation("deploy"))
	}
	return x.seed()
}

func TestBrokenStates_LeaveThroughAReplacement(t *testing.T) {
	for _, b := range brokenStates() {
		t.Run(b.name, func(t *testing.T) {
			x := b.build(t)
			old := x.state.Expectation.Epoch
			if s := x.status(); s.Status.Expectation.Epoch != old || s.Operation != nil && len(s.Operation.AllowedActions) != 0 {
				t.Errorf("status = %+v", s)
			}
			_, err := x.enroll(candidate(x), "")
			wantCode(t, err, protocol.CodePrecondition)
			x.wantUntouched()
			x.host.active[deploy] = true
			_, err = x.enroll(candidate(x), string(old))
			wantCode(t, err, protocol.CodeBusy)
			x.wantUntouched()
			x.host.active[deploy] = false
			e, err := x.enroll(candidate(x), string(old))
			must(t, err)
			f := x.fence()
			if e.Epoch == old || !e.Paused || f.Operation != nil || f.Delivery.Owner != nil || f.Delivery.ConfigChange != nil || f.Delivery.Completion != nil {
				t.Errorf("fence after the replacement = %+v, %+v", f.Operation, f.Delivery)
			}
			x.state = *f.Delivery
			x.wantConfigResult(x.admin(x.command(protocol.VerbConfigBegin)))
		})
	}
}

func TestBrokenStates_RefuseEveryOtherChange(t *testing.T) {
	for _, b := range brokenStates() {
		t.Run(b.name, func(t *testing.T) {
			want := protocol.CodeOwned
			if b.contradictory {
				want = protocol.CodeUnsafeState
			}
			x := b.build(t)
			x.request.Nonce = digest("8")
			_, err := admission.Admit(t.Context(), x.deps(), x.request)
			wantCode(t, err, want)
			wantCode(t, admission.Unenroll(t.Context(), x.deps(), x.state.Expectation.Epoch), want)
			finish := x.command(protocol.VerbConfigFinish)
			finish.ChangeID = openChange().ChangeID
			for _, c := range []protocol.AdminCommand{
				x.command(protocol.VerbResumePolling), x.command(protocol.VerbConfigBegin), finish,
			} {
				code := want
				if c.Verb == protocol.VerbConfigFinish && !b.contradictory {
					code = protocol.CodePrecondition
				}
				reply, exit := x.admin(c)
				x.wantRefusal(reply, exit, code)
			}
			if got := x.writes(); len(got) != 0 || !bytes.Equal(x.fenceBytes(), x.seeded) {
				t.Errorf("writes = %v", got)
			}
			x.state.Expectation.Paused = false
			x.seed()
			enrolled, err := admission.Hold(t.Context(), x.deps())
			must(t, err)
			if !enrolled || !x.fence().Delivery.Expectation.Paused {
				t.Error("hold did not pause a broken state")
			}
		})
	}
}

func TestBrokenStates_ExcludeSettledOperations(t *testing.T) {
	for _, phase := range []protocol.Phase{protocol.PhaseReadyToCommit, protocol.PhaseCommitted, protocol.PhaseComplete} {
		t.Run(string(phase), func(t *testing.T) {
			x := newFixture(t)
			j := x.own()
			j.Phase, j.Outcome = phase, protocol.OutcomeSucceeded
			x.putJournal(j)
			x.complete()
			x.seed(x.ownerOperation("deploy"))
			_, err := x.enroll(candidate(x), string(x.state.Expectation.Epoch))
			wantCode(t, err, protocol.CodeOwned)
			x.wantUntouched()
		})
	}
}
