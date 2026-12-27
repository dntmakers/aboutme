package protocol

import "slices"

type (
	Mode              string
	ObserverAction    string
	AuthorizationKind string
	Phase             string
	Step              string
	Outcome           string
	TerminalOutcome   string
	Cleanup           string
	RecoveryAction    string
	Check             string
	ChallengeState    string
	Verb              string
	ErrorCode         string
)

const (
	ModeDeploy   Mode = "deploy"
	ModeRollback Mode = "rollback"
	ModeActivate Mode = "activate"

	ObserverKeep    ObserverAction = "keep"
	ObserverReplace ObserverAction = "replace"

	AuthorizationGitHub AuthorizationKind = "github"
	AuthorizationSSH    AuthorizationKind = "ssh"

	PhaseAdmitted          Phase = "admitted"
	PhasePrepared          Phase = "prepared"
	PhaseBackedUp          Phase = "backed_up"
	PhaseQuiescent         Phase = "quiescent"
	PhaseMaintenanceProved Phase = "maintenance_proved"
	PhaseHostApplied       Phase = "host_applied"
	PhaseRendered          Phase = "rendered"
	PhaseMigrated          Phase = "migrated"
	PhaseStarted           Phase = "started"
	PhaseSmoke             Phase = "smoke"
	PhaseReadyToCommit     Phase = "ready_to_commit"
	PhaseCommitted         Phase = "committed"
	PhaseComplete          Phase = "complete"
	PhaseFailed            Phase = "failed"
	PhaseRecovering        Phase = "recovering"

	StepPrepare     Step = "prepare"
	StepBackup      Step = "backup"
	StepQuiesce     Step = "quiesce"
	StepHostApply   Step = "host_apply"
	StepRender      Step = "render"
	StepMigrate     Step = "migrate"
	StepStart       Step = "start"
	StepSwitchEdge  Step = "switch_edge"
	StepStartTimers Step = "start_timers"
	StepBanAdd      Step = "ban_add"
	StepBanRemove   Step = "ban_remove"
	StepActivate    Step = "activate"

	OutcomeInProgress     Outcome = "in_progress"
	OutcomeSucceeded      Outcome = "succeeded"
	OutcomeFailed         Outcome = "failed"
	OutcomeUnknown        Outcome = "unknown"
	OutcomeManualRequired Outcome = "manual_required"
	OutcomeAborted        Outcome = "aborted"
	OutcomeRestored       Outcome = "restored"
	OutcomeRepaired       Outcome = "repaired"

	TerminalSucceeded TerminalOutcome = "succeeded"
	TerminalAborted   TerminalOutcome = "aborted"
	TerminalRestored  TerminalOutcome = "restored"
	TerminalRepaired  TerminalOutcome = "repaired"

	CleanupPending Cleanup = "pending"
	CleanupRunning Cleanup = "running"
	CleanupDone    Cleanup = "done"
	CleanupUnknown Cleanup = "unknown"

	ActionAbortUnchanged  RecoveryAction = "abort_unchanged"
	ActionRestorePrevious RecoveryAction = "restore_previous"
	ActionSettleRepaired  RecoveryAction = "settle_repaired"

	CheckMaintenance Check = "maintenance"
	CheckHealth      Check = "health"
	CheckReady       Check = "ready"
	CheckHeaders     Check = "headers"
	CheckBan         Check = "ban"
	CheckUnban       Check = "unban"

	ChallengeUnavailable ChallengeState = "unavailable"
	ChallengePending     ChallengeState = "pending"
	ChallengeReady       ChallengeState = "ready"

	VerbStatus        Verb = "status"
	VerbPause         Verb = "pause"
	VerbResumePolling Verb = "resume_polling"
	VerbAttend        Verb = "attend"
	VerbSubmit        Verb = "submit"
	VerbChallenge     Verb = "challenge"
	VerbProof         Verb = "proof"
	VerbConfigBegin   Verb = "config_begin"
	VerbConfigFinish  Verb = "config_finish"
	VerbRecover       Verb = "recover"

	CodeInvalidRequest      ErrorCode = "invalid_request"
	CodeNotEnrolled         ErrorCode = "not_enrolled"
	CodeStale               ErrorCode = "stale"
	CodeNotPaused           ErrorCode = "not_paused"
	CodeOwned               ErrorCode = "owned"
	CodeNotOwned            ErrorCode = "not_owned"
	CodeConfigOpen          ErrorCode = "config_open"
	CodeDrift               ErrorCode = "drift"
	CodeBusy                ErrorCode = "busy"
	CodeEvidenceUnavailable ErrorCode = "evidence_unavailable"
	CodeEvidenceRefused     ErrorCode = "evidence_refused"
	CodePrecondition        ErrorCode = "precondition"
	CodeEgress              ErrorCode = "egress"
	CodeUnsafeState         ErrorCode = "unsafe_state"
	CodeInternal            ErrorCode = "internal"
)

