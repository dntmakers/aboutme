package delivery_test

import (
	"reflect"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type (
	state   = protocol.DeliveryState
	journal = protocol.Journal
)

func TestEnroll_StartsPausedInItsOwnEpoch(t *testing.T) {
	installed := load(t).installed
	candidate := protocol.Candidate{
		Schema: protocol.SchemaVersion, Release: installed.Release, Server: installed.Server, Web: installed.Web,
		Caddy: installed.Caddy, Observer: installed.Observer, Maintenance: installed.Maintenance,
		BundleCommit: installed.BundleCommit, BundleHash: installed.BundleHash, PolicyHash: installed.PolicyHash,
		ToolchainHash: installed.ToolchainHash, MinimumTag: installed.MinimumTag,
	}
	for applied, revision := range map[bool]uint64{true: 0, false: 1} {
		want := installed
		want.ConfigRevision, want.AppliedConfigRevision = revision, 0
		got := clone(t, delivery.Enroll(candidate, epoch, applied))
		if !reflect.DeepEqual(got, state{
			Schema: protocol.SchemaVersion, Expectation: protocol.Expectation{Epoch: epoch, Paused: true, Installed: want},
		}) {
			t.Errorf("Enroll(applied %t) = %+v", applied, got)
		}
	}
	got := delivery.Enroll(candidate, epoch, true)
	got.Expectation.Installed.Observer.Tag = "v0.0.1"
	if candidate.Observer.Tag != "v0.9.9" {
		t.Error("the enrolled state shares the candidate's observer")
	}
}

func TestAdmit(t *testing.T) {
	f := load(t)
	idle := f.idle()
	behind := with(idle, func(s *state) { s.Expectation.Installed.AppliedConfigRevision = 2 })
	polling := with(idle, func(s *state) { s.Expectation.Paused = false })
	owned, _ := f.owned(t, protocol.ModeDeploy)
	admit := func(mode protocol.Mode, edits ...func(*protocol.Request)) func(state) (state, error) {
		return func(s state) (state, error) {
			r := with(f.requestFor(t, s, mode), edits...)
			return delivery.Admit(s, r, bind(t, r))
		}
	}
	github := func(r *protocol.Request) { r.Authorization = f.request.Authorization }
	sameRelease := func(r *protocol.Request) {
		again := f.requestFor(t, idle, protocol.ModeActivate)
		r.Release, r.Images = again.Release, again.Images
	}
	requireStates(t, []stateCase{
		{"deploy over ssh", idle, admit(protocol.ModeDeploy), ""},
		{"rollback over ssh", idle, admit(protocol.ModeRollback), ""},
		{"activate over ssh", idle, admit(protocol.ModeActivate), ""},
		{"deploy from polling", polling, admit(protocol.ModeDeploy, github), ""},
		{"deploy reapplies a configuration", behind, admit(protocol.ModeDeploy, sameRelease), ""},
		{"owned", owned, admit(protocol.ModeDeploy), protocol.CodeOwned},
		{
			"open change", with(idle, func(s *state) { s.ConfigChange = change(3, nil) }),
			admit(protocol.ModeDeploy), protocol.CodeConfigOpen,
		},
		{"other epoch", idle, admit(protocol.ModeDeploy, func(r *protocol.Request) { r.Epoch = otherEpoch }), protocol.CodeStale},
		{"used generation", idle, admit(protocol.ModeDeploy, func(r *protocol.Request) { r.Generation = 6 }), protocol.CodeStale},
		{"skipped generation", idle, admit(protocol.ModeDeploy, func(r *protocol.Request) { r.Generation = 8 }), protocol.CodeStale},
		{"other state", idle, admit(protocol.ModeDeploy, func(r *protocol.Request) { r.ExpectedState = proofHash(1) }), protocol.CodeStale},
		{"ssh while polling", polling, admit(protocol.ModeDeploy), protocol.CodeNotPaused},
		{"polling while paused", idle, admit(protocol.ModeDeploy, github), protocol.CodePrecondition},
		{"rollback from polling", polling, admit(protocol.ModeRollback, github), protocol.CodePrecondition},
		{"activate from polling", polling, admit(protocol.ModeActivate, github), protocol.CodePrecondition},
		{"activate before a configuration applies", behind, admit(protocol.ModeActivate), protocol.CodePrecondition},
		{
			"activate another release", idle,
			admit(protocol.ModeActivate, func(r *protocol.Request) { r.Release = f.request.Release }), protocol.CodePrecondition,
		},
		{
			"activate other images", idle,
			admit(protocol.ModeActivate, func(r *protocol.Request) { r.Images = f.request.Images }), protocol.CodePrecondition,
		},
		{
			"activate replaces the observer", idle,
			admit(protocol.ModeActivate, func(r *protocol.Request) { r.Observer = f.request.Observer }), protocol.CodePrecondition,
		},
		{
			"deploy an older release", idle,
			admit(protocol.ModeDeploy, func(r *protocol.Request) { r.Release.Tag = "v0.9.8" }), protocol.CodePrecondition,
		},
		{
			"deploy the same tag with other bytes", idle,
			admit(protocol.ModeDeploy, func(r *protocol.Request) { r.Release.Tag = "v0.9.9" }), protocol.CodePrecondition,
		},
		{
			"roll back to a newer release", idle,
			admit(protocol.ModeRollback, func(r *protocol.Request) { r.Release.Tag = "v0.10.0" }), protocol.CodePrecondition,
		},
		{
			"roll back below the floor", idle,
			admit(protocol.ModeRollback, func(r *protocol.Request) { r.Release.Tag = "v0.9.7" }), protocol.CodePrecondition,
		},
		{
			"keep an observer that is not installed", idle, admit(protocol.ModeDeploy, func(r *protocol.Request) {
				r.Observer = protocol.Observer{Action: protocol.ObserverKeep}
			}), protocol.CodePrecondition,
		},
		{"invalid request", idle, func(s state) (state, error) {
			r := f.requestFor(t, s, protocol.ModeDeploy)
			b := bind(t, r)
			r.Target = "staging"
			return delivery.Admit(s, r, b)
		}, protocol.CodeInvalidRequest},
		{"binding of another request", idle, func(s state) (state, error) {
			r := f.requestFor(t, s, protocol.ModeDeploy)
			return delivery.Admit(s, r, with(bind(t, r), func(b *protocol.Binding) { b.RequestHash = proofHash(1) }))
		}, protocol.CodeInternal},
		{"binding of another generation", idle, func(s state) (state, error) {
			r := f.requestFor(t, s, protocol.ModeDeploy)
			return delivery.Admit(s, r, with(bind(t, r), func(b *protocol.Binding) { b.Generation++ }))
		}, protocol.CodeInternal},
	})
	if owned.Owner == nil || owned.Expectation.Generation != 7 || owned.Expectation.Revision != 9 {
		t.Errorf("Admit = %+v", owned)
	}
	if _, err := delivery.Admit(state{}, f.request, protocol.Binding{}); refusal(t, err) != protocol.CodeUnsafeState {
		t.Errorf("Admit to an invalid state = %v", err)
	}
}

func change(previous uint64, recovery *protocol.Binding) *protocol.ConfigChange {
	return &protocol.ConfigChange{
		ChangeID: changeID, PreviousRevision: previous, NextRevision: previous + 1, StartedAt: now, RecoveryBinding: recovery,
	}
}

func TestPollingTransitions(t *testing.T) {
	f := load(t)
	idle := f.idle()
	polling := with(idle, func(s *state) { s.Expectation.Paused = false })
	owned, _ := f.owned(t, protocol.ModeDeploy)
	policy := proofHash(50)
	pause := func(e protocol.UUID, revision uint64) func(state) (state, error) {
		return func(s state) (state, error) { return delivery.Pause(s, e, revision) }
	}
	resume := func(e protocol.UUID, revision uint64) func(state) (state, error) {
		return func(s state) (state, error) { return delivery.Resume(s, e, revision, policy) }
	}
	requireStates(t, []stateCase{
		{"pause", polling, pause(epoch, 9), ""},
		{"pause again", idle, pause(epoch, 9), ""},
		{"pause during a deployment", owned, pause(epoch, 9), ""},
		{"pause another epoch", polling, pause(otherEpoch, 9), protocol.CodeStale},
		{"pause another revision", polling, pause(epoch, 8), protocol.CodeStale},
		{"resume", idle, resume(epoch, 9), ""},
		{"resume another epoch", idle, resume(otherEpoch, 9), protocol.CodeStale},
		{"resume another revision", idle, resume(epoch, 10), protocol.CodeStale},
		{"resume while polling", polling, resume(epoch, 9), protocol.CodeNotPaused},
		{"resume with an owner", owned, resume(epoch, 9), protocol.CodeOwned},
		{"resume with a change", with(idle, func(s *state) { s.ConfigChange = change(3, nil) }), resume(epoch, 9), protocol.CodeConfigOpen},
		{
			"resume before a configuration applies",
			with(idle, func(s *state) { s.Expectation.Installed.AppliedConfigRevision = 2 }), resume(epoch, 9), protocol.CodePrecondition,
		},
	})
	resumed, err := delivery.Resume(idle, epoch, 9, policy)
	want := with(polling, func(s *state) { s.Expectation.Revision, s.Expectation.Installed.PolicyHash = 10, policy })
	if err != nil || !reflect.DeepEqual(resumed, want) {
		t.Errorf("Resume = %+v, %v", resumed, err)
	}
	paused, err := delivery.Pause(polling, epoch, 9)
	if err != nil || !reflect.DeepEqual(paused, with(idle, func(s *state) { s.Expectation.Revision = 10 })) {
		t.Errorf("Pause = %+v, %v", paused, err)
	}
	if held := delivery.Hold(polling); !reflect.DeepEqual(held, idle) || polling.Expectation.Paused {
		t.Errorf("Hold = %+v", held)
	}
	if held := delivery.Hold(owned); !reflect.DeepEqual(held, owned) {
		t.Errorf("Hold of a paused state = %+v", held)
	}
}

func TestConfigurationTransitions(t *testing.T) {
	f := load(t)
	idle := f.idle()
	owned, j := f.owned(t, protocol.ModeDeploy)
	other := with(j.Binding, func(b *protocol.Binding) { b.Generation++ })
	settled := with(owned, func(s *state) { s.Completion = f.completion(owned, protocol.TerminalSucceeded) })
	stoppedRepair := with(j, recovering(f.repair("v0.10.1"), quiesced, did(protocol.StepQuiesce)))
	begin := func(e protocol.UUID, revision, previous uint64, recovery *protocol.Binding) func(state) (state, error) {
		return func(s state) (state, error) {
			return delivery.BeginConfig(s, e, revision, *change(previous, recovery), &stoppedRepair)
		}
	}
	requireStates(t, []stateCase{
		{"begin", idle, begin(epoch, 9, 3, nil), ""},
		{"begin in recovery", owned, begin(epoch, 9, 3, &j.Binding), ""},
		{"begin in another epoch", idle, begin(otherEpoch, 9, 3, nil), protocol.CodeStale},
		{"begin at another revision", idle, begin(epoch, 8, 3, nil), protocol.CodeStale},
		{"begin from another configuration", idle, begin(epoch, 9, 2, nil), protocol.CodeStale},
		{"begin with a skipped revision", idle, func(s state) (state, error) {
			return delivery.BeginConfig(s, epoch, 9, with(*change(3, nil), func(c *protocol.ConfigChange) { c.NextRevision = 5 }), nil)
		}, protocol.CodeStale},
		{"begin while polling", with(idle, func(s *state) { s.Expectation.Paused = false }), begin(epoch, 9, 3, nil), protocol.CodeNotPaused},
		{"begin twice", with(idle, func(s *state) { s.ConfigChange = change(3, nil) }), begin(epoch, 9, 3, nil), protocol.CodeConfigOpen},
		{"ordinary change with an owner", owned, begin(epoch, 9, 3, nil), protocol.CodeOwned},
		{"recovery change without an owner", idle, begin(epoch, 9, 3, &j.Binding), protocol.CodeNotOwned},
		{"recovery change of another owner", owned, begin(epoch, 9, 3, &other), protocol.CodeNotOwned},
		{"recovery change after completion", settled, begin(epoch, 9, 3, &j.Binding), protocol.CodePrecondition},
	})

	open := with(idle, func(s *state) { s.ConfigChange = change(3, nil) })
	repairing := with(owned, func(s *state) { s.ConfigChange = change(3, &j.Binding) })
	finished := delivery.FinishedConfig{ChangeID: changeID, BundleHash: f.installed.BundleHash}
	finish := func(edits ...func(*delivery.FinishedConfig)) func(state) (state, error) {
		return func(s state) (state, error) {
			return delivery.FinishConfig(s, epoch, 9, with(finished, edits...), &stoppedRepair)
		}
	}
	inRecovery := func(c *delivery.FinishedConfig) { c.Recovery = ptr(j.Binding) }
	applied := func(c *delivery.FinishedConfig) { c.Applied = true }
	newBundle := func(c *delivery.FinishedConfig) { c.BundleCommit, c.BundleHash = ptr(newCommit), proofHash(60) }
	requireStates(t, []stateCase{
		{"finish", open, finish(), ""},
		{"finish applied", open, finish(applied), ""},
		{"finish with a bundle", open, finish(newBundle), ""},
		{"finish in recovery", repairing, finish(inRecovery), ""},
		{"finish without a change", idle, finish(), protocol.CodePrecondition},
		{"finish in another epoch", open, func(s state) (state, error) {
			return delivery.FinishConfig(s, otherEpoch, 9, finished, nil)
		}, protocol.CodeStale},
		{"finish at another revision", open, func(s state) (state, error) {
			return delivery.FinishConfig(s, epoch, 10, finished, nil)
		}, protocol.CodeStale},
		{"finish another change", open, finish(func(c *delivery.FinishedConfig) { c.ChangeID = otherEpoch }), protocol.CodeStale},
		{"finish an ordinary change as recovery", open, finish(inRecovery), protocol.CodeStale},
		{"finish a recovery change as ordinary", repairing, finish(), protocol.CodeStale},
		{"finish a recovery change as applied", repairing, finish(inRecovery, applied), protocol.CodePrecondition},
		{
			"finish with an unnamed bundle", open,
			finish(func(c *delivery.FinishedConfig) { c.BundleHash = proofHash(60) }), protocol.CodeDrift,
		},
		{
			"finish a change of another configuration", with(open, func(s *state) { s.ConfigChange = change(7, nil) }),
			finish(), protocol.CodeUnsafeState,
		},
	})

	for _, tc := range []struct {
		name string
		edit func(*delivery.FinishedConfig)
		want func(*protocol.Installed)
	}{
		{"unapplied", func(*delivery.FinishedConfig) {}, func(*protocol.Installed) {}},
		{"applied", applied, func(i *protocol.Installed) { i.AppliedConfigRevision = 4 }},
		{"bundle", newBundle, func(i *protocol.Installed) { i.BundleCommit, i.BundleHash = newCommit, proofHash(60) }},
	} {
		got, err := delivery.FinishConfig(open, epoch, 9, with(finished, tc.edit), nil)
		want := with(idle, func(s *state) {
			s.Expectation.Revision, s.Expectation.Installed.ConfigRevision = 10, 4
			tc.want(&s.Expectation.Installed)
		})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: FinishConfig = %+v, %v", tc.name, got, err)
		}
	}
	got, err := delivery.BeginConfig(idle, epoch, 9, *change(3, nil), nil)
	if err != nil || !reflect.DeepEqual(got, with(open, func(s *state) { s.Expectation.Revision = 10 })) {
		t.Errorf("BeginConfig = %+v, %v", got, err)
	}
}

