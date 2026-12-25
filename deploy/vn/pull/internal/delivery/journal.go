package delivery

import (
	"slices"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func NewJournal(r protocol.Request, b protocol.Binding, previous protocol.Installed, now protocol.Time) protocol.Journal {
	return protocol.Journal{
		Schema: protocol.SchemaVersion, Binding: b, Request: r, Previous: previous,
		Phase: protocol.PhaseAdmitted, Outcome: protocol.OutcomeInProgress, Cleanup: protocol.CleanupPending,
		Proofs: []protocol.Hash{}, FinishedSteps: []protocol.Step{}, CreatedAt: now, UpdatedAt: now,
	}
}

func Claim(j protocol.Journal, e protocol.Executor) (protocol.Journal, error) {
	var attempt uint64
	switch {
	case j.Phase == protocol.PhaseAdmitted && j.Executor == nil && j.Cleanup == protocol.CleanupPending:
	case j.Phase == protocol.PhaseRecovering && j.Recovery != nil && cleanupEnded(j):
		attempt = nextAttempt(j)
	default:
		return refuseJournal(protocol.CodePrecondition)
	}
	if attempt > protocol.MaxInteger || sameInvocation(j.Executor, e) {
		return refuseJournal(protocol.CodePrecondition)
	}
	if e.RecoveryAttempt != attempt {
		return refuseJournal(protocol.CodeStale)
	}
	j.Executor = &e
	j.PendingStep = nil
	j.Proofs = []protocol.Hash{}
	j.FinishedSteps = []protocol.Step{}
	j.Cleanup = protocol.CleanupPending
	return j, nil
}

func Begin(j protocol.Journal, step protocol.Step, run *protocol.MigrationRun) (protocol.Journal, error) {
	if !live(j) || (step == protocol.StepMigrate) != (run != nil) {
		return refuseJournal(protocol.CodePrecondition)
	}
	if j.PendingStep != nil {
		if step != protocol.StepHostApply || *j.PendingStep != step || j.HostWriteIntent {
			return refuseJournal(protocol.CodePrecondition)
		}
		j.HostWriteIntent = true
		return j, nil
	}
	if _, ok := findMove(j, func(m move) bool { return step != noStep && m.step == step }); !ok || !inOrder(j, step) {
		return refuseJournal(protocol.CodePrecondition)
	}
	switch step {
	case protocol.StepQuiesce:
		j.QuiesceIntent = true
	case protocol.StepRender:
		j.RenderIntent = true
	case protocol.StepMigrate:
		if code := refuseDispatch(j, *run); code != "" {
			return refuseJournal(code)
		}
		j.MigrationIntent = true
		j.Migration = copied(run)
		j.HighWater = higher(j)
	case protocol.StepStart:
		if j.Recovery == nil || wanted(j) != j.Previous.Release {
			j.StartupIntent = true
		}
		j.HighWater = higher(j)
	case protocol.StepActivate:
		j.ActivationIntent = true
	}
	j.PendingStep = &step
	return j, nil
}

func refuseDispatch(j protocol.Journal, run protocol.MigrationRun) protocol.ErrorCode {
	switch {
	case run.RecoveryAttempt != j.Executor.RecoveryAttempt, run.SourceCommit != wanted(j).SourceCommit:
		return protocol.CodeStale
	case j.SchemaBefore == nil, j.Migration != nil && j.Migration.RecoveryAttempt >= run.RecoveryAttempt:
		return protocol.CodePrecondition
	default:
		return ""
	}
}

func Finish(j protocol.Journal, phase protocol.Phase, proof *protocol.Hash) (protocol.Journal, error) {
	if phase == protocol.PhaseComplete {
		if j.Phase != protocol.PhaseCommitted || j.Cleanup != protocol.CleanupDone || proof != nil {
			return refuseJournal(protocol.CodePrecondition)
		}
		j.Phase = protocol.PhaseComplete
		return j, nil
	}
	if !live(j) {
		return refuseJournal(protocol.CodePrecondition)
	}
	pending := noStep
	if j.PendingStep != nil {
		pending = *j.PendingStep
	}
	_, ok := findMove(j, func(m move) bool {
		return m.step == pending && m.to == phase && m.proof == (proof != nil)
	})
	if !ok || pending == protocol.StepBackup && j.BackupLabel == nil {
		return refuseJournal(protocol.CodePrecondition)
	}
	if proof != nil {
		if slices.Contains(j.Proofs, *proof) {
			return refuseJournal(protocol.CodePrecondition)
		}
		j.Proofs = append(slices.Clone(j.Proofs), *proof)
	}
	if pending == protocol.StepQuiesce {
		j.MaintenanceFailed = false
	}
	j = finishStep(j, pending)
	j.Phase = phase
	j.PendingStep = nil
	return j, nil
}

func Cleanup(j protocol.Journal, next protocol.Cleanup, completion *protocol.Completion, maintenanceFailed bool) (protocol.Journal, error) {
	completed := completion != nil && completion.Binding == j.Binding
	if !agrees(j.Phase, completed) {
		return refuseJournal(protocol.CodeUnsafeState)
	}
	switch next {
	case protocol.CleanupPending:
		return recordMaintenance(j, maintenanceFailed)
	case protocol.CleanupRunning:
		if j.Cleanup == protocol.CleanupDone || j.Phase == protocol.PhaseComplete {
			return refuseJournal(protocol.CodePrecondition)
		}
		j.MaintenanceFailed = j.MaintenanceFailed || maintenanceFailed
		if !completed {
			j = failed(j)
		}
	case protocol.CleanupDone, protocol.CleanupUnknown:
		if j.Cleanup != protocol.CleanupRunning || next == protocol.CleanupDone && maintenanceFailed {
			return refuseJournal(protocol.CodePrecondition)
		}
		j.MaintenanceFailed = maintenanceFailed
	default:
		return refuseJournal(protocol.CodeInternal)
	}
	j.Cleanup = next
	return j, nil
}

func recordMaintenance(j protocol.Journal, maintenanceFailed bool) (protocol.Journal, error) {
	stopping := j.PendingStep != nil && *j.PendingStep == protocol.StepQuiesce
	if !live(j) || j.Phase != protocol.PhaseRecovering || !j.QuiesceIntent || len(j.Proofs) > 0 ||
		j.PendingStep != nil && (!stopping || !maintenanceFailed) {
		return refuseJournal(protocol.CodePrecondition)
	}
	if stopping {
		j = finishStep(j, protocol.StepQuiesce)
	}
	j.MaintenanceFailed = maintenanceFailed
	j.PendingStep = nil
	return j, nil
}

func finishStep(j protocol.Journal, step protocol.Step) protocol.Journal {
	if step != noStep && !finished(j, step) {
		j.FinishedSteps = append(slices.Clone(j.FinishedSteps), step)
	}
	return j
}

func finished(j protocol.Journal, step protocol.Step) bool {
	return slices.Contains(j.FinishedSteps, step)
}

func wanted(j protocol.Journal) protocol.Release {
	switch {
	case j.Recovery == nil:
		return j.Request.Release
	case j.Recovery.ProposedInstalled != nil:
		return j.Recovery.ProposedInstalled.Release
	default:
		return j.Previous.Release
	}
}

func higher(j protocol.Journal) *protocol.Release {
	release := wanted(j)
	if j.HighWater != nil && j.HighWater.Tag.Compare(release.Tag) >= 0 {
		return j.HighWater
	}
	return &release
}

func failed(j protocol.Journal) protocol.Journal {
	j.Phase = protocol.PhaseFailed
	if j.Outcome != protocol.OutcomeInProgress {
		return j
	}
	j.Outcome = protocol.OutcomeFailed
	if j.PendingStep != nil {
		j.Outcome = protocol.OutcomeUnknown
	}
	return j
}

type PreviousChecks struct{ SchemaUnchanged, SameDocuments bool }

func ReturnsToPrevious(s protocol.DeliveryState, j protocol.Journal, proposed protocol.Installed) bool {
	enrolled := j.Previous
	enrolled.BundleCommit = s.Expectation.Installed.BundleCommit
	enrolled.BundleHash = s.Expectation.Installed.BundleHash
	return sameSnapshot(proposed, enrolled)
}

func Recover(s protocol.DeliveryState, j protocol.Journal, revision uint64, r protocol.Recovery, checks PreviousChecks) (protocol.Journal, error) {
	switch {
	case r.Validate() != nil:
		return refuseJournal(protocol.CodeInvalidRequest)
	case !same(s.Owner, &j.Binding):
		return refuseJournal(protocol.CodeNotOwned)
	case !Coherent(s, &j):
		return refuseJournal(protocol.CodeUnsafeState)
	case s.Expectation.Revision != revision:
		return refuseJournal(protocol.CodeStale)
	case !s.Expectation.Paused:
		return refuseJournal(protocol.CodeNotPaused)
	case !slices.Contains(AllowedActions(s, j), r.Action), !acceptable(s, j, r, checks), nextAttempt(j) > protocol.MaxInteger:
		return refuseJournal(protocol.CodePrecondition)
	}
	if r.ProposedInstalled != nil {
		r.ProposedInstalled = copied(r.ProposedInstalled)
		j.ProposedInstalled = copied(r.ProposedInstalled)
	}
	j.Recovery = &r
	j.Phase = protocol.PhaseRecovering
	j.Outcome = protocol.OutcomeInProgress
	return j, nil
}

func recoverable(j protocol.Journal, action protocol.RecoveryAction) bool {
	if j.Phase == protocol.PhaseCommitted || j.Phase == protocol.PhaseComplete || !cleanupEnded(j) {
		return false
	}
	replaced := j.HostWriteIntent || j.RenderIntent || j.MigrationIntent || j.StartupIntent
	switch action {
	case protocol.ActionAbortUnchanged:
		return j.Cleanup == protocol.CleanupDone && !replaced && !j.QuiesceIntent && !j.ActivationIntent
	case protocol.ActionRestorePrevious:
		return j.Cleanup == protocol.CleanupDone && !replaced
	case protocol.ActionSettleRepaired:
		return true
	default:
		return false
	}
}

func acceptable(s protocol.DeliveryState, j protocol.Journal, r protocol.Recovery, checks PreviousChecks) bool {
	proposed := r.ProposedInstalled
	if proposed == nil {
		return !r.Migrate
	}
	installed, tag := s.Expectation.Installed, proposed.Release.Tag
	if proposed.MinimumTag != installed.MinimumTag || tag.Compare(installed.MinimumTag) < 0 ||
		!reachable(s, *proposed) || !readable(j, tag, checks) {
		return false
	}
	if sameServing(*proposed, j.Previous) {
		return !r.Migrate
	}
	return j.ProposedInstalled == nil || tag.Compare(j.ProposedInstalled.Release.Tag) >= 0
}

func reachable(s protocol.DeliveryState, proposed protocol.Installed) bool {
	next := s.Expectation.Installed.ConfigRevision + 1
	revision := proposed.ConfigRevision
	return revision == proposed.AppliedConfigRevision &&
		(revision == next || s.ConfigChange == nil && revision == next-1)
}

func readable(j protocol.Journal, tag protocol.Tag, checks PreviousChecks) bool {
	if j.HighWater != nil && tag.Compare(j.HighWater.Tag) >= 0 {
		return true
	}
	return (!j.MigrationIntent || checks.SchemaUnchanged) && (!j.StartupIntent || checks.SameDocuments)
}

func EvidenceMode(j protocol.Journal, proposed protocol.Release) protocol.Mode {
	if proposed.Tag.Compare(j.Previous.Release.Tag) < 0 {
		return protocol.ModeRollback
	}
	return protocol.ModeDeploy
}

func Settle(j protocol.Journal, outcome protocol.Outcome) (protocol.Journal, error) {
	switch outcome {
	case protocol.OutcomeFailed, protocol.OutcomeUnknown, protocol.OutcomeManualRequired:
		if !live(j) || j.Phase == protocol.PhaseFailed || j.Phase == protocol.PhaseReadyToCommit ||
			j.Phase == protocol.PhaseCommitted || j.Phase == protocol.PhaseComplete {
			return refuseJournal(protocol.CodePrecondition)
		}
		j.Phase = protocol.PhaseFailed
	default:
		if j.Phase != protocol.PhaseReadyToCommit || j.PendingStep != nil || outcome != terminal(j) {
			return refuseJournal(protocol.CodePrecondition)
		}
		j.Phase = protocol.PhaseCommitted
	}
	j.Outcome = outcome
	return j, nil
}

func terminal(j protocol.Journal) protocol.Outcome {
	if j.Recovery == nil {
		return protocol.OutcomeSucceeded
	}
	switch j.Recovery.Action {
	case protocol.ActionAbortUnchanged:
		return protocol.OutcomeAborted
	case protocol.ActionRestorePrevious:
		return protocol.OutcomeRestored
	default:
		return protocol.OutcomeRepaired
	}
}

func refuseJournal(code protocol.ErrorCode) (protocol.Journal, error) {
	return protocol.Journal{}, Refusal{Code: code}
}

func live(j protocol.Journal) bool {
	return j.Executor != nil && j.Cleanup == protocol.CleanupPending
}

func cleanupEnded(j protocol.Journal) bool {
	return j.Cleanup == protocol.CleanupDone || j.Cleanup == protocol.CleanupUnknown
}

func nextAttempt(j protocol.Journal) uint64 {
	if j.Executor == nil {
		return 1
	}
	return j.Executor.RecoveryAttempt + 1
}

func sameInvocation(prior *protocol.Executor, e protocol.Executor) bool {
	return prior != nil && prior.BootID == e.BootID && prior.InvocationID == e.InvocationID
}