func Modes() []Mode { return []Mode{ModeDeploy, ModeRollback, ModeActivate} }

func ObserverActions() []ObserverAction { return []ObserverAction{ObserverKeep, ObserverReplace} }

func AuthorizationKinds() []AuthorizationKind {
	return []AuthorizationKind{AuthorizationGitHub, AuthorizationSSH}
}

func Phases() []Phase {
	return []Phase{
		PhaseAdmitted, PhasePrepared, PhaseBackedUp, PhaseQuiescent, PhaseMaintenanceProved,
		PhaseHostApplied, PhaseRendered, PhaseMigrated, PhaseStarted, PhaseSmoke,
		PhaseReadyToCommit, PhaseCommitted, PhaseComplete, PhaseFailed, PhaseRecovering,
	}
}

func Steps() []Step {
	return []Step{
		StepPrepare, StepBackup, StepQuiesce, StepHostApply, StepRender, StepMigrate,
		StepStart, StepSwitchEdge, StepStartTimers, StepBanAdd, StepBanRemove, StepActivate,
	}
}

func Outcomes() []Outcome {
	return []Outcome{
		OutcomeInProgress, OutcomeSucceeded, OutcomeFailed, OutcomeUnknown,
		OutcomeManualRequired, OutcomeAborted, OutcomeRestored, OutcomeRepaired,
	}
}

func TerminalOutcomes() []TerminalOutcome {
	return []TerminalOutcome{TerminalSucceeded, TerminalAborted, TerminalRestored, TerminalRepaired}
}

func Cleanups() []Cleanup {
	return []Cleanup{CleanupPending, CleanupRunning, CleanupDone, CleanupUnknown}
}

func RecoveryActions() []RecoveryAction {
	return []RecoveryAction{ActionAbortUnchanged, ActionRestorePrevious, ActionSettleRepaired}
}

func Checks() []Check {
	return []Check{CheckMaintenance, CheckHealth, CheckReady, CheckHeaders, CheckBan, CheckUnban}
}

func ChallengeStates() []ChallengeState {
	return []ChallengeState{ChallengeUnavailable, ChallengePending, ChallengeReady}
}

func Verbs() []Verb {
	return []Verb{
		VerbStatus, VerbPause, VerbResumePolling, VerbAttend, VerbSubmit, VerbChallenge,
		VerbProof, VerbConfigBegin, VerbConfigFinish, VerbRecover,
	}
}

func ErrorCodes() []ErrorCode {
	return []ErrorCode{
		CodeInvalidRequest, CodeNotEnrolled, CodeStale, CodeNotPaused, CodeOwned, CodeNotOwned,
		CodeConfigOpen, CodeDrift, CodeBusy, CodeEvidenceUnavailable, CodeEvidenceRefused,
		CodePrecondition, CodeEgress, CodeUnsafeState, CodeInternal,
	}
}

func (m Mode) Validate() error              { return oneOf(Modes(), m, "mode") }
func (a ObserverAction) Validate() error    { return oneOf(ObserverActions(), a, "observer action") }
func (k AuthorizationKind) Validate() error { return oneOf(AuthorizationKinds(), k, "authorization") }
func (p Phase) Validate() error             { return oneOf(Phases(), p, "phase") }
func (s Step) Validate() error              { return oneOf(Steps(), s, "step") }
func (o Outcome) Validate() error           { return oneOf(Outcomes(), o, "outcome") }
func (o TerminalOutcome) Validate() error   { return oneOf(TerminalOutcomes(), o, "terminal outcome") }
func (c Cleanup) Validate() error           { return oneOf(Cleanups(), c, "cleanup") }
func (a RecoveryAction) Validate() error    { return oneOf(RecoveryActions(), a, "recovery action") }
func (c Check) Validate() error             { return oneOf(Checks(), c, "check") }
func (s ChallengeState) Validate() error    { return oneOf(ChallengeStates(), s, "challenge state") }
func (v Verb) Validate() error              { return oneOf(Verbs(), v, "verb") }
func (c ErrorCode) Validate() error         { return oneOf(ErrorCodes(), c, "error code") }

func (c ErrorCode) Exit() int {
	switch c {
	case CodeInvalidRequest:
		return 2
	case CodeBusy, CodeEvidenceUnavailable:
		return 3
	default:
		return 1
	}
}

func oneOf[T comparable](values []T, v T, what string) error {
	return require(slices.Contains(values, v), what)
}
