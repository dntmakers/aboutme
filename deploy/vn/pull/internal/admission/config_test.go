package admission_test

import (
	"bytes"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestConfigBegin_RaisesTheBarrier(t *testing.T) {
	x := newFixture(t).seed()
	result := x.wantConfigResult(x.admin(x.command(protocol.VerbConfigBegin)))
	c := result.ConfigChange
	if c == nil || c.ChangeID.Validate() != nil || c.PreviousRevision != 3 || c.NextRevision != 4 ||
		c.StartedAt != "2026-12-25T02:00:00Z" || c.RecoveryBinding != nil {
		t.Fatalf("change = %+v", c)
	}
	if result.Expectation.Revision != x.state.Expectation.Revision+1 || x.fence().Delivery.ConfigChange.ChangeID != c.ChangeID {
		t.Errorf("expectation = %+v", result.Expectation)
	}
	x.wantLocks("bundle", "delivery", "fence")
	x.wantOrder("lock bundle", "lock delivery", "lock fence", "write fence.json")
}

func TestConfigBegin_ChecksItsPreconditions(t *testing.T) {
	for _, tc := range []refusal{
		{"polling", protocol.CodeNotPaused, func(x *fixture) { x.polling().seed() }},
		{"delivery owner", protocol.CodeOwned, func(x *fixture) { x.putJournal(x.own()); x.seed(x.ownerOperation("deploy")) }},
		{"host operation", protocol.CodeOwned, func(x *fixture) { x.seed(operationFields) }},
		{"open change", protocol.CodeConfigOpen, func(x *fixture) { x.state.ConfigChange = openChange(); x.seed() }},
		{"marker", protocol.CodePrecondition, func(x *fixture) { x.host.marker = true; x.seed() }},
		{"active reconcile unit", protocol.CodeBusy, func(x *fixture) { x.host.active[reconcile] = true; x.seed() }},
		{"active deploy unit", protocol.CodeBusy, func(x *fixture) { x.host.active[deploy] = true; x.seed() }},
		{"active converge unit", protocol.CodeBusy, func(x *fixture) { x.host.active[converge] = true; x.seed() }},
		{"not enrolled", protocol.CodeNotEnrolled, func(x *fixture) { x.putFence() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			tc.prepare(x)
			reply, exit := x.admin(x.command(protocol.VerbConfigBegin))
			x.wantRefusal(reply, exit, tc.code)
			x.wantUntouched()
		})
	}
}

func (x *fixture) recoveringOwner() protocol.Journal {
	j := x.own()
	proposed := x.state.Expectation.Installed
	j.Phase = protocol.PhaseRecovering
	j.QuiesceIntent, j.RenderIntent = true, true
	j.Executor = &protocol.Executor{BootID: "0000000e-0000-4000-8000-00000000000e", InvocationID: "2", RecoveryAttempt: 1}
	j.Cleanup = protocol.CleanupPending
	j.FinishedSteps = []protocol.Step{protocol.StepQuiesce}
	j.Recovery = &protocol.Recovery{Action: protocol.ActionSettleRepaired, EvidenceHash: digest("6"), ProposedInstalled: &proposed}
	x.host.active[deploy] = true
	return j
}

func TestConfigBegin_AdmitsALiveRepairOfTheOwner(t *testing.T) {
	x := newFixture(t)
	x.putJournal(x.recoveringOwner())
	x.seed(x.ownerOperation("deploy"))
	c := x.command(protocol.VerbConfigBegin)
	c.RecoveryBinding = x.state.Owner
	result := x.wantConfigResult(x.admin(c))
	if result.ConfigChange.RecoveryBinding == nil || *result.ConfigChange.RecoveryBinding != *x.state.Owner {
		t.Errorf("change = %+v", result.ConfigChange)
	}
	if f := x.fence(); f.Delivery.Owner == nil || f.Operation == nil {
		t.Error("the repair lost its ownership")
	}
}

func TestConfigBegin_RefusesARepairThatIsNotLive(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   protocol.ErrorCode
		change func(*fixture, *protocol.Journal, *protocol.AdminCommand)
	}{
		{"another binding", protocol.CodeNotOwned, func(_ *fixture, _ *protocol.Journal, c *protocol.AdminCommand) {
			c.RecoveryBinding = put(*c.RecoveryBinding)
			c.RecoveryBinding.DeploymentID = "0000000a-0000-4000-8000-00000000000a"
		}},
		{"stopped unit", protocol.CodePrecondition, func(x *fixture, _ *protocol.Journal, _ *protocol.AdminCommand) { x.host.active[deploy] = false }},
		{"another action", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal, _ *protocol.AdminCommand) {
			j.Recovery = &protocol.Recovery{Action: protocol.ActionRestorePrevious, EvidenceHash: digest("6")}
		}},
		{"unclaimed recovery", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal, _ *protocol.AdminCommand) { j.Cleanup = protocol.CleanupDone }},
		{"consumers not stopped", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal, _ *protocol.AdminCommand) { j.FinishedSteps = nil }},
		{"step under way", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal, _ *protocol.AdminCommand) {
			j.PendingStep = put(protocol.StepPrepare)
		}},
		{"units already rendered", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal, _ *protocol.AdminCommand) {
			j.FinishedSteps = append(j.FinishedSteps, protocol.StepRender)
		}},
		{"unit in cleanup", protocol.CodePrecondition, func(x *fixture, _ *protocol.Journal, _ *protocol.AdminCommand) {
			x.host.units[deploy] = protocol.QuiescenceUnit{ActiveState: "deactivating"}
		}},
		{"first execution", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal, _ *protocol.AdminCommand) {
			j.Phase, j.Recovery = protocol.PhaseRendered, nil
		}},
		{"polling", protocol.CodeNotPaused, func(x *fixture, _ *protocol.Journal, _ *protocol.AdminCommand) { x.polling() }},
		{"completed operation", protocol.CodePrecondition, func(x *fixture, _ *protocol.Journal, _ *protocol.AdminCommand) {
			x.state.Completion = &protocol.Completion{
				Binding: *x.state.Owner, Installed: x.state.Expectation.Installed, Outcome: protocol.TerminalRepaired, CommittedAt: "2026-12-25T01:50:00Z",
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			j := x.recoveringOwner()
			c := x.command(protocol.VerbConfigBegin)
			c.RecoveryBinding = x.state.Owner
			tc.change(x, &j, &c)
			x.putJournal(j)
			x.seed(x.ownerOperation("deploy"))
			reply, exit := x.admin(c)
			x.wantRefusal(reply, exit, tc.code)
			x.wantUntouched()
		})
	}
	t.Run("missing journal", func(t *testing.T) {
		x := newFixture(t)
		x.recoveringOwner()
		x.seed(x.ownerOperation("deploy"))
		c := x.command(protocol.VerbConfigBegin)
		c.RecoveryBinding = x.state.Owner
		reply, exit := x.admin(c)
		x.wantRefusal(reply, exit, protocol.CodeUnsafeState)
	})
}

