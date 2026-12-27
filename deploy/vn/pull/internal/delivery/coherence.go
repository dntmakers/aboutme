package delivery

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

func Contradictory(s protocol.DeliveryState) bool {
	change := s.ConfigChange
	if change == nil {
		return false
	}
	return change.PreviousRevision != s.Expectation.Installed.ConfigRevision ||
		!same(change.RecoveryBinding, s.Owner) ||
		s.Owner != nil && completed(s, *s.Owner)
}

func Coherent(s protocol.DeliveryState, j *protocol.Journal) bool {
	if Contradictory(s) {
		return false
	}
	if s.Owner == nil {
		return true
	}
	if j == nil || j.Binding != *s.Owner {
		return false
	}
	return agrees(j.Phase, completed(s, j.Binding))
}

func agrees(phase protocol.Phase, completed bool) bool {
	settled := phase == protocol.PhaseCommitted || phase == protocol.PhaseComplete
	if completed {
		return settled || phase == protocol.PhaseReadyToCommit
	}
	return !settled
}
