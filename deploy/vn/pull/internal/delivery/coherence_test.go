package delivery_test

import (
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestCoherent(t *testing.T) {
	f := load(t)
	s, j := f.owned(t, protocol.ModeDeploy)
	done := with(s, func(s *state) { s.Completion = f.completion(*s, protocol.TerminalSucceeded) })
	at := func(phase protocol.Phase) *journal { return ptr(with(j, func(j *journal) { j.Phase = phase })) }
	other := with(j, func(j *journal) { j.Binding.DeploymentID = "0000000a-0000-4000-8000-00000000000a" })
	open := func(from state, c *protocol.ConfigChange) state {
		return with(from, func(s *state) { s.ConfigChange = c })
	}
	for _, tc := range []struct {
		name string
		s    state
		j    *journal
		want bool
	}{
		{"idle", f.idle(), nil, true},
		{"ordinary change", open(f.idle(), change(3, nil)), nil, true},
		{"unfinished operation", s, &j, true},
		{"repair change", open(s, change(3, &j.Binding)), at(protocol.PhaseRecovering), true},
		{"completion before its journal write", done, at(protocol.PhaseReadyToCommit), true},
		{"committed operation", done, at(protocol.PhaseCommitted), true},
		{"released soon", done, at(protocol.PhaseComplete), true},

		{"no journal", s, nil, false},
		{"journal of another operation", s, &other, false},
		{"committed journal without a completion", s, at(protocol.PhaseCommitted), false},
		{"complete journal without a completion", s, at(protocol.PhaseComplete), false},
		{"completion beside a running journal", done, at(protocol.PhaseSmoke), false},
		{"completion beside a failed journal", done, at(protocol.PhaseFailed), false},
		{"completion beside a recovering journal", done, at(protocol.PhaseRecovering), false},
		{"open change beside a completion", open(done, change(3, &j.Binding)), at(protocol.PhaseCommitted), false},
		{"ordinary change beside an owner", open(s, change(3, nil)), &j, false},
		{"change of another operation", open(s, change(3, &other.Binding)), &j, false},
		{"repair change without an owner", open(f.idle(), change(3, &j.Binding)), nil, false},
		{"change of another revision", open(f.idle(), change(7, nil)), nil, false},
		{"repair change of another revision", open(s, change(7, &j.Binding)), at(protocol.PhaseRecovering), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := delivery.Coherent(tc.s, tc.j); got != tc.want {
				t.Fatalf("Coherent = %t, want %t", got, tc.want)
			}
			if tc.want || tc.j == nil {
				return
			}
			if actions := delivery.AllowedActions(tc.s, *tc.j); actions != nil {
				t.Errorf("AllowedActions = %v", actions)
			}
		})
	}
}

func TestTransitions_RefuseAContradictoryState(t *testing.T) {
	f := load(t)
	s, j := f.owned(t, protocol.ModeDeploy)
	done := with(s, func(s *state) { s.Completion = f.completion(*s, protocol.TerminalSucceeded) })
	for name, bad := range map[string]state{
		"open change beside a completion": with(done, func(s *state) { s.ConfigChange = change(3, &j.Binding) }),
		"ordinary change beside an owner": with(s, func(s *state) { s.ConfigChange = change(3, nil) }),
		"change of another revision":      with(f.idle(), func(s *state) { s.ConfigChange = change(7, nil) }),
		"repair change without an owner":  with(f.idle(), func(s *state) { s.ConfigChange = change(3, &j.Binding) }),
	} {
		revision := bad.Expectation.Revision
		for transition, call := range map[string]func() (state, error){
			"admit":  func() (state, error) { return delivery.Admit(bad, j.Request, j.Binding) },
			"resume": func() (state, error) { return delivery.Resume(bad, epoch, revision, proofHash(1)) },
			"begin":  func() (state, error) { return delivery.BeginConfig(bad, epoch, revision, *change(3, nil), nil) },
			"finish": func() (state, error) {
				return delivery.FinishConfig(bad, epoch, revision, delivery.FinishedConfig{ChangeID: changeID}, nil)
			},
			"commit":  func() (state, error) { return delivery.Commit(bad, j, *f.completion(s, protocol.TerminalSucceeded)) },
			"release": func() (state, error) { return delivery.Release(bad, j.Binding) },
		} {
			if _, err := call(); refusal(t, err) != protocol.CodeUnsafeState {
				t.Errorf("%s: %s = %v, want unsafe_state", name, transition, err)
			}
		}
		if _, err := delivery.Pause(bad, epoch, revision); err != nil {
			t.Errorf("%s: pause = %v", name, err)
		}
	}
}
