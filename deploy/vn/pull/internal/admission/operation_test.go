package admission_test

import (
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func ownedFence(t *testing.T) (*fixture, state.Fence, protocol.Journal) {
	t.Helper()
	x := newFixture(t)
	j := x.own()
	x.seed(x.ownerOperation("deploy"))
	return x, x.fence(), j
}

func TestCheckOwner(t *testing.T) {
	recovery := func(j *protocol.Journal) {
		j.Phase = protocol.PhaseRecovering
		j.Recovery = &protocol.Recovery{Action: protocol.ActionRestorePrevious, EvidenceHash: digest("6")}
	}
	for _, tc := range []struct {
		name string
		code protocol.ErrorCode
		edit func(*state.Fence, *protocol.Journal)
	}{
		{"owner", "", func(*state.Fence, *protocol.Journal) {}},
		{"recovery with its tag", "", func(f *state.Fence, j *protocol.Journal) {
			recovery(j)
			f.Operation.Tag = "v0.9.9"
		}},
		{"recovery with the first tag", protocol.CodeUnsafeState, func(_ *state.Fence, j *protocol.Journal) { recovery(j) }},
		{"no enrollment", protocol.CodeNotEnrolled, func(f *state.Fence, _ *protocol.Journal) { f.Delivery = nil }},
		{"another owner", protocol.CodeNotOwned, func(_ *state.Fence, j *protocol.Journal) { j.Binding.Generation++ }},
		{"released", protocol.CodeNotOwned, func(f *state.Fence, _ *protocol.Journal) { f.Delivery.Owner = nil }},
		{"no operation", protocol.CodeUnsafeState, func(f *state.Fence, _ *protocol.Journal) { f.Operation = nil }},
		{"another token", protocol.CodeUnsafeState, func(f *state.Fence, _ *protocol.Journal) { f.Operation.ID = "x" }},
		{"another kind", protocol.CodeUnsafeState, func(f *state.Fence, _ *protocol.Journal) { f.Operation.Kind = "activate" }},
		{"incoherent journal", protocol.CodeUnsafeState, func(_ *state.Fence, j *protocol.Journal) { j.Phase = protocol.PhaseCommitted }},
		{"open repair change", "", func(f *state.Fence, _ *protocol.Journal) {
			f.Delivery.ConfigChange = openChange()
			f.Delivery.ConfigChange.RecoveryBinding = f.Delivery.Owner
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, f, j := ownedFence(t)
			tc.edit(&f, &j)
			err := admission.CheckOwner(f, j)
			if tc.code == "" {
				must(t, err)
				return
			}
			wantCode(t, err, tc.code)
		})
	}
}

func TestReleaseOwner(t *testing.T) {
	settle := func(x *fixture, f *state.Fence, j *protocol.Journal) {
		x.complete()
		f.Delivery.Completion = x.state.Completion
		j.Phase, j.Outcome, j.Cleanup = protocol.PhaseCommitted, protocol.OutcomeSucceeded, protocol.CleanupDone
	}
	t.Run("clears the owner and its operation together", func(t *testing.T) {
		x, f, j := ownedFence(t)
		settle(x, &f, &j)
		must(t, x.deps().Store.UpdateFence(t.Context(), func(now *state.Fence) error {
			now.Delivery.Completion = f.Delivery.Completion
			return admission.ReleaseOwner(now, j)
		}))
		if after := x.fence(); after.Delivery.Owner != nil || after.Operation != nil || after.Delivery.Completion == nil {
			t.Errorf("fence = %+v, %+v", after.Operation, after.Delivery)
		}
		if got := x.traced("write fence.json"); len(got) != 1 {
			t.Errorf("fence writes = %d, want 1", len(got))
		}
	})
	t.Run("keeps a host operation", func(t *testing.T) {
		x, f, j := ownedFence(t)
		settle(x, &f, &j)
		f.Operation.ID, f.Operation.Kind = "other", "account_delete"
		must(t, admission.ReleaseOwner(&f, j))
		if f.Delivery.Owner != nil || f.Operation == nil {
			t.Errorf("fence = %+v, %+v", f.Operation, f.Delivery)
		}
	})
	for name, edit := range map[string]func(*state.Fence, *protocol.Journal){
		"no completion":      func(f *state.Fence, _ *protocol.Journal) { f.Delivery.Completion = nil },
		"unsettled journal":  func(_ *state.Fence, j *protocol.Journal) { j.Phase = protocol.PhaseReadyToCommit },
		"unfinished cleanup": func(_ *state.Fence, j *protocol.Journal) { j.Cleanup = protocol.CleanupUnknown },
	} {
		t.Run(name, func(t *testing.T) {
			x, f, j := ownedFence(t)
			settle(x, &f, &j)
			edit(&f, &j)
			wantCode(t, admission.ReleaseOwner(&f, j), protocol.CodePrecondition)
			if f.Delivery.Owner == nil || f.Operation == nil {
				t.Error("a refusal released the owner")
			}
		})
	}
}

func (x *fixture) keepDeniedMaintenance(j *protocol.Journal) {
	kept := protocol.ObserverState{Tag: "v0.9.10", SourceCommit: "abababababababababababababababababababab", Digest: digest("4")}
	x.state.Expectation.Installed.Maintenance, j.Previous.Maintenance = kept, kept
	x.policy.DeniedCommits = []protocol.SHA{kept.SourceCommit}
}

func TestRecover_AcceptsWhatAdmissionAccepts(t *testing.T) {
	type input struct {
		x       *fixture
		j       *protocol.Journal
		r       *protocol.Recovery
		e       *delivery.Evidence
		tracked protocol.Tag
	}
	returning := func(in *input) {
		in.r.ProposedInstalled = put(in.j.Previous)
		in.e = nil
	}
	restoring := func(in *input) {
		*in.r = protocol.Recovery{Action: protocol.ActionRestorePrevious, EvidenceHash: digest("6")}
		in.e = nil
	}
	older := func(in *input) {
		in.e.Release.Tag, in.e.Publication, in.e.RollbackEvidence = "v0.9.8", nil, put(digest("c"))
		in.r.ProposedInstalled.Release, in.r.ProposedInstalled.Maintenance = in.e.Release, in.j.Previous.Maintenance
	}
	for _, tc := range []struct {
		name string
		code protocol.ErrorCode
		edit func(*input)
	}{
		{"proved release", "", func(*input) {}},
		{"proved older release", "", older},
		{"enrolled host files", "", func(in *input) {
			in.r.ProposedInstalled.BundleHash, in.r.ProposedInstalled.BundleCommit = in.j.Previous.BundleHash, in.j.Previous.BundleCommit
		}},
		{"previous release without evidence", "", returning},
		{"restoring without evidence", "", restoring},
		{"unchanged host with a denied release", "", func(in *input) {
			*in.r = protocol.Recovery{Action: protocol.ActionAbortUnchanged, EvidenceHash: digest("6")}
			in.x.policy.DeniedCommits = []protocol.SHA{in.j.Previous.Release.SourceCommit}
		}},
		{"denied previous release", protocol.CodeEvidenceRefused, func(in *input) {
			returning(in)
			in.x.policy.DeniedCommits = []protocol.SHA{in.j.Previous.Release.SourceCommit}
		}},
		{"restoring beside a denied maintenance image", protocol.CodeEvidenceRefused, func(in *input) {
			restoring(in)
			in.x.keepDeniedMaintenance(in.j)
		}},
		{"returning without the denied maintenance image", "", func(in *input) {
			in.x.keepDeniedMaintenance(in.j)
			back := in.j.Previous
			back.Maintenance = protocol.ObserverState{Tag: back.Release.Tag, SourceCommit: back.Release.SourceCommit, Digest: back.Caddy}
			in.r.ProposedInstalled, in.e = &back, nil
		}},
		{"older release that migrates above the tracked floor", protocol.CodePrecondition, func(in *input) {
			older(in)
			in.r.Migrate, in.tracked = true, "v0.9.7"
		}},
		{"no evidence", protocol.CodeEvidenceRefused, func(in *input) { in.e = nil }},
		{"no proposal", protocol.CodeInvalidRequest, func(in *input) { in.r.ProposedInstalled = nil }},
		{"host files of another commit", protocol.CodeEvidenceRefused, func(in *input) {
			in.r.ProposedInstalled.BundleHash, in.e.BundleHash = digest("8"), digest("8")
			in.r.ProposedInstalled.BundleCommit = in.j.Previous.BundleCommit
		}},
		{"maintenance image of the previous release", protocol.CodeEvidenceRefused, func(in *input) {
			in.r.ProposedInstalled.Maintenance = in.j.Previous.Maintenance
		}},
		{"old evidence", protocol.CodeEvidenceUnavailable, func(in *input) { in.e.OldestRead = in.x.now.Add(-121 * time.Second) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			j := x.own()
			j.Phase, j.Outcome, j.Cleanup = protocol.PhaseFailed, protocol.OutcomeFailed, protocol.CleanupDone
			e := x.evidenceFor(x.request)
			x.evidence.known = map[protocol.SHA]protocol.Versions{
				j.Previous.Release.SourceCommit: e.Known, e.Release.SourceCommit: e.Known,
			}
			i := e.Installs(x.policy, protocol.ModeDeploy, x.state.Expectation.Installed)
			in := input{x, &j, &protocol.Recovery{Action: protocol.ActionSettleRepaired, EvidenceHash: digest("6"), ProposedInstalled: &i}, &e, "v0.10.0"}
			tc.edit(&in)
			_, err := x.deps().Recover(t.Context(), x.state, j, x.state.Expectation.Revision, *in.r, in.tracked, in.e)
			if tc.code == "" {
				must(t, err)
				return
			}
			wantCode(t, err, tc.code)
		})
	}
}
