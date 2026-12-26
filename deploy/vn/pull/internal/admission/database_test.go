package admission_test

import (
	"io"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestAdmit_ComparesTheReleaseWithTheLiveDatabase(t *testing.T) {
	type ids = []protocol.ID
	for _, tc := range []struct {
		name    string
		code    protocol.ErrorCode
		prepare func(*fixture)
	}{
		{"rollback on its own schema", "", rollback},
		{"rollback below an earlier migration", protocol.CodePrecondition, func(x *fixture) {
			rollback(x)
			x.host.live.Migrations = ids{1, 2, 4, 5}
		}},
		{"rollback below an earlier document version", protocol.CodePrecondition, func(x *fixture) {
			rollback(x)
			x.host.live.Documents = ids{1, 4}
		}},
		{"rollback to a release with an unapplied migration", protocol.CodePrecondition, func(x *fixture) {
			rollback(x)
			x.host.live.Migrations = ids{1, 2}
		}},
		{"rollback without an answer", protocol.CodeEvidenceUnavailable, func(x *fixture) {
			rollback(x)
			x.host.liveErr = io.ErrUnexpectedEOF
		}},
		{"rollback with an empty answer", protocol.CodeEvidenceUnavailable, func(x *fixture) {
			rollback(x)
			x.host.live = protocol.Versions{}
		}},
		{"deployment with a migration to apply", "", func(x *fixture) { x.host.live.Migrations = ids{1, 2} }},
		{"deployment that lacks an applied migration", protocol.CodePrecondition, func(x *fixture) { x.host.live.Migrations = ids{1, 2, 3} }},
		{"deployment that cannot read a stored document", protocol.CodePrecondition, func(x *fixture) { x.host.live.Documents = ids{9} }},
		{"activation starts nothing", "", func(x *fixture) {
			x.installedRequest(protocol.ModeActivate)
			x.host.liveErr = io.ErrUnexpectedEOF
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			tc.prepare(x)
			x.seed()
			_, err := admission.Admit(t.Context(), x.deps(), x.request)
			if tc.code == "" {
				must(t, err)
				if x.request.Mode != protocol.ModeActivate {
					x.wantOrder("lock bundle", "lock delivery", "read database", "write journal.json", "write fence.json", "unlock delivery")
				}
				return
			}
			wantCode(t, err, tc.code)
			x.wantUntouched()
		})
	}
}

func TestRecover_MeasuresTheDatabase(t *testing.T) {
	versions := protocol.Versions{Migrations: []protocol.ID{1, 2, 4}, Documents: []protocol.ID{1, 2, 3}}
	newer := protocol.Versions{Migrations: []protocol.ID{1, 2, 4, 5}, Documents: []protocol.ID{1, 2, 3}}
	for _, tc := range []struct {
		name   string
		action protocol.RecoveryAction
		code   protocol.ErrorCode
		edit   func(*fixture)
		reads  int
	}{
		{"restore", protocol.ActionRestorePrevious, "", func(*fixture) {}, 1},
		{"repair", protocol.ActionSettleRepaired, "", func(*fixture) {}, 1},
		{"abort", protocol.ActionAbortUnchanged, "", func(x *fixture) { x.host.liveErr = io.ErrUnexpectedEOF }, 0},
		{"restore on a newer schema", protocol.ActionRestorePrevious, protocol.CodePrecondition, func(x *fixture) { x.host.live = newer }, 1},
		{"repair on a newer schema", protocol.ActionSettleRepaired, protocol.CodePrecondition, func(x *fixture) { x.host.live = newer }, 1},
		{"no answer", protocol.ActionSettleRepaired, protocol.CodeEvidenceUnavailable, func(x *fixture) { x.host.liveErr = io.ErrUnexpectedEOF }, 1},
		{"unknown source", protocol.ActionSettleRepaired, protocol.CodeEvidenceRefused, func(x *fixture) { x.evidence.known = nil }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			j := x.own()
			j.Phase, j.Outcome, j.Cleanup = protocol.PhaseFailed, protocol.OutcomeFailed, protocol.CleanupDone
			x.evidence.known = map[protocol.SHA]protocol.Versions{j.Previous.Release.SourceCommit: versions}
			r := protocol.Recovery{Action: tc.action, EvidenceHash: digest("6")}
			if tc.action == protocol.ActionSettleRepaired {
				r.ProposedInstalled = put(j.Previous)
			}
			tc.edit(x)
			_, err := x.deps().Recover(t.Context(), x.state, j, x.state.Expectation.Revision, r, "v0.10.0", nil)
			if tc.code == "" {
				must(t, err)
			} else {
				wantCode(t, err, tc.code)
			}
			if got := len(x.traced("read ")); got != tc.reads {
				t.Errorf("reads of the database = %d, want %d", got, tc.reads)
			}
		})
	}
}