func TestRepairChange_NeedsConsumersStoppedByALiveAttempt(t *testing.T) {
	f := load(t)
	owned, admitted := f.owned(t, protocol.ModeDeploy)
	open := with(owned, func(s *state) { s.ConfigChange = change(3, &admitted.Binding) })
	stopped := with(admitted, recovering(f.repair("v0.10.1"), quiesced, did(protocol.StepQuiesce)))
	for _, tc := range []struct {
		name string
		j    *journal
		code protocol.ErrorCode
	}{
		{"stopped", &stopped, ""},
		{"maintenance failed", ptr(with(stopped, func(j *journal) { j.MaintenanceFailed = true })), ""},
		{"return to the previous release", ptr(with(stopped, func(j *journal) { j.Recovery = ptr(f.returning()) })), ""},
		{"no journal", nil, protocol.CodeUnsafeState},
		{"another journal", ptr(with(stopped, func(j *journal) { j.Binding.Generation++ })), protocol.CodeUnsafeState},
		{"next attempt before its stop", ptr(with(stopped, did())), protocol.CodePrecondition},
		{"crashed attempt", ptr(with(stopped, cleaned(protocol.CleanupUnknown))), protocol.CodePrecondition},
		{"never claimed", ptr(with(stopped, func(j *journal) { j.Executor = nil })), protocol.CodePrecondition},
		{"step under way", ptr(with(stopped, pending(protocol.StepPrepare))), protocol.CodePrecondition},
		{"rendered", ptr(with(stopped, did(protocol.StepQuiesce, protocol.StepRender))), protocol.CodePrecondition},
		{"restore", ptr(with(stopped, func(j *journal) { j.Recovery = ptr(plain(protocol.ActionRestorePrevious)) })), protocol.CodePrecondition},
		{"first execution", ptr(with(admitted, running(protocol.PhaseQuiescent, quiesced, did(protocol.StepQuiesce)))), protocol.CodePrecondition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := delivery.BeginConfig(owned, epoch, 9, *change(3, &admitted.Binding), tc.j)
			if got := refusal(t, err); got != tc.code {
				t.Errorf("BeginConfig = %q, want %q", got, tc.code)
			}
			_, err = delivery.FinishConfig(open, epoch, 9, delivery.FinishedConfig{
				ChangeID: changeID, Recovery: &admitted.Binding, BundleHash: f.installed.BundleHash,
			}, tc.j)
			if got := refusal(t, err); got != tc.code {
				t.Errorf("FinishConfig = %q, want %q", got, tc.code)
			}
		})
	}
}

