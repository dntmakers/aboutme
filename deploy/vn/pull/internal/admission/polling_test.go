package admission_test

import (
	"bytes"
	"context"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func (x *fixture) polling() *fixture {
	x.state.Expectation.Paused = false
	return x
}

func (x *fixture) atFloor() *fixture {
	x.policy.Floor.Tag = "v0.9.9"
	return x
}

func (x *fixture) command(verb protocol.Verb) protocol.AdminCommand {
	return protocol.AdminCommand{Verb: verb, Epoch: x.state.Expectation.Epoch, Revision: x.state.Expectation.Revision}
}

func (x *fixture) wantRefusal(reply protocol.Reply, exit int, code protocol.ErrorCode) {
	x.t.Helper()
	if reply.OK || reply.Error != code || exit != code.Exit() {
		x.t.Fatalf("exit %d, reply %+v, want %s", exit, reply, code)
	}
}

func TestHold_PausesUnderTheFenceLockAlone(t *testing.T) {
	x := newFixture(t).polling().seed()
	store := state.Open(x.disk, paths(), time.Now)
	must(t, store.WithBundle(t.Context(), func(ctx context.Context) error {
		enrolled, err := admission.Hold(ctx, x.deps())
		if !enrolled {
			t.Error("Hold reported no enrollment")
		}
		return err
	}))
	if e := x.fence().Delivery.Expectation; !e.Paused || e.Generation != x.state.Expectation.Generation {
		t.Errorf("expectation = %+v", e)
	}
	x.wantLocks("fence")
}

func TestHold_KeepsAnOwnedOperation(t *testing.T) {
	x := newFixture(t).polling()
	x.putJournal(x.own())
	x.seed(x.ownerOperation("deploy"))
	d := x.deps()
	d.Host = nil
	enrolled, err := admission.Hold(t.Context(), d)
	must(t, err)
	if f := x.fence(); !enrolled || !f.Delivery.Expectation.Paused || f.Delivery.Owner == nil || f.Operation == nil {
		t.Errorf("fence = %+v", f)
	}
}

func TestHold_DoesNothingWithoutDelivery(t *testing.T) {
	x := newFixture(t)
	x.putFence()
	enrolled, err := admission.Hold(t.Context(), x.deps())
	must(t, err)
	if enrolled {
		t.Error("Hold reported an enrollment")
	}
	x.wantUntouched()
	x.putFence(`"delivery": 1`)
	_, err = admission.Hold(t.Context(), x.deps())
	wantCode(t, err, protocol.CodeUnsafeState)
	x.wantUntouched()
}

func TestRefreshStatus_WritesOnlyStatus(t *testing.T) {
	x := newFixture(t).seed()
	enrolled, err := admission.RefreshStatus(t.Context(), x.deps())
	must(t, err)
	if raw, ok := x.disk.Get(paths().Status); !enrolled || !ok || !bytes.Contains(raw, []byte(x.state.Expectation.Epoch)) {
		t.Errorf("enrolled %t, status %s", enrolled, raw)
	}
	if !bytes.Equal(x.fenceBytes(), x.seeded) {
		t.Error("the fence changed")
	}
	x.wantLocks("fence")
	x.putFence()
	enrolled, err = admission.RefreshStatus(t.Context(), x.deps())
	must(t, err)
	if _, ok := x.disk.Get(paths().Status); enrolled || ok {
		t.Error("status outlived the enrollment")
	}
	x.putFence(`"delivery": 1`)
	_, err = admission.RefreshStatus(t.Context(), x.deps())
	wantCode(t, err, protocol.CodeUnsafeState)
}

func TestPause_WritesTheFenceThenDisablesTheTimer(t *testing.T) {
	x := newFixture(t).polling()
	x.putJournal(x.own())
	x.seed(x.ownerOperation("deploy"))
	result := x.wantConfigResult(x.admin(x.command(protocol.VerbPause)))
	if !result.Expectation.Paused || result.Expectation.Revision != x.state.Expectation.Revision+1 || x.fence().Delivery.Owner == nil {
		t.Errorf("result = %+v", result)
	}
	x.wantLocks("fence")
	x.wantOrder("write fence.json", "unlock fence", "enable aboutme-pull.timer false")
}

func TestPause_CanBeRepeatedWhenTheTimerFailed(t *testing.T) {
	x := newFixture(t).polling().seed()
	x.host.failEnable[timer] = true
	reply, exit := x.admin(x.command(protocol.VerbPause))
	x.wantRefusal(reply, exit, protocol.CodeInternal)
	if !x.fence().Delivery.Expectation.Paused {
		t.Error("polling is not paused")
	}
	x.host.failEnable[timer] = false
	x.state = *x.fence().Delivery
	x.wantConfigResult(x.admin(x.command(protocol.VerbPause)))
	if enabled, ok := x.host.enabled[timer]; !ok || enabled {
		t.Error("the timer stayed enabled")
	}
}

func TestPause_ChecksItsPreconditions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    protocol.ErrorCode
		prepare func(*fixture)
		change  func(*protocol.AdminCommand)
	}{
		{"another epoch", protocol.CodeStale, func(x *fixture) { x.seed() }, func(c *protocol.AdminCommand) {
			c.Epoch = "00000009-0000-4000-8000-000000000009"
		}},
		{"another revision", protocol.CodeStale, func(x *fixture) { x.seed() }, func(c *protocol.AdminCommand) { c.Revision += 2 }},
		{"not enrolled", protocol.CodeNotEnrolled, func(x *fixture) { x.putFence() }, nil},
		{"unreadable delivery", protocol.CodeUnsafeState, func(x *fixture) { x.putFence(`"delivery": 1`) }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t).polling()
			tc.prepare(x)
			c := x.command(protocol.VerbPause)
			if tc.change != nil {
				tc.change(&c)
			}
			reply, exit := x.admin(c)
			x.wantRefusal(reply, exit, tc.code)
			x.wantUntouched()
		})
	}
}

