package admission_test

import (
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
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
		{"open repair change", protocol.CodeConfigOpen, func(f *state.Fence, _ *protocol.Journal) {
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

func TestCheckProposal(t *testing.T) {
	type input struct {
		x       *fixture
		j       *protocol.Journal
		r       *protocol.Recovery
		e       *admission.Evidence
		tracked protocol.Tag
	}
	returning := func(in *input) {
		in.r.ProposedInstalled = put(in.j.Previous)
		in.e = nil
	}
	rollback := func(in *input) {
		in.r.ProposedInstalled.Release.Tag, in.e.Release.Tag = "v0.9.8", "v0.9.8"
		in.e.Publication, in.e.RollbackEvidence = nil, put(digest("c"))
	}
	for _, tc := range []struct {
		name string
		code protocol.ErrorCode
		edit func(*input)
	}{
		{"proved release", "", func(*input) {}},
		{"proved older release", "", rollback},
		{"host files of the evidence", "", func(in *input) {
			in.r.ProposedInstalled.BundleHash, in.e.BundleHash = digest("8"), digest("8")
		}},
		{"previous release without evidence", "", returning},
		{"restoring without evidence", "", func(in *input) {
			*in.r = protocol.Recovery{Action: protocol.ActionRestorePrevious, EvidenceHash: digest("6")}
			in.e = nil
		}},
		{"unchanged host with a denied release", "", func(in *input) {
			*in.r = protocol.Recovery{Action: protocol.ActionAbortUnchanged, EvidenceHash: digest("6")}
			in.x.policy.DeniedCommits = []protocol.SHA{in.j.Previous.Release.SourceCommit}
		}},
		{"denied previous release", protocol.CodeEvidenceRefused, func(in *input) {
			returning(in)
			in.x.policy.DeniedCommits = []protocol.SHA{in.j.Previous.Release.SourceCommit}
		}},
		{"restoring a denied image", protocol.CodeEvidenceRefused, func(in *input) {
			*in.r = protocol.Recovery{Action: protocol.ActionRestorePrevious, EvidenceHash: digest("6")}
			in.x.policy.DeniedDigests = []protocol.Hash{in.j.Previous.Web}
		}},
		{"denied image", protocol.CodeEvidenceRefused, func(in *input) {
			in.x.policy.DeniedDigests = []protocol.Hash{in.r.ProposedInstalled.Server}
		}},
		{"denied publication run", protocol.CodeEvidenceRefused, func(in *input) {
			in.x.policy.DeniedRuns = []protocol.ID{in.e.Publication.RunID}
		}},
		{"no evidence", protocol.CodeEvidenceRefused, func(in *input) { in.e = nil }},
		{"no proposal", protocol.CodeInvalidRequest, func(in *input) { in.r.ProposedInstalled = nil }},
		{"another release", protocol.CodeEvidenceRefused, func(in *input) { in.e.Release.ReleaseID++ }},
		{"another image", protocol.CodeEvidenceRefused, func(in *input) { in.e.Images.Web.AMD64Digest = digest("f") }},
		{"another observer", protocol.CodeEvidenceRefused, func(in *input) { in.r.ProposedInstalled.Observer = nil }},
		{"unenrolled host files", protocol.CodeEvidenceRefused, func(in *input) { in.r.ProposedInstalled.BundleHash = digest("8") }},
		{"modern release without publication", protocol.CodeEvidenceRefused, func(in *input) { in.e.Publication = nil }},
		{"older release without rollback evidence", protocol.CodeEvidenceRefused, func(in *input) {
			rollback(in)
			in.e.RollbackEvidence = nil
		}},
		{"newer release with rollback evidence", protocol.CodeEvidenceRefused, func(in *input) { in.e.RollbackEvidence = put(digest("c")) }},
		{"schema floor above the tracked floor", protocol.CodePrecondition, func(in *input) { in.tracked = "v0.9.7" }},
		{"old evidence", protocol.CodeEvidenceUnavailable, func(in *input) { in.e.OldestRead = in.x.now.Add(-121 * time.Second) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			j := x.own()
			i := x.state.Expectation.Installed
			i.Release = x.request.Release
			i.Server, i.Web, i.Caddy = x.request.Images.Server.AMD64Digest, x.request.Images.Web.AMD64Digest, x.request.Images.Caddy.AMD64Digest
			i.Observer = x.request.Observer.Image
			e := x.evidenceFor(x.request)
			in := input{x, &j, &protocol.Recovery{Action: protocol.ActionSettleRepaired, EvidenceHash: digest("6"), ProposedInstalled: &i}, &e, "v0.10.0"}
			tc.edit(&in)
			err := x.deps().CheckProposal(x.state, j, *in.r, in.tracked, in.e)
			if tc.code == "" {
				must(t, err)
				return
			}
			wantCode(t, err, tc.code)
		})
	}
}
