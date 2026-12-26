package delivery

import (
	"slices"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const noStep protocol.Step = ""

const activationProofs = 3

type move struct {
	from        protocol.Phase
	step        protocol.Step
	to          protocol.Phase
	least, most int
	proof       bool
}

func findMove(j protocol.Journal, match func(move) bool) (move, bool) {
	proofs := len(j.Proofs)
	for _, m := range moves(j) {
		if m.from == j.Phase && proofs >= m.least && proofs <= m.most && match(m) {
			return m, true
		}
	}
	return move{}, false
}

func moves(j protocol.Journal) []move {
	switch {
	case j.Recovery != nil:
		return recoveryMoves(j)
	case j.Request.Mode == protocol.ModeActivate:
		return []move{
			{from: protocol.PhaseAdmitted, to: protocol.PhaseAdmitted, most: activationProofs - 1, proof: true},
			{
				from: protocol.PhaseAdmitted, step: protocol.StepActivate, to: protocol.PhaseReadyToCommit,
				least: activationProofs, most: activationProofs,
			},
		}
	case j.Request.Mode == protocol.ModeRollback:
		return slices.Concat(
			[]move{
				once(protocol.PhaseAdmitted, protocol.StepPrepare, protocol.PhasePrepared, 0),
				once(protocol.PhasePrepared, protocol.StepQuiesce, protocol.PhaseQuiescent, 0),
			},
			replacementMoves(),
			startMoves(protocol.PhaseRendered),
			servingMoves(1),
		)
	default:
		return slices.Concat(
			[]move{
				once(protocol.PhaseAdmitted, protocol.StepPrepare, protocol.PhasePrepared, 0),
				once(protocol.PhasePrepared, protocol.StepBackup, protocol.PhaseBackedUp, 0),
				once(protocol.PhaseBackedUp, protocol.StepQuiesce, protocol.PhaseQuiescent, 0),
			},
			replacementMoves(),
			[]move{once(protocol.PhaseRendered, protocol.StepMigrate, protocol.PhaseMigrated, 1)},
			startMoves(protocol.PhaseMigrated),
			servingMoves(1),
		)
	}
}

func once(from protocol.Phase, step protocol.Step, to protocol.Phase, proofs int) move {
	return move{from: from, step: step, to: to, least: proofs, most: proofs}
}

func replacementMoves() []move {
	return []move{
		{from: protocol.PhaseQuiescent, to: protocol.PhaseMaintenanceProved, proof: true},
		once(protocol.PhaseMaintenanceProved, protocol.StepHostApply, protocol.PhaseHostApplied, 1),
		once(protocol.PhaseHostApplied, protocol.StepRender, protocol.PhaseRendered, 1),
	}
}

func startMoves(from protocol.Phase) []move {
	return []move{
		once(from, protocol.StepStart, from, 1),
		once(from, protocol.StepSwitchEdge, protocol.PhaseStarted, 1),
	}
}

func servingMoves(base int) []move {
	started, smoke := protocol.PhaseStarted, protocol.PhaseSmoke
	return []move{
		once(started, protocol.StepStartTimers, started, base),
		{from: started, to: started, least: base, most: base + 2, proof: true},
		{from: started, step: protocol.StepBanAdd, to: started, least: base + 3, most: base + 3, proof: true},
		{from: started, step: protocol.StepBanRemove, to: smoke, least: base + 4, most: base + 4, proof: true},
		once(smoke, noStep, protocol.PhaseReadyToCommit, base+5),
	}
}

func recoveryMoves(j protocol.Journal) []move {
	recovering := protocol.PhaseRecovering
	if j.Recovery.Action == protocol.ActionAbortUnchanged {
		return []move{once(recovering, noStep, protocol.PhaseReadyToCommit, 0)}
	}
	repair := j.Recovery.ProposedInstalled != nil
	out := []move{once(recovering, protocol.StepQuiesce, recovering, 0)}
	if !repair && !j.QuiesceIntent {
		out = append(out, once(recovering, protocol.StepStartTimers, protocol.PhaseStarted, 0))
		return append(out, servingMoves(0)...)
	}
	base := 1
	if j.MaintenanceFailed {
		base = 0
	} else if finished(j, protocol.StepQuiesce) {
		out = append(out, move{from: recovering, to: recovering, proof: true})
	}
	steps := []protocol.Step{protocol.StepStart}
	if repair {
		steps = []protocol.Step{
			protocol.StepPrepare, protocol.StepBackup, protocol.StepHostApply,
			protocol.StepRender, protocol.StepMigrate, protocol.StepStart,
		}
	}
	for _, step := range steps {
		out = append(out, once(recovering, step, recovering, base))
	}
	out = append(out, once(recovering, protocol.StepSwitchEdge, protocol.PhaseStarted, base))
	return append(out, servingMoves(base)...)
}

func inOrder(j protocol.Journal, step protocol.Step) bool {
	if step == protocol.StepSwitchEdge {
		return finished(j, protocol.StepStart)
	}
	retried := step == protocol.StepQuiesce && j.MaintenanceFailed && !finished(j, protocol.StepStart)
	if finished(j, step) && !retried {
		return false
	}
	if j.Recovery == nil {
		return true
	}
	stopped, rendered := finished(j, protocol.StepQuiesce), finished(j, protocol.StepRender)
	migrated, started := finished(j, protocol.StepMigrate), finished(j, protocol.StepStart)
	switch step {
	case protocol.StepQuiesce:
		return !rendered && !started
	case protocol.StepPrepare, protocol.StepBackup, protocol.StepHostApply, protocol.StepRender:
		return stopped && !rendered
	case protocol.StepMigrate:
		return rendered && !started && j.Recovery.Migrate
	case protocol.StepStart:
		return stopped && (rendered || j.Recovery.ProposedInstalled == nil) && (migrated || !j.Recovery.Migrate)
	default:
		return true
	}
}