func TestResume_EnablesTheTimerThenClearsPause(t *testing.T) {
	x := newFixture(t).atFloor().seed()
	x.host.measured.Candidate.PolicyHash = digest("a")
	x.host.measured.Candidate.ToolchainHash = digest("b")
	result := x.wantConfigResult(x.admin(x.command(protocol.VerbResumePolling)))
	e := result.Expectation
	if e.Paused || e.Revision != x.state.Expectation.Revision+1 || e.Installed.PolicyHash != digest("a") {
		t.Errorf("expectation = %+v", e)
	}
	x.wantLocks("bundle", "delivery", "fence")
	x.wantOrder("lock bundle", "lock delivery", "enable aboutme-pull.timer true", "lock fence", "write fence.json")
}

func TestResume_ChecksTheSwitch(t *testing.T) {
	for _, tc := range []refusal{
		{"already polling", protocol.CodeNotPaused, func(x *fixture) { x.polling() }},
		{"delivery owner", protocol.CodeOwned, func(x *fixture) { x.putJournal(x.own()) }},
		{"open configuration change", protocol.CodeConfigOpen, func(x *fixture) { x.state.ConfigChange = openChange() }},
		{"unapplied configuration", protocol.CodePrecondition, func(x *fixture) { x.state.Expectation.Installed.AppliedConfigRevision = 2 }},
		{"marker", protocol.CodePrecondition, func(x *fixture) { x.host.marker = true }},
		{"active deploy unit", protocol.CodeBusy, func(x *fixture) { x.host.active[deploy] = true }},
		{"active converge unit", protocol.CodeBusy, func(x *fixture) { x.host.active[converge] = true }},
		{"active reconcile unit", protocol.CodeBusy, func(x *fixture) { x.host.active[reconcile] = true }},
		{"host at work", protocol.CodeBusy, func(x *fixture) { x.host.measured.Quiet = false }},
		{"serving differs from its record", protocol.CodeDrift, func(x *fixture) { x.host.measured.Consistent = false }},
		{"stopped unit", protocol.CodePrecondition, func(x *fixture) { x.host.measured.Applied = false }},
		{"newer image", protocol.CodeDrift, func(x *fixture) { x.host.measured.Candidate.Server = digest("9") }},
		{"changed input", protocol.CodeDrift, func(x *fixture) { x.host.inputs.Secrets[0].ID = "ffff" }},
		{"no floor", protocol.CodePrecondition, func(x *fixture) { x.policy.Floor = nil }},
		{"release below the floor", protocol.CodePrecondition, func(x *fixture) { x.policy.Floor.Tag = "v0.10.0" }},
		{"no CI workflow", protocol.CodePrecondition, func(x *fixture) { x.policy.CIWorkflowID = nil }},
		{"no release workflow", protocol.CodePrecondition, func(x *fixture) { x.policy.ReleaseWorkflowID = nil }},
		{"no approval workflow", protocol.CodePrecondition, func(x *fixture) { x.policy.ApprovalWorkflowID = nil }},
		{"no environment", protocol.CodePrecondition, func(x *fixture) { x.policy.EnvironmentID = nil }},
		{"no maintainer", protocol.CodePrecondition, func(x *fixture) { x.policy.MaintainerIDs = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t).atFloor()
			tc.prepare(x)
			x.seed()
			reply, exit := x.admin(x.command(protocol.VerbResumePolling))
			x.wantRefusal(reply, exit, tc.code)
			x.wantUntouched()
		})
	}
	t.Run("host operation", func(t *testing.T) {
		x := newFixture(t).atFloor().seed(operationFields)
		reply, exit := x.admin(x.command(protocol.VerbResumePolling))
		x.wantRefusal(reply, exit, protocol.CodeOwned)
		x.wantUntouched()
	})
	t.Run("installer holds the bundle", func(t *testing.T) {
		x := newFixture(t).atFloor().seed()
		x.disk.Hold(bundleLock())
		reply, exit := x.admin(x.command(protocol.VerbResumePolling))
		x.wantRefusal(reply, exit, protocol.CodeBusy)
		x.wantUntouched()
	})
	t.Run("another revision", func(t *testing.T) {
		x := newFixture(t).atFloor().seed()
		c := x.command(protocol.VerbResumePolling)
		c.Revision--
		reply, exit := x.admin(c)
		x.wantRefusal(reply, exit, protocol.CodeStale)
		x.wantUntouched()
	})
}