func (f fixture) completion(s state, outcome protocol.TerminalOutcome, edits ...func(*protocol.Installed)) *protocol.Completion {
	installed := s.Expectation.Installed
	if outcome == protocol.TerminalSucceeded || outcome == protocol.TerminalRepaired {
		installed = f.target(f.request)
	}
	return &protocol.Completion{Binding: *s.Owner, Installed: with(installed, edits...), Outcome: outcome, CommittedAt: now}
}

func (f fixture) ready(j journal, outcome protocol.TerminalOutcome) journal {
	j = with(j, running(protocol.PhaseReadyToCommit))
	switch outcome {
	case protocol.TerminalAborted:
		j.Recovery = ptr(plain(protocol.ActionAbortUnchanged))
	case protocol.TerminalRestored:
		j.Recovery = ptr(plain(protocol.ActionRestorePrevious))
	case protocol.TerminalRepaired:
		j.Recovery = &protocol.Recovery{
			Action: protocol.ActionSettleRepaired, EvidenceHash: proofHash(90), ProposedInstalled: ptr(f.target(f.request)),
		}
	}
	return j
}

func TestCommitAndRelease(t *testing.T) {
	f := load(t)
	owned, j := f.owned(t, protocol.ModeDeploy)
	behind := with(owned, func(s *state) { s.Expectation.Installed.AppliedConfigRevision = 2 })
	settled := with(owned, func(s *state) { s.Completion = f.completion(owned, protocol.TerminalSucceeded) })
	commit := func(outcome protocol.TerminalOutcome, edits ...func(*protocol.Installed)) func(state) (state, error) {
		return func(s state) (state, error) {
			c := f.completion(with(s, func(s *state) { s.Owner = &j.Binding }), outcome, edits...)
			return delivery.Commit(s, f.ready(j, outcome), *c)
		}
	}
	commitFrom := func(edits ...func(*journal)) func(state) (state, error) {
		return func(s state) (state, error) {
			return delivery.Commit(s, with(f.ready(j, protocol.TerminalSucceeded), edits...), *f.completion(s, protocol.TerminalSucceeded))
		}
	}
	otherRelease := func(i *protocol.Installed) { i.Release = f.request.Release }
	unapplied := func(i *protocol.Installed) { i.AppliedConfigRevision = 2 }
	newerControl := func(i *protocol.Installed) { i.PolicyHash, i.ToolchainHash = proofHash(61), proofHash(62) }
	release := func(s state) (state, error) { return delivery.Release(s, j.Binding) }
	cases := []stateCase{
		{"succeeded applies a configuration", behind, commit(protocol.TerminalSucceeded), ""},
		{"aborted keeps an unapplied configuration", behind, commit(protocol.TerminalAborted, newerControl), ""},
		{"restored applies a configuration", behind, commit(protocol.TerminalRestored, func(i *protocol.Installed) { i.AppliedConfigRevision = 3 }), ""},
		{"commit without an owner", f.idle(), commit(protocol.TerminalSucceeded), protocol.CodeNotOwned},
		{
			"commit another binding", with(owned, func(s *state) { s.Owner = ptr(with(j.Binding, func(b *protocol.Binding) { b.Generation++ })) }),
			commit(protocol.TerminalSucceeded), protocol.CodeNotOwned,
		},
		{
			"commit with an open change", with(owned, func(s *state) { s.ConfigChange = change(3, &j.Binding) }),
			commit(protocol.TerminalRepaired), protocol.CodeConfigOpen,
		},
		{"commit twice", settled, commit(protocol.TerminalSucceeded), protocol.CodePrecondition},
		{"commit another floor", owned, commit(protocol.TerminalSucceeded, func(i *protocol.Installed) { i.MinimumTag = "v0.10.0" }), protocol.CodeDrift},
		{"commit another configuration", owned, commit(protocol.TerminalSucceeded, func(i *protocol.Installed) { i.ConfigRevision = 4 }), protocol.CodeDrift},
		{"commit below the floor", owned, func(s state) (state, error) {
			ready := f.ready(j, protocol.TerminalRepaired)
			ready.Recovery.ProposedInstalled.Release.Tag = "v0.9.7"
			return delivery.Commit(s, ready, protocol.Completion{
				Binding: j.Binding, Installed: *ready.Recovery.ProposedInstalled, Outcome: protocol.TerminalRepaired, CommittedAt: now,
			})
		}, protocol.CodePrecondition},
		{"succeeded with an unapplied configuration", behind, commit(protocol.TerminalSucceeded, unapplied), protocol.CodeDrift},
		{"repaired with an unapplied configuration", behind, commit(protocol.TerminalRepaired, unapplied), protocol.CodeDrift},
		{"aborted with another release", owned, commit(protocol.TerminalAborted, otherRelease), protocol.CodeDrift},
		{"aborted with another observer", owned, commit(protocol.TerminalAborted, func(i *protocol.Installed) { i.Observer = nil }), protocol.CodeDrift},
		{"aborted applies a configuration", behind, commit(protocol.TerminalAborted, func(i *protocol.Installed) { i.AppliedConfigRevision = 3 }), protocol.CodeDrift},
		{"restored with another release", owned, commit(protocol.TerminalRestored, otherRelease), protocol.CodeDrift},
		{"unknown outcome", owned, commit("failed"), protocol.CodePrecondition},
		{"succeeded with another image", owned, commit(protocol.TerminalSucceeded, func(i *protocol.Installed) { i.Web = proofHash(63) }), protocol.CodeDrift},
		{"succeeded with other host files", owned, commit(protocol.TerminalSucceeded, func(i *protocol.Installed) { i.BundleHash = proofHash(63) }), protocol.CodeDrift},
		{"succeeded with another bundle commit", owned, commit(protocol.TerminalSucceeded, func(i *protocol.Installed) { i.BundleCommit = newCommit }), protocol.CodeDrift},
		{"succeeded with the old maintenance image", owned, commit(protocol.TerminalSucceeded, func(i *protocol.Installed) { i.Maintenance = f.installed.Maintenance }), protocol.CodeDrift},
		{"succeeded without the observer", owned, commit(protocol.TerminalSucceeded, func(i *protocol.Installed) { i.Observer = nil }), protocol.CodeDrift},
		{"repaired with another image than proposed", owned, commit(protocol.TerminalRepaired, func(i *protocol.Installed) { i.Web = proofHash(63) }), protocol.CodeDrift},
		{"journal that is not ready", owned, commitFrom(func(j *journal) { j.Phase = protocol.PhaseSmoke }), protocol.CodePrecondition},
		{"journal with a pending step", owned, commitFrom(pending(protocol.StepBanRemove)), protocol.CodePrecondition},
		{"journal without a live executor", owned, commitFrom(cleaned(protocol.CleanupRunning)), protocol.CodePrecondition},
		{"journal of a recovery", owned, commitFrom(func(j *journal) { j.Recovery = ptr(plain(protocol.ActionRestorePrevious)) }), protocol.CodePrecondition},
		{"committed journal without a completion", owned, commitFrom(func(j *journal) { j.Phase = protocol.PhaseCommitted }), protocol.CodeUnsafeState},
		{"release", settled, release, ""},
		{"release without an owner", f.idle(), release, protocol.CodeNotOwned},
		{"release without a completion", owned, release, protocol.CodePrecondition},
		{"release after another completion", with(owned, func(s *state) {
			s.Completion = ptr(with(*settled.Completion, func(c *protocol.Completion) { c.Binding.Generation = 6 }))
		}), release, protocol.CodePrecondition},
		{"release with an open change", with(settled, func(s *state) { s.ConfigChange = change(3, &j.Binding) }), release, protocol.CodeUnsafeState},
	}
	for _, outcome := range protocol.TerminalOutcomes() {
		cases = append(cases, stateCase{"commit " + string(outcome), owned, commit(outcome), ""})
	}
	requireStates(t, cases)

	got, err := commit(protocol.TerminalSucceeded)(owned)
	want := with(settled, func(s *state) {
		s.Expectation.Installed, s.Expectation.Revision = settled.Completion.Installed, 10
	})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Commit = %+v, %v", got, err)
	}
	released, err := release(got)
	if err != nil || !reflect.DeepEqual(released, with(want, func(s *state) { s.Owner = nil })) {
		t.Errorf("Release = %+v, %v", released, err)
	}
}

