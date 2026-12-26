package delivery_test

import (
	"reflect"
	"slices"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestAllowedActions(t *testing.T) {
	f := load(t)
	owned, admitted := f.owned(t, protocol.ModeDeploy)
	ended := with(admitted, running(protocol.PhaseFailed, cleaned(protocol.CleanupDone)))
	all := protocol.RecoveryActions()
	repair := []protocol.RecoveryAction{protocol.ActionSettleRepaired}
	other := with(*owned.Owner, func(b *protocol.Binding) { b.Generation++ })
	for _, tc := range []struct {
		name string
		s    protocol.DeliveryState
		j    protocol.Journal
		want []protocol.RecoveryAction
	}{
		{"untouched", owned, ended, all},
		{"stopped", owned, with(ended, quiesced), all[1:]},
		{"rendered", owned, with(ended, quiesced, func(j *journal) { j.RenderIntent = true }), repair},
		{"uncertain cleanup", owned, with(ended, cleaned(protocol.CleanupUnknown)), repair},
		{"open recovery change", with(owned, func(s *state) { s.ConfigChange = change(3, owned.Owner) }), ended, repair},
		{"repaired configuration", with(owned, func(s *state) { s.Expectation.Installed.ConfigRevision = 4 }), ended, repair},
		{"previous release below the floor", with(owned, func(s *state) { s.Expectation.Installed.MinimumTag = "v0.10.0" }), ended, repair},
		{"cleanup pending", owned, admitted, nil},
		{"not paused", with(owned, func(s *state) { s.Expectation.Paused = false }), ended, nil},
		{"no owner", f.idle(), ended, nil},
		{"another owner", with(owned, func(s *state) { s.Owner = &other }), ended, nil},
		{"completed", with(owned, func(s *state) { s.Completion = f.completion(owned, protocol.TerminalAborted) }), ended, nil},
		{"ordinary change", with(owned, func(s *state) { s.ConfigChange = change(3, nil) }), ended, nil},
	} {
		s, j := clone(t, tc.s), clone(t, tc.j)
		if got := delivery.AllowedActions(tc.s, tc.j); !slices.Equal(got, tc.want) {
			t.Errorf("%s: AllowedActions = %v, want %v", tc.name, got, tc.want)
		}
		if !reflect.DeepEqual(tc.s, s) || !reflect.DeepEqual(tc.j, j) {
			t.Errorf("%s: the input changed", tc.name)
		}
	}
}

func TestView(t *testing.T) {
	f := load(t)
	owned, admitted := f.owned(t, protocol.ModeDeploy)
	failed := with(admitted, running(protocol.PhaseFailed, cleaned(protocol.CleanupUnknown), func(j *journal) {
		j.Outcome, j.MaintenanceFailed = protocol.OutcomeUnknown, true
		j.Request.Authorization = f.request.Authorization
	}))
	status := func(s state, edits ...func(*protocol.Status)) protocol.Status {
		return with(protocol.Status{
			Schema: protocol.SchemaVersion, ObservedAt: now, ExpectedState: hash(t, s.Expectation),
			Expectation: s.Expectation, Operation: s.Owner,
		}, edits...)
	}
	open := with(f.idle(), func(s *state) { s.ConfigChange = change(3, nil) })
	operation := func(tag protocol.Tag, phase protocol.Phase, outcome protocol.Outcome, cleanup protocol.Cleanup) func(*protocol.Status) {
		return func(v *protocol.Status) {
			v.DesiredTag, v.Phase, v.Outcome, v.Cleanup = &tag, &phase, &outcome, &cleanup
		}
	}
	other := with(admitted, func(j *journal) { j.Binding.DeploymentID = otherEpoch })
	restoring := with(admitted, recovering(plain(protocol.ActionRestorePrevious)))
	repairing := with(admitted, recovering(f.repair("v0.10.1")))
	ongoing := protocol.OutcomeInProgress
	for _, tc := range []struct {
		name string
		s    state
		j    *journal
		want protocol.Status
	}{
		{"idle", f.idle(), nil, status(f.idle())},
		{"released", f.idle(), &admitted, status(f.idle())},
		{"open change", open, nil, status(open, func(v *protocol.Status) { v.ConfigChange = ptr(changeID) })},
		{"unreadable journal", owned, nil, status(owned)},
		{"mismatched journal", owned, &other, status(owned)},
		{"admitted", owned, &admitted, status(owned, operation("v0.10.0", protocol.PhaseAdmitted, ongoing, protocol.CleanupPending))},
		{
			"failed", owned, &failed, status(owned, operation("v0.10.0", protocol.PhaseFailed, protocol.OutcomeUnknown, protocol.CleanupUnknown),
				func(v *protocol.Status) { v.MaintenanceFailed, v.WorkflowRunID = true, ptr(protocol.ID(404)) }),
		},
		{"restoring", owned, &restoring, status(owned, operation("v0.9.9", protocol.PhaseRecovering, ongoing, protocol.CleanupPending))},
		{"repairing", owned, &repairing, status(owned, operation("v0.10.1", protocol.PhaseRecovering, ongoing, protocol.CleanupPending))},
	} {
		before := clone(t, tc.s)
		got, err := delivery.View(tc.s, tc.j, now)
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if !reflect.DeepEqual(clone(t, got), tc.want) {
			t.Errorf("%s: View = %+v\nwant %+v", tc.name, got, tc.want)
		}
		if !reflect.DeepEqual(tc.s, before) {
			t.Errorf("%s: the input changed", tc.name)
		}
	}
	if _, err := delivery.View(state{}, nil, now); refusal(t, err) != protocol.CodeUnsafeState {
		t.Errorf("View of an invalid state = %v", err)
	}
}