func TestBegin_MeasuresTheDatabaseForEachStepThatNeedsIt(t *testing.T) {
	x := newFixture(t)
	j := x.own()
	j.Executor = &protocol.Executor{BootID: "0000000e-0000-4000-8000-00000000000e", InvocationID: "1"}
	x.evidence.known = map[protocol.SHA]protocol.Versions{x.request.Release.SourceCommit: x.host.live}
	x.host.liveErr = io.ErrUnexpectedEOF
	x.seed(x.ownerOperation("deploy"))
	_, err := x.deps().Begin(t.Context(), j, protocol.StepPrepare, nil)
	must(t, err)
	if got := x.traced("read "); len(got) != 0 {
		t.Errorf("prepare read %v", got)
	}
	j.Phase, j.Proofs = protocol.PhaseMaintenanceProved, []protocol.Hash{digest("1")}
	_, err = x.deps().Begin(t.Context(), j, protocol.StepHostApply, nil)
	wantCode(t, err, protocol.CodeEvidenceUnavailable)
	x.host.liveErr = nil
	_, err = x.deps().Begin(t.Context(), j, protocol.StepHostApply, nil)
	must(t, err)
	x.host.live = protocol.Versions{Migrations: []protocol.ID{1, 2, 3, 4}}
	_, err = x.deps().Begin(t.Context(), j, protocol.StepHostApply, nil)
	wantCode(t, err, protocol.CodePrecondition)
	if got := x.traced("read "); len(got) != 3 {
		t.Errorf("reads = %v, want one for each call", got)
	}
}

func TestBegin_StopsTheConsumersBesideTheOpenChangeOfItsRepair(t *testing.T) {
	x := newFixture(t)
	j := x.recoveringOwner()
	j.FinishedSteps, j.QuiesceIntent, j.RenderIntent = []protocol.Step{}, false, false
	x.evidence.known = map[protocol.SHA]protocol.Versions{j.Previous.Release.SourceCommit: x.host.live}
	x.state.ConfigChange = openChange()
	x.state.ConfigChange.RecoveryBinding = x.state.Owner
	x.seed(strings.Replace(x.ownerOperation("deploy"), "v0.10.0", "v0.9.9", 1))
	begun, err := x.deps().Begin(t.Context(), j, protocol.StepQuiesce, nil)
	must(t, err)
	stopped, err := delivery.Finish(begun, protocol.PhaseRecovering, nil)
	must(t, err)
	stopped.Proofs = []protocol.Hash{digest("1")}
	_, err = x.deps().Begin(t.Context(), stopped, protocol.StepRender, nil)
	wantCode(t, err, protocol.CodeConfigOpen)
	x.state.ConfigChange = nil
	x.seed(strings.Replace(x.ownerOperation("deploy"), "v0.10.0", "v0.9.9", 1))
	_, err = x.deps().Begin(t.Context(), stopped, protocol.StepRender, nil)
	must(t, err)
	x.seed(x.ownerOperation("rollback"))
	_, err = x.deps().Begin(t.Context(), stopped, protocol.StepRender, nil)
	wantCode(t, err, protocol.CodeUnsafeState)
}

func TestDatabaseRead_CountsAgainstTheAgeOfTheEvidence(t *testing.T) {
	slow := func(x *fixture) { x.host.onVersions = func() { x.now = x.now.Add(91 * time.Second) } }
	t.Run("admission", func(t *testing.T) {
		x := newFixture(t).seed()
		slow(x)
		wantCode(t, admitOnce(x), protocol.CodeEvidenceUnavailable)
		x.wantUntouched()
	})
	t.Run("recovery", func(t *testing.T) {
		x := newFixture(t)
		j := x.own()
		j.Phase, j.Outcome, j.Cleanup = protocol.PhaseFailed, protocol.OutcomeFailed, protocol.CleanupDone
		e := x.evidenceFor(x.request)
		x.evidence.known = map[protocol.SHA]protocol.Versions{e.Release.SourceCommit: e.Known}
		i := e.Installs(x.policy, protocol.ModeDeploy, x.state.Expectation.Installed)
		r := protocol.Recovery{Action: protocol.ActionSettleRepaired, EvidenceHash: digest("6"), ProposedInstalled: &i}
		slow(x)
		_, err := x.deps().Recover(t.Context(), x.state, j, x.state.Expectation.Revision, r, "v0.10.0", &e)
		wantCode(t, err, protocol.CodeEvidenceUnavailable)
	})
}