func TestStateTransitions_RefuseIntegerExhaustion(t *testing.T) {
	const last = protocol.MaxInteger
	f := load(t)
	idle := f.idle()
	owned, ownedJournal := f.owned(t, protocol.ModeDeploy)
	at := func(s state, revision uint64) state {
		return with(s, func(s *state) { s.Expectation.Revision = revision })
	}
	admit := func(s state) (state, error) {
		r := f.requestFor(t, s, protocol.ModeDeploy)
		return delivery.Admit(s, r, bind(t, r))
	}
	begin := func(s state) (state, error) {
		return delivery.BeginConfig(s, epoch, s.Expectation.Revision, *change(s.Expectation.Installed.ConfigRevision, nil), nil)
	}
	requireStates(t, []stateCase{
		{"last pause", at(idle, last-1), func(s state) (state, error) { return delivery.Pause(s, epoch, last-1) }, ""},
		{"pause", at(idle, last), func(s state) (state, error) { return delivery.Pause(s, epoch, last) }, protocol.CodePrecondition},
		{"resume", at(idle, last), func(s state) (state, error) {
			return delivery.Resume(s, epoch, last, proofHash(1))
		}, protocol.CodePrecondition},
		{"last begin", at(idle, last-3), begin, ""},
		{"begin that could not finish", at(idle, last-2), begin, protocol.CodePrecondition},
		{"begin the last configuration", with(idle, func(s *state) {
			s.Expectation.Installed.ConfigRevision = last
		}), func(s state) (state, error) {
			return delivery.BeginConfig(s, epoch, 9, *change(last, nil), nil)
		}, protocol.CodePrecondition},
		{"finish", with(at(idle, last), func(s *state) { s.ConfigChange = change(3, nil) }), func(s state) (state, error) {
			return delivery.FinishConfig(s, epoch, last, delivery.FinishedConfig{ChangeID: changeID, BundleHash: f.installed.BundleHash}, nil)
		}, protocol.CodePrecondition},
		{"commit", at(owned, last), func(s state) (state, error) {
			return delivery.Commit(s, f.ready(ownedJournal, protocol.TerminalAborted), *f.completion(s, protocol.TerminalAborted))
		}, protocol.CodePrecondition},
		{"admit without room to recover", at(idle, last-1), admit, protocol.CodePrecondition},
	})
	exhausted := with(idle, func(s *state) { s.Expectation.Generation = last })
	r := f.requestFor(t, idle, protocol.ModeDeploy)
	if _, err := delivery.Admit(exhausted, r, bind(t, r)); refusal(t, err) != protocol.CodePrecondition {
		t.Errorf("Admit after the last generation = %v", err)
	}
}