func (x *fixture) finishing() protocol.AdminCommand {
	x.state.ConfigChange = openChange()
	c := x.command(protocol.VerbConfigFinish)
	c.ChangeID = x.state.ConfigChange.ChangeID
	x.host.inputs.Files[0].Fingerprint = digest("7")
	return c
}

func TestConfigFinish_SelectsTheNewBaseline(t *testing.T) {
	commit := protocol.SHA("abababababababababababababababababababab")
	for _, tc := range []struct {
		name    string
		prepare func(*fixture, *protocol.AdminCommand)
		applied uint64
	}{
		{"applied", func(*fixture, *protocol.AdminCommand) {}, 4},
		{"not applied", func(x *fixture, _ *protocol.AdminCommand) { x.host.measured.Applied = false }, 3},
		{"unsynchronized clock", func(x *fixture, _ *protocol.AdminCommand) { x.host.measured.ClockSynced = false }, 3},
		{"new host files", func(x *fixture, c *protocol.AdminCommand) {
			c.BundleCommit = &commit
			x.host.measured.Candidate.BundleHash = digest("8")
		}, 4},
		{"key rotation that moved an image", func(x *fixture, _ *protocol.AdminCommand) {
			x.host.measured.Candidate.Server = digest("9")
		}, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			c := x.finishing()
			tc.prepare(x, &c)
			x.seed()
			result := x.wantConfigResult(x.admin(c))
			i := result.Expectation.Installed
			if result.ConfigChange != nil || i.ConfigRevision != 4 || i.AppliedConfigRevision != tc.applied ||
				!result.Expectation.Paused || result.Expectation.Revision != x.state.Expectation.Revision+1 {
				t.Errorf("result = %+v", result)
			}
			if c.BundleCommit != nil && (i.BundleCommit != commit || i.BundleHash != digest("8")) {
				t.Errorf("bundle = %s %s", i.BundleCommit, i.BundleHash)
			}
			raw, _ := x.disk.Get(baselinePath(x.state.Expectation.Epoch, 4))
			if !bytes.Equal(raw, encode(t, x.host.inputs)) {
				t.Errorf("baseline = %s", raw)
			}
			x.wantLocks("bundle", "delivery", "fence")
			x.wantOrder("lock bundle", "lock delivery", "write 4.json", "lock fence", "write fence.json")
		})
	}
}

func TestConfigFinish_NeverMarksARepairApplied(t *testing.T) {
	x := newFixture(t)
	x.putJournal(x.recoveringOwner())
	c := x.finishing()
	x.state.ConfigChange.RecoveryBinding = x.state.Owner
	c.RecoveryBinding = x.state.Owner
	x.seed(x.ownerOperation("deploy"))
	i := x.wantConfigResult(x.admin(c)).Expectation.Installed
	if i.ConfigRevision != 4 || i.AppliedConfigRevision != 3 {
		t.Errorf("revisions = %d, %d", i.ConfigRevision, i.AppliedConfigRevision)
	}
	if x.fence().Delivery.Owner == nil {
		t.Error("the repair lost its ownership")
	}
}

func TestConfigFinish_NeedsTheExactOpenChange(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   protocol.ErrorCode
		change func(*fixture, *protocol.AdminCommand)
	}{
		{"no change", protocol.CodePrecondition, func(x *fixture, _ *protocol.AdminCommand) { x.state.ConfigChange = nil }},
		{"another change", protocol.CodeStale, func(_ *fixture, c *protocol.AdminCommand) {
			c.ChangeID = "0000000a-0000-4000-8000-00000000000a"
		}},
		{"another revision", protocol.CodeStale, func(_ *fixture, c *protocol.AdminCommand) { c.Revision-- }},
		{"another epoch", protocol.CodeStale, func(_ *fixture, c *protocol.AdminCommand) {
			c.Epoch = "00000009-0000-4000-8000-000000000009"
		}},
		{"unexpected recovery binding", protocol.CodeStale, func(x *fixture, c *protocol.AdminCommand) {
			c.RecoveryBinding = put(example[protocol.Binding](x.t, "Binding"))
		}},
		{"unnamed host files", protocol.CodeDrift, func(x *fixture, _ *protocol.AdminCommand) {
			x.host.measured.Candidate.BundleHash = digest("8")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			c := x.finishing()
			tc.change(x, &c)
			x.seed()
			reply, exit := x.admin(c)
			x.wantRefusal(reply, exit, tc.code)
			x.wantUntouched()
		})
	}
	t.Run("missing recovery binding", func(t *testing.T) {
		x := newFixture(t)
		x.putJournal(x.recoveringOwner())
		c := x.finishing()
		x.state.ConfigChange.RecoveryBinding = x.state.Owner
		x.seed(x.ownerOperation("deploy"))
		reply, exit := x.admin(c)
		x.wantRefusal(reply, exit, protocol.CodeStale)
		x.wantUntouched()
	})
	t.Run("installer still holds the bundle", func(t *testing.T) {
		x := newFixture(t)
		c := x.finishing()
		x.seed()
		x.disk.Hold(bundleLock())
		reply, exit := x.admin(c)
		x.wantRefusal(reply, exit, protocol.CodeBusy)
		x.wantUntouched()
	})
}

func TestConfigFinish_NeedsConsumersStoppedByTheLiveRepair(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   protocol.ErrorCode
		change func(*fixture, *protocol.Journal)
	}{
		{"stopped unit", protocol.CodePrecondition, func(x *fixture, _ *protocol.Journal) { x.host.active[deploy] = false }},
		{"unit in cleanup", protocol.CodePrecondition, func(x *fixture, _ *protocol.Journal) {
			x.host.units[deploy] = protocol.QuiescenceUnit{ActiveState: "deactivating"}
		}},
		{"crashed attempt", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal) { j.Cleanup = protocol.CleanupUnknown }},
		{"next attempt before its stop", protocol.CodePrecondition, func(_ *fixture, j *protocol.Journal) { j.FinishedSteps = nil }},
		{"another journal", protocol.CodeUnsafeState, func(_ *fixture, j *protocol.Journal) {
			j.Phase, j.Outcome = protocol.PhaseCommitted, protocol.OutcomeRepaired
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			j := x.recoveringOwner()
			c := x.finishing()
			x.state.ConfigChange.RecoveryBinding, c.RecoveryBinding = x.state.Owner, x.state.Owner
			tc.change(x, &j)
			x.putJournal(j)
			x.seed(x.ownerOperation("deploy"))
			reply, exit := x.admin(c)
			x.wantRefusal(reply, exit, tc.code)
			x.wantUntouched()
		})
	}
}
