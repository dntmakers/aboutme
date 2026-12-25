package delivery_test

import (
	"reflect"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestNewJournal_WaitsForItsFirstExecutor(t *testing.T) {
	f := load(t)
	s, j := f.owned(t, protocol.ModeDeploy)
	want := journal{
		Schema: protocol.SchemaVersion, Binding: *s.Owner, Request: j.Request, Previous: s.Expectation.Installed,
		Phase: protocol.PhaseAdmitted, Outcome: protocol.OutcomeInProgress, Proofs: []protocol.Hash{}, FinishedSteps: []protocol.Step{},
		Cleanup: protocol.CleanupPending, CreatedAt: now, UpdatedAt: now,
	}
	if got := clone(t, j); !reflect.DeepEqual(got, want) {
		t.Errorf("NewJournal = %+v", got)
	}
}

func TestClaim(t *testing.T) {
	f := load(t)
	s, admitted := f.owned(t, protocol.ModeDeploy)
	claim := func(attempt uint64) func(journal) (journal, error) {
		return func(j journal) (journal, error) { return delivery.Claim(j, executor(attempt)) }
	}
	claimed := func(attempt uint64) func(*journal) {
		return func(j *journal) {
			j.Executor, j.PendingStep = ptr(executor(attempt)), nil
			j.Proofs, j.Cleanup, j.FinishedSteps = []protocol.Hash{}, protocol.CleanupPending, []protocol.Step{}
		}
	}
	recorded := with(admitted, recovering(f.repair("v0.10.1"), proved(3), did(protocol.StepQuiesce), pending(protocol.StepStart), cleaned(protocol.CleanupDone)))
	const last = protocol.MaxInteger
	requireJournals(t, []journalCase{
		{"first start", admitted, claim(0), "", claimed(0)},
		{"recovery", recorded, claim(2), "", claimed(2)},
		{"recovery after an uncertain cleanup", with(recorded, cleaned(protocol.CleanupUnknown)), claim(2), "", claimed(2)},
		{"recovery that never started", with(recorded, func(j *journal) { j.Executor = nil }), claim(1), "", claimed(1)},
		{"second start", with(admitted, running(protocol.PhaseAdmitted)), claim(0), protocol.CodePrecondition, nil},
		{"second start as another attempt", with(admitted, running(protocol.PhaseAdmitted)), claim(1), protocol.CodePrecondition, nil},
		{"second start of a recovery", with(recorded, cleaned(protocol.CleanupPending)), claim(2), protocol.CodePrecondition, nil},
		{"start during cleanup", with(recorded, cleaned(protocol.CleanupRunning)), claim(2), protocol.CodePrecondition, nil},
		{"start of a failed journal", with(admitted, func(j *journal) {
			j.Phase, j.Cleanup = protocol.PhaseFailed, protocol.CleanupDone
		}), claim(0), protocol.CodePrecondition, nil},
		{"recovery without a record", with(recorded, func(j *journal) { j.Recovery = nil }), claim(2), protocol.CodePrecondition, nil},
		{"first start as an attempt", admitted, claim(1), protocol.CodeStale, nil},
		{"recovery as the prior attempt", recorded, claim(1), protocol.CodePrecondition, nil},
		{"recovery with a skipped attempt", recorded, claim(3), protocol.CodeStale, nil},
		{"recovery by the prior invocation", recorded, func(j journal) (journal, error) {
			return delivery.Claim(j, with(executor(1), func(e *protocol.Executor) { e.RecoveryAttempt = 2 }))
		}, protocol.CodePrecondition, nil},
	})
	exhausted := with(admitted, recovering(f.repair("v0.10.1"), cleaned(protocol.CleanupDone)))
	exhausted.Executor = ptr(executor(last))
	if _, err := delivery.Claim(exhausted, executor(last+1)); refusal(t, err) != protocol.CodePrecondition {
		t.Errorf("Claim after the last attempt = %v", err)
	}
	if _, err := delivery.Recover(s, exhausted, 9, f.repair("v0.10.1"), proven); refusal(t, err) != protocol.CodePrecondition {
		t.Errorf("Recover after the last attempt = %v", err)
	}
	first, err := delivery.Claim(admitted, executor(0))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := delivery.Claim(first, executor(0)); refusal(t, err) != protocol.CodePrecondition {
		t.Errorf("a second start = %v", err)
	}
}

func dispatch(attempt uint64, source protocol.SHA) *protocol.MigrationRun {
	return &protocol.MigrationRun{RecoveryAttempt: attempt, SourceCommit: source, DispatchedAt: now}
}

func TestBegin(t *testing.T) {
	f := load(t)
	_, deploy := f.owned(t, protocol.ModeDeploy)
	_, rollback := f.owned(t, protocol.ModeRollback)
	_, activate := f.owned(t, protocol.ModeActivate)
	source := deploy.Request.Release.SourceCommit
	begin := func(step protocol.Step, run *protocol.MigrationRun) func(journal) (journal, error) {
		return func(j journal) (journal, error) { return delivery.Begin(j, step, run) }
	}
	starts := func(step protocol.Step, intent func(*journal)) func(*journal) {
		return func(j *journal) {
			j.PendingStep = &step
			intent(j)
		}
	}
	nothing := func(*journal) {}
	schema := func(j *journal) { j.SchemaBefore = ptr("27:28") }
	raised := func(release protocol.Release) func(*journal) {
		return func(j *journal) { j.HighWater = &release }
	}
	started := func(release protocol.Release) func(*journal) {
		return func(j *journal) { j.StartupIntent, j.HighWater = true, &release }
	}
	dispatched := func(run *protocol.MigrationRun) func(*journal) {
		return func(j *journal) { j.MigrationIntent, j.Migration = true, run }
	}
	migrates := func(run *protocol.MigrationRun, release protocol.Release) func(*journal) {
		return func(j *journal) { j.MigrationIntent, j.Migration, j.HighWater = true, run, &release }
	}
	target := deploy.Request.Release
	rendered := with(deploy, running(protocol.PhaseRendered, proved(1), quiesced))
	migrating := f.repair("v0.10.1")
	migrating.Migrate = true
	newer := migrating.ProposedInstalled.Release
	repairing := with(deploy, recovering(migrating, quiesced, proved(1), schema, did(protocol.StepQuiesce)))
	repaired := with(repairing, did(protocol.StepQuiesce, protocol.StepRender))
	moved := with(repairing, did(protocol.StepQuiesce, protocol.StepRender, protocol.StepMigrate))
	served := with(repairing, did(protocol.StepQuiesce, protocol.StepRender, protocol.StepMigrate, protocol.StepStart))
	restoring := with(deploy, recovering(plain(protocol.ActionRestorePrevious), quiesced, proved(1), did(protocol.StepQuiesce)))
	returning := with(deploy, recovering(f.returning(), quiesced, proved(1), did(protocol.StepQuiesce)))
	replaced := func(j *journal) { j.RenderIntent = true }
	requireJournals(t, []journalCase{
		{"prepare", with(deploy, running(protocol.PhaseAdmitted)), begin(protocol.StepPrepare, nil), "", starts(protocol.StepPrepare, nothing)},
		{"backup", with(deploy, running(protocol.PhasePrepared)), begin(protocol.StepBackup, nil), "", starts(protocol.StepBackup, nothing)},
		{"quiesce", with(deploy, running(protocol.PhaseBackedUp)), begin(protocol.StepQuiesce, nil), "", starts(protocol.StepQuiesce, quiesced)},
		{"quiesce a rollback", with(rollback, running(protocol.PhasePrepared)), begin(protocol.StepQuiesce, nil), "", starts(protocol.StepQuiesce, quiesced)},
		{
			"check host files", with(deploy, running(protocol.PhaseMaintenanceProved, proved(1))),
			begin(protocol.StepHostApply, nil), "", starts(protocol.StepHostApply, nothing),
		},
		{
			"apply host files", with(deploy, running(protocol.PhaseMaintenanceProved, proved(1), pending(protocol.StepHostApply))),
			begin(protocol.StepHostApply, nil), "", func(j *journal) { j.HostWriteIntent = true },
		},
		{
			"render", with(deploy, running(protocol.PhaseHostApplied, proved(1))),
			begin(protocol.StepRender, nil), "", starts(protocol.StepRender, func(j *journal) { j.RenderIntent = true }),
		},
		{
			"migrate", with(rendered, schema), begin(protocol.StepMigrate, dispatch(0, source)), "",
			starts(protocol.StepMigrate, migrates(dispatch(0, source), target)),
		},
		{"start", with(deploy, running(protocol.PhaseMigrated, proved(1))), begin(protocol.StepStart, nil), "", starts(protocol.StepStart, started(target))},
		{"start a rollback", with(rollback, running(protocol.PhaseRendered, proved(1))), begin(protocol.StepStart, nil), "", starts(protocol.StepStart, started(rollback.Request.Release))},
		{
			"switch edge", with(deploy, running(protocol.PhaseMigrated, proved(1), did(protocol.StepStart))),
			begin(protocol.StepSwitchEdge, nil), "", starts(protocol.StepSwitchEdge, nothing),
		},
		{"start timers", with(deploy, running(protocol.PhaseStarted, proved(1))), begin(protocol.StepStartTimers, nil), "", starts(protocol.StepStartTimers, nothing)},
		{"add the test ban", with(deploy, running(protocol.PhaseStarted, proved(4))), begin(protocol.StepBanAdd, nil), "", starts(protocol.StepBanAdd, nothing)},
		{"remove the test ban", with(deploy, running(protocol.PhaseStarted, proved(5))), begin(protocol.StepBanRemove, nil), "", starts(protocol.StepBanRemove, nothing)},
		{
			"activate", with(activate, running(protocol.PhaseAdmitted, proved(3))),
			begin(protocol.StepActivate, nil), "", starts(protocol.StepActivate, func(j *journal) { j.ActivationIntent = true }),
		},
		{
			"migrate in recovery", repaired, begin(protocol.StepMigrate, dispatch(1, newCommit)), "",
			starts(protocol.StepMigrate, migrates(dispatch(1, newCommit), newer)),
		},
		{
			"migrate in a later recovery", with(repaired, dispatched(dispatch(0, source))),
			begin(protocol.StepMigrate, dispatch(1, newCommit)), "", starts(protocol.StepMigrate, migrates(dispatch(1, newCommit), newer)),
		},
		{"restart the previous release", restoring, begin(protocol.StepStart, nil), "", starts(protocol.StepStart, raised(deploy.Previous.Release))},
		{"return to the previous release", returning, begin(protocol.StepStart, nil), "", starts(protocol.StepStart, raised(deploy.Previous.Release))},
		{"a return keeps the newest release", with(returning, raised(target)), begin(protocol.StepStart, nil), "", starts(protocol.StepStart, nothing)},
		{
			"a return renders again after a render", with(returning, replaced, did(protocol.StepQuiesce, protocol.StepRender)),
			begin(protocol.StepStart, nil), "", starts(protocol.StepStart, raised(deploy.Previous.Release)),
		},
		{"start a repair", moved, begin(protocol.StepStart, nil), "", starts(protocol.StepStart, started(newer))},
		{"switch the edge of a repair", served, begin(protocol.StepSwitchEdge, nil), "", starts(protocol.StepSwitchEdge, nothing)},
		{
			"converge again after a host write", with(repairing, func(j *journal) { j.HostWriteIntent = true }),
			begin(protocol.StepHostApply, nil), "", starts(protocol.StepHostApply, nothing),
		},
		{"retry the maintenance page", with(repairing, proved(0), func(j *journal) { j.MaintenanceFailed = true }), begin(protocol.StepQuiesce, nil), "", starts(protocol.StepQuiesce, nothing)},

		{"render before this attempt stopped the consumers", with(repairing, did()), begin(protocol.StepRender, nil), protocol.CodePrecondition, nil},
		{"start before this attempt stopped the consumers", with(restoring, did()), begin(protocol.StepStart, nil), protocol.CodePrecondition, nil},
		{"migrate before the render", repairing, begin(protocol.StepMigrate, dispatch(1, newCommit)), protocol.CodePrecondition, nil},
		{"start before the render", repairing, begin(protocol.StepStart, nil), protocol.CodePrecondition, nil},
		{"start before the migration", repaired, begin(protocol.StepStart, nil), protocol.CodePrecondition, nil},
		{"switch the edge before the start", moved, begin(protocol.StepSwitchEdge, nil), protocol.CodePrecondition, nil},
		{"return without rendering again", with(returning, replaced), begin(protocol.StepStart, nil), protocol.CodePrecondition, nil},
		{"converge after the render", repaired, begin(protocol.StepHostApply, nil), protocol.CodePrecondition, nil},
		{"render twice", repaired, begin(protocol.StepRender, nil), protocol.CodePrecondition, nil},
		{"prepare after the render", repaired, begin(protocol.StepPrepare, nil), protocol.CodePrecondition, nil},
		{"stop after the start", with(served, proved(0), func(j *journal) { j.MaintenanceFailed = true }), begin(protocol.StepQuiesce, nil), protocol.CodePrecondition, nil},
		{"prepare after the start of a return", with(returning, did(protocol.StepQuiesce, protocol.StepStart)), begin(protocol.StepPrepare, nil), protocol.CodePrecondition, nil},
		{"render after the start of a return", with(returning, did(protocol.StepQuiesce, protocol.StepStart)), begin(protocol.StepRender, nil), protocol.CodePrecondition, nil},

		{"no executor", deploy, begin(protocol.StepPrepare, nil), protocol.CodePrecondition, nil},
		{"after cleanup", with(deploy, running(protocol.PhaseAdmitted, cleaned(protocol.CleanupDone))), begin(protocol.StepPrepare, nil), protocol.CodePrecondition, nil},
		{"during cleanup", with(deploy, running(protocol.PhaseAdmitted, cleaned(protocol.CleanupRunning))), begin(protocol.StepPrepare, nil), protocol.CodePrecondition, nil},
		{"another step is pending", with(deploy, running(protocol.PhaseAdmitted, pending(protocol.StepPrepare))), begin(protocol.StepPrepare, nil), protocol.CodePrecondition, nil},
		{
			"apply host files twice", with(deploy, running(protocol.PhaseMaintenanceProved, proved(1), pending(protocol.StepHostApply), func(j *journal) {
				j.HostWriteIntent = true
			})), begin(protocol.StepHostApply, nil), protocol.CodePrecondition, nil,
		},
		{"no step", with(deploy, running(protocol.PhaseQuiescent)), begin("", nil), protocol.CodePrecondition, nil},
		{"skipped phase", with(deploy, running(protocol.PhasePrepared)), begin(protocol.StepQuiesce, nil), protocol.CodePrecondition, nil},
		{"back up a rollback", with(rollback, running(protocol.PhasePrepared)), begin(protocol.StepBackup, nil), protocol.CodePrecondition, nil},
		{
			"migrate a rollback", with(rollback, running(protocol.PhaseRendered, proved(1), schema)),
			begin(protocol.StepMigrate, dispatch(0, rollback.Request.Release.SourceCommit)), protocol.CodePrecondition, nil,
		},
		{"migrate without a dispatch", with(rendered, schema), begin(protocol.StepMigrate, nil), protocol.CodePrecondition, nil},
		{"dispatch with another step", with(deploy, running(protocol.PhaseAdmitted)), begin(protocol.StepPrepare, dispatch(0, source)), protocol.CodePrecondition, nil},
		{"migrate without the prior schema", rendered, begin(protocol.StepMigrate, dispatch(0, source)), protocol.CodePrecondition, nil},
		{"migrate for another attempt", with(rendered, schema), begin(protocol.StepMigrate, dispatch(1, source)), protocol.CodeStale, nil},
		{"migrate another release", with(rendered, schema), begin(protocol.StepMigrate, dispatch(0, newCommit)), protocol.CodeStale, nil},
		{
			"migrate twice in one attempt", with(repaired, dispatched(dispatch(1, newCommit))),
			begin(protocol.StepMigrate, dispatch(1, newCommit)), protocol.CodePrecondition, nil,
		},
		{
			"migrate in recovery without the choice", with(deploy, recovering(f.repair("v0.10.1"), quiesced, proved(1), schema)),
			begin(protocol.StepMigrate, dispatch(1, newCommit)), protocol.CodePrecondition, nil,
		},
		{"start twice", with(deploy, running(protocol.PhaseMigrated, proved(1), did(protocol.StepStart))), begin(protocol.StepStart, nil), protocol.CodePrecondition, nil},
		{"switch edge before the start", with(deploy, running(protocol.PhaseMigrated, proved(1))), begin(protocol.StepSwitchEdge, nil), protocol.CodePrecondition, nil},
		{"test ban before the other proofs", with(deploy, running(protocol.PhaseStarted, proved(3))), begin(protocol.StepBanAdd, nil), protocol.CodePrecondition, nil},
		{"activate before the proofs", with(activate, running(protocol.PhaseAdmitted, proved(2))), begin(protocol.StepActivate, nil), protocol.CodePrecondition, nil},
		{"activate a deployment", with(deploy, running(protocol.PhaseAdmitted, proved(3))), begin(protocol.StepActivate, nil), protocol.CodePrecondition, nil},
		{"render while restoring", restoring, begin(protocol.StepRender, nil), protocol.CodePrecondition, nil},
		{"render before the maintenance proof", with(repairing, proved(0)), begin(protocol.StepRender, nil), protocol.CodePrecondition, nil},
		{"render before the stop", with(deploy, recovering(migrating)), begin(protocol.StepRender, nil), protocol.CodePrecondition, nil},
		{"step of an abort", with(deploy, recovering(plain(protocol.ActionAbortUnchanged))), begin(protocol.StepQuiesce, nil), protocol.CodePrecondition, nil},
		{"render after the start", with(repairing, func(j *journal) { j.Phase = protocol.PhaseStarted }), begin(protocol.StepRender, nil), protocol.CodePrecondition, nil},
		{
			"prove another release that never replaced the serving one", with(deploy, recovering(migrating)),
			begin(protocol.StepStartTimers, nil), protocol.CodePrecondition, nil,
		},
	})
}

func TestFinish(t *testing.T) {
	f := load(t)
	_, deploy := f.owned(t, protocol.ModeDeploy)
	_, activate := f.owned(t, protocol.ModeActivate)
	finish := func(phase protocol.Phase, proof *protocol.Hash) func(journal) (journal, error) {
		return func(j journal) (journal, error) { return delivery.Finish(j, phase, proof) }
	}
	reaches := func(phase protocol.Phase, count int) func(*journal) {
		return func(j *journal) {
			if j.PendingStep != nil {
				j.FinishedSteps = []protocol.Step{*j.PendingStep}
			}
			j.Phase, j.PendingStep, j.Proofs = phase, nil, proofs(count)
		}
	}
	labeled := func(j *journal) { j.BackupLabel = ptr("20261220-010000F") }
	at := func(phase protocol.Phase, step protocol.Step, count int, edits ...func(*journal)) journal {
		j := with(deploy, running(phase, proved(count)))
		if step != "" {
			j.PendingStep = &step
		}
		return with(j, edits...)
	}
	restoring := with(deploy, recovering(plain(protocol.ActionRestorePrevious), quiesced, func(j *journal) { j.MaintenanceFailed = true }))
	repairing := with(deploy, recovering(f.repair("v0.10.1"), quiesced))
	committed := with(deploy, running(protocol.PhaseCommitted, cleaned(protocol.CleanupDone)))
	next := func(n byte) *protocol.Hash { return ptr(proofHash(n)) }
	requireJournals(t, []journalCase{
		{"prepared", at(protocol.PhaseAdmitted, protocol.StepPrepare, 0), finish(protocol.PhasePrepared, nil), "", reaches(protocol.PhasePrepared, 0)},
		{"backed up", at(protocol.PhasePrepared, protocol.StepBackup, 0, labeled), finish(protocol.PhaseBackedUp, nil), "", reaches(protocol.PhaseBackedUp, 0)},
		{"quiescent", at(protocol.PhaseBackedUp, protocol.StepQuiesce, 0), finish(protocol.PhaseQuiescent, nil), "", reaches(protocol.PhaseQuiescent, 0)},
		{"maintenance proved", at(protocol.PhaseQuiescent, "", 0), finish(protocol.PhaseMaintenanceProved, next(0)), "", reaches(protocol.PhaseMaintenanceProved, 1)},
		{"host applied", at(protocol.PhaseMaintenanceProved, protocol.StepHostApply, 1), finish(protocol.PhaseHostApplied, nil), "", reaches(protocol.PhaseHostApplied, 1)},
		{"rendered", at(protocol.PhaseHostApplied, protocol.StepRender, 1), finish(protocol.PhaseRendered, nil), "", reaches(protocol.PhaseRendered, 1)},
		{"migrated", at(protocol.PhaseRendered, protocol.StepMigrate, 1), finish(protocol.PhaseMigrated, nil), "", reaches(protocol.PhaseMigrated, 1)},
		{"application started", at(protocol.PhaseMigrated, protocol.StepStart, 1), finish(protocol.PhaseMigrated, nil), "", reaches(protocol.PhaseMigrated, 1)},
		{"edge switched", at(protocol.PhaseMigrated, protocol.StepSwitchEdge, 1), finish(protocol.PhaseStarted, nil), "", reaches(protocol.PhaseStarted, 1)},
		{"timers started", at(protocol.PhaseStarted, protocol.StepStartTimers, 1), finish(protocol.PhaseStarted, nil), "", reaches(protocol.PhaseStarted, 1)},
		{"serving proof", at(protocol.PhaseStarted, "", 3), finish(protocol.PhaseStarted, next(3)), "", reaches(protocol.PhaseStarted, 4)},
		{"banned", at(protocol.PhaseStarted, protocol.StepBanAdd, 4), finish(protocol.PhaseStarted, next(4)), "", reaches(protocol.PhaseStarted, 5)},
		{"unbanned", at(protocol.PhaseStarted, protocol.StepBanRemove, 5), finish(protocol.PhaseSmoke, next(5)), "", reaches(protocol.PhaseSmoke, 6)},
		{"ready", at(protocol.PhaseSmoke, "", 6), finish(protocol.PhaseReadyToCommit, nil), "", reaches(protocol.PhaseReadyToCommit, 6)},
		{
			"activated", with(activate, running(protocol.PhaseAdmitted, proved(3), pending(protocol.StepActivate))),
			finish(protocol.PhaseReadyToCommit, nil), "", reaches(protocol.PhaseReadyToCommit, 3),
		},
		{"activation proof", with(activate, running(protocol.PhaseAdmitted, proved(2))), finish(protocol.PhaseAdmitted, next(2)), "", reaches(protocol.PhaseAdmitted, 3)},
		{"complete", committed, finish(protocol.PhaseComplete, nil), "", func(j *journal) { j.Phase = protocol.PhaseComplete }},
		{"maintenance returns", with(restoring, pending(protocol.StepQuiesce)), finish(protocol.PhaseRecovering, nil), "", func(j *journal) {
			j.PendingStep, j.MaintenanceFailed, j.FinishedSteps = nil, false, []protocol.Step{protocol.StepQuiesce}
		}},
		{"proof of the maintenance page", with(repairing, did(protocol.StepQuiesce)), finish(protocol.PhaseRecovering, next(0)), "", reaches(protocol.PhaseRecovering, 1)},
		{"proof before this attempt stopped the consumers", repairing, finish(protocol.PhaseRecovering, next(0)), protocol.CodePrecondition, nil},
		{"abort", with(deploy, recovering(plain(protocol.ActionAbortUnchanged))), finish(protocol.PhaseReadyToCommit, nil), "", reaches(protocol.PhaseReadyToCommit, 0)},

		{"no executor", with(deploy, pending(protocol.StepPrepare)), finish(protocol.PhasePrepared, nil), protocol.CodePrecondition, nil},
		{"after cleanup", at(protocol.PhaseAdmitted, protocol.StepPrepare, 0, cleaned(protocol.CleanupUnknown)), finish(protocol.PhasePrepared, nil), protocol.CodePrecondition, nil},
		{"no pending step", at(protocol.PhaseAdmitted, "", 0), finish(protocol.PhasePrepared, nil), protocol.CodePrecondition, nil},
		{"other pending step", at(protocol.PhaseMigrated, protocol.StepStart, 1), finish(protocol.PhaseStarted, nil), protocol.CodePrecondition, nil},
		{"skipped phase", at(protocol.PhaseAdmitted, protocol.StepPrepare, 0), finish(protocol.PhaseBackedUp, nil), protocol.CodePrecondition, nil},
		{"backup without a label", at(protocol.PhasePrepared, protocol.StepBackup, 0), finish(protocol.PhaseBackedUp, nil), protocol.CodePrecondition, nil},
		{"missing proof", at(protocol.PhaseQuiescent, "", 0), finish(protocol.PhaseMaintenanceProved, nil), protocol.CodePrecondition, nil},
		{"unexpected proof", at(protocol.PhaseAdmitted, protocol.StepPrepare, 0), finish(protocol.PhasePrepared, next(0)), protocol.CodePrecondition, nil},
		{"repeated proof", at(protocol.PhaseStarted, "", 2), finish(protocol.PhaseStarted, next(1)), protocol.CodePrecondition, nil},
		{"serving proof instead of the test ban", at(protocol.PhaseStarted, "", 4), finish(protocol.PhaseStarted, next(4)), protocol.CodePrecondition, nil},
		{"ready without every proof", at(protocol.PhaseSmoke, "", 5), finish(protocol.PhaseReadyToCommit, nil), protocol.CodePrecondition, nil},
		{"ready without smoke", at(protocol.PhaseStarted, "", 6), finish(protocol.PhaseReadyToCommit, nil), protocol.CodePrecondition, nil},
		{"committed without an outcome", at(protocol.PhaseReadyToCommit, "", 6), finish(protocol.PhaseCommitted, nil), protocol.CodePrecondition, nil},
		{"complete before the commit", at(protocol.PhaseReadyToCommit, "", 6), finish(protocol.PhaseComplete, nil), protocol.CodePrecondition, nil},
		{"complete before cleanup", with(committed, cleaned(protocol.CleanupUnknown)), finish(protocol.PhaseComplete, nil), protocol.CodePrecondition, nil},
		{"complete with a proof", committed, finish(protocol.PhaseComplete, next(0)), protocol.CodePrecondition, nil},
		{"restore without proofs", with(deploy, recovering(plain(protocol.ActionRestorePrevious))), finish(protocol.PhaseReadyToCommit, nil), protocol.CodePrecondition, nil},
	})
}

func TestFinish_KeepsTheProofsOfItsInput(t *testing.T) {
	_, deploy := load(t).owned(t, protocol.ModeDeploy)
	backing := proofs(6)
	j := with(deploy, running(protocol.PhaseStarted))
	j.Proofs = backing[:2]
	if _, err := delivery.Finish(j, protocol.PhaseStarted, ptr(proofHash(40))); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(backing, proofs(6)) {
		t.Error("Finish wrote into the array behind its input")
	}
}

func TestCleanup(t *testing.T) {
	f := load(t)
	owned, admitted := f.owned(t, protocol.ModeDeploy)
	cleanup := func(next protocol.Cleanup, maintenanceFailed bool) func(journal) (journal, error) {
		return func(j journal) (journal, error) { return delivery.Cleanup(j, next, nil, maintenanceFailed) }
	}
	completion := f.completion(owned, protocol.TerminalSucceeded)
	settled := func(next protocol.Cleanup) func(journal) (journal, error) {
		return func(j journal) (journal, error) { return delivery.Cleanup(j, next, completion, false) }
	}
	unrelated := with(*completion, func(c *protocol.Completion) { c.Binding.Generation-- })
	unsettled := with(admitted, running(protocol.PhaseReadyToCommit, proved(6)))
	ends := func(outcome protocol.Outcome) func(*journal) {
		return func(j *journal) {
			j.Phase, j.Outcome, j.Cleanup = protocol.PhaseFailed, outcome, protocol.CleanupRunning
		}
	}
	during := with(admitted, running(protocol.PhaseFailed, cleaned(protocol.CleanupRunning), func(j *journal) { j.Outcome = protocol.OutcomeFailed }))
	committed := with(admitted, running(protocol.PhaseCommitted, func(j *journal) { j.Outcome = protocol.OutcomeSucceeded }))
	repairing := with(admitted, recovering(f.repair("v0.10.1"), quiesced))
	broken := func(j *journal) { j.MaintenanceFailed = true }
	requireJournals(t, []journalCase{
		{"never started", admitted, cleanup(protocol.CleanupRunning, false), "", ends(protocol.OutcomeFailed)},
		{"between steps", with(admitted, running(protocol.PhasePrepared)), cleanup(protocol.CleanupRunning, false), "", ends(protocol.OutcomeFailed)},
		{"during a step", with(admitted, running(protocol.PhaseRendered, pending(protocol.StepMigrate))), cleanup(protocol.CleanupRunning, false), "", ends(protocol.OutcomeUnknown)},
		{"after a recorded failure", with(admitted, running(protocol.PhaseFailed, func(j *journal) {
			j.Outcome = protocol.OutcomeManualRequired
		})), cleanup(protocol.CleanupRunning, false), "", ends(protocol.OutcomeManualRequired)},
		{"interrupted cleanup", during, cleanup(protocol.CleanupRunning, false), "", nil},
		{"uncertain cleanup", with(during, cleaned(protocol.CleanupUnknown), broken), cleanup(protocol.CleanupRunning, false), "", cleaned(protocol.CleanupRunning)},
		{"committed", committed, settled(protocol.CleanupRunning), "", cleaned(protocol.CleanupRunning)},
		{"completion before the journal write", unsettled, settled(protocol.CleanupRunning), "", cleaned(protocol.CleanupRunning)},
		{"completion before the journal write, done", with(unsettled, cleaned(protocol.CleanupRunning)), settled(protocol.CleanupDone), "", cleaned(protocol.CleanupDone)},
		{"ready without a completion", unsettled, cleanup(protocol.CleanupRunning, false), "", ends(protocol.OutcomeFailed)},
		{"completion of an earlier operation", unsettled, func(j journal) (journal, error) {
			return delivery.Cleanup(j, protocol.CleanupRunning, &unrelated, false)
		}, "", ends(protocol.OutcomeFailed)},
		{"committed without its completion", committed, cleanup(protocol.CleanupRunning, false), protocol.CodeUnsafeState, nil},
		{"completion beside a running journal", with(admitted, running(protocol.PhaseSmoke)), settled(protocol.CleanupRunning), protocol.CodeUnsafeState, nil},
		{"done", with(during, broken), cleanup(protocol.CleanupDone, false), "", func(j *journal) {
			j.Cleanup, j.MaintenanceFailed = protocol.CleanupDone, false
		}},
		{"unknown", during, cleanup(protocol.CleanupUnknown, true), "", func(j *journal) {
			j.Cleanup, j.MaintenanceFailed = protocol.CleanupUnknown, true
		}},
		{"maintenance fails in recovery", with(repairing, pending(protocol.StepQuiesce)), cleanup(protocol.CleanupPending, true), "", func(j *journal) {
			j.PendingStep, j.MaintenanceFailed, j.FinishedSteps = nil, true, []protocol.Step{protocol.StepQuiesce}
		}},
		{"maintenance returns in recovery", with(repairing, broken), cleanup(protocol.CleanupPending, false), "", func(j *journal) { j.MaintenanceFailed = false }},

		{"repeat a finished cleanup", with(during, cleaned(protocol.CleanupDone)), cleanup(protocol.CleanupRunning, false), protocol.CodePrecondition, nil},
		{"complete", with(committed, func(j *journal) { j.Phase = protocol.PhaseComplete }), settled(protocol.CleanupRunning), protocol.CodePrecondition, nil},
		{"done before running", admitted, cleanup(protocol.CleanupDone, false), protocol.CodePrecondition, nil},
		{"unknown before running", admitted, cleanup(protocol.CleanupUnknown, false), protocol.CodePrecondition, nil},
		{"done without maintenance", during, cleanup(protocol.CleanupDone, true), protocol.CodePrecondition, nil},
		{"invalid value", during, cleanup("finished", false), protocol.CodeInternal, nil},
		{"maintenance outside recovery", with(admitted, running(protocol.PhaseQuiescent, quiesced)), cleanup(protocol.CleanupPending, true), protocol.CodePrecondition, nil},
		{"maintenance before the stop", with(admitted, recovering(f.repair("v0.10.1"))), cleanup(protocol.CleanupPending, true), protocol.CodePrecondition, nil},
		{"maintenance after its proof", with(repairing, proved(1)), cleanup(protocol.CleanupPending, true), protocol.CodePrecondition, nil},
		{"maintenance during another step", with(repairing, pending(protocol.StepPrepare)), cleanup(protocol.CleanupPending, true), protocol.CodePrecondition, nil},
		{"maintenance returns during its step", with(repairing, pending(protocol.StepQuiesce)), cleanup(protocol.CleanupPending, false), protocol.CodePrecondition, nil},
		{"maintenance without an executor", with(repairing, cleaned(protocol.CleanupDone)), cleanup(protocol.CleanupPending, true), protocol.CodePrecondition, nil},
	})
}

func TestRecover(t *testing.T) {
	f := load(t)
	s, admitted := f.owned(t, protocol.ModeDeploy)
	recoverWith := func(r protocol.Recovery) func(journal) (journal, error) {
		return func(j journal) (journal, error) { return delivery.Recover(s, j, 9, r, proven) }
	}
	ended := with(admitted, running(protocol.PhaseFailed, proved(2), pending(protocol.StepPrepare), cleaned(protocol.CleanupDone), func(j *journal) {
		j.Outcome = protocol.OutcomeUnknown
	}))
	unknown := with(ended, cleaned(protocol.CleanupUnknown))
	abort, restore := plain(protocol.ActionAbortUnchanged), plain(protocol.ActionRestorePrevious)
	repair, back := f.repair("v0.10.1"), f.returning()
	records := func(r protocol.Recovery) func(*journal) {
		return func(j *journal) {
			j.Phase, j.Outcome, j.Recovery = protocol.PhaseRecovering, protocol.OutcomeInProgress, &r
			if r.ProposedInstalled != nil {
				j.ProposedInstalled = r.ProposedInstalled
			}
		}
	}
	edited := func(r protocol.Recovery, edit func(*protocol.Installed)) protocol.Recovery {
		r.ProposedInstalled = ptr(with(*r.ProposedInstalled, edit))
		return r
	}
	migrating := func(r protocol.Recovery) protocol.Recovery {
		r.Migrate = true
		return r
	}
	intents := map[string]func(*journal){
		"quiesce":    quiesced,
		"activation": func(j *journal) { j.ActivationIntent = true },
		"host write": func(j *journal) { j.HostWriteIntent = true },
		"render":     func(j *journal) { j.RenderIntent = true },
		"migration":  func(j *journal) { j.MigrationIntent = true },
		"startup":    func(j *journal) { j.StartupIntent = true },
	}
	proposed := with(ended, func(j *journal) { j.ProposedInstalled = repair.ProposedInstalled })
	cases := []journalCase{
		{"abort", ended, recoverWith(abort), "", records(abort)},
		{"restore", ended, recoverWith(restore), "", records(restore)},
		{"repair", ended, recoverWith(repair), "", records(repair)},
		{"repair with a migration", ended, recoverWith(migrating(repair)), "", records(migrating(repair))},
		{"repair after an uncertain cleanup", unknown, recoverWith(repair), "", records(repair)},
		{"return to the previous release", ended, recoverWith(back), "", records(back)},
		{"repeat", with(ended, records(repair)), recoverWith(repair), "", nil},
		{"return after another proposal", proposed, recoverWith(back), "", records(back)},
		{"newer proposal", proposed, recoverWith(f.repair("v0.10.2")), "", records(f.repair("v0.10.2"))},

		{"older proposal", proposed, recoverWith(f.repair("v0.10.0")), protocol.CodePrecondition, nil},
		{"abort after an uncertain cleanup", unknown, recoverWith(abort), protocol.CodePrecondition, nil},
		{"restore after an uncertain cleanup", unknown, recoverWith(restore), protocol.CodePrecondition, nil},
		{"cleanup pending", with(ended, cleaned(protocol.CleanupPending)), recoverWith(repair), protocol.CodePrecondition, nil},
		{"cleanup running", with(ended, cleaned(protocol.CleanupRunning)), recoverWith(repair), protocol.CodePrecondition, nil},
		{"committed", with(ended, func(j *journal) { j.Phase = protocol.PhaseCommitted }), recoverWith(repair), protocol.CodeUnsafeState, nil},
		{"complete", with(ended, func(j *journal) { j.Phase = protocol.PhaseComplete }), recoverWith(repair), protocol.CodeUnsafeState, nil},
		{"abort with a migration", ended, recoverWith(migrating(abort)), protocol.CodePrecondition, nil},
		{"restore with a migration", ended, recoverWith(migrating(restore)), protocol.CodePrecondition, nil},
		{"return with a migration", ended, recoverWith(migrating(back)), protocol.CodePrecondition, nil},
		{"proposal below the floor", ended, recoverWith(f.repair("v0.9.7")), protocol.CodePrecondition, nil},
		{
			"proposal with another floor", ended,
			recoverWith(edited(back, func(i *protocol.Installed) { i.MinimumTag = "v0.10.0" })), protocol.CodePrecondition, nil,
		},
		{
			"proposal with an unapplied configuration", ended,
			recoverWith(edited(repair, func(i *protocol.Installed) { i.AppliedConfigRevision = 2 })), protocol.CodePrecondition, nil,
		},
		{"repair without a proposal", ended, recoverWith(plain(protocol.ActionSettleRepaired)), protocol.CodeInvalidRequest, nil},
		{"abort with a proposal", ended, recoverWith(protocol.Recovery{
			Action: protocol.ActionAbortUnchanged, EvidenceHash: proofHash(1), ProposedInstalled: repair.ProposedInstalled,
		}), protocol.CodeInvalidRequest, nil},
	}
	for name, intent := range intents {
		touched := with(ended, intent)
		cases = append(cases,
			journalCase{"repair after " + name, touched, recoverWith(repair), "", records(repair)},
			journalCase{"abort after " + name, touched, recoverWith(abort), protocol.CodePrecondition, nil},
		)
		if name == "quiesce" || name == "activation" {
			cases = append(cases, journalCase{"restore after " + name, touched, recoverWith(restore), "", records(restore)})
		} else {
			cases = append(cases, journalCase{"restore after " + name, touched, recoverWith(restore), protocol.CodePrecondition, nil})
		}
	}
	requireJournals(t, cases)
}

func TestRecover_NeedsProofBeforeAnOlderReleaseReturns(t *testing.T) {
	f := load(t)
	s, admitted := f.owned(t, protocol.ModeDeploy)
	ended := with(admitted, running(protocol.PhaseFailed, cleaned(protocol.CleanupDone), quiesced))
	dispatched := func(j *journal) {
		j.MigrationIntent, j.SchemaBefore, j.Migration = true, ptr("27:28"), dispatch(0, j.Request.Release.SourceCommit)
		j.HighWater = &j.Request.Release
	}
	started := func(j *journal) { j.StartupIntent, j.HighWater = true, &j.Request.Release }
	returned := func(j *journal) {
		j.Recovery, j.ProposedInstalled = ptr(f.returning()), f.returning().ProposedInstalled
	}
	repaired := func(j *journal) { j.HighWater = &f.repair("v0.10.5").ProposedInstalled.Release }
	previousRan := func(j *journal) { j.HighWater = &j.Previous.Release }
	between, target := f.repair("v0.9.10"), f.repair("v0.10.0")
	back := f.returning()
	newBundle := back
	newBundle.ProposedInstalled = ptr(with(*back.ProposedInstalled, func(i *protocol.Installed) { i.BundleHash = proofHash(77) }))
	older := back
	older.ProposedInstalled = ptr(with(*back.ProposedInstalled, func(i *protocol.Installed) { i.Release.Tag = "v0.9.8" }))
	none := delivery.PreviousChecks{}
	schema, documents := delivery.PreviousChecks{SchemaUnchanged: true}, delivery.PreviousChecks{SameDocuments: true}
	for _, tc := range []struct {
		name    string
		from    journal
		r       protocol.Recovery
		checks  delivery.PreviousChecks
		accepts bool
	}{
		{"nothing dispatched or started", ended, back, none, true},
		{"migration, nothing proved", with(ended, dispatched), back, none, false},
		{"migration, only documents proved", with(ended, dispatched), back, documents, false},
		{"migration, schema proved", with(ended, dispatched), back, schema, true},
		{"start, nothing proved", with(ended, started), back, none, false},
		{"start, only schema proved", with(ended, started), back, schema, false},
		{"start, documents proved", with(ended, started), back, documents, true},
		{"both, only schema proved", with(ended, dispatched, started), back, schema, false},
		{"both, only documents proved", with(ended, dispatched, started), back, documents, false},
		{"both proved", with(ended, dispatched, started), back, proven, true},
		{"previous release with new host files, nothing proved", with(ended, dispatched, started), newBundle, none, false},
		{"previous release with new host files, both proved", with(ended, dispatched, started), newBundle, proven, true},
		{"release below the previous one after a migration", with(ended, dispatched), older, none, false},
		{"release between the previous one and the target, nothing proved", with(ended, started), between, none, false},
		{"between, only schema proved", with(ended, started), between, schema, false},
		{"between, documents proved", with(ended, started), between, documents, true},
		{"between after a migration, nothing proved", with(ended, dispatched), between, none, false},
		{"between after a migration, both proved", with(ended, dispatched, started), between, proven, true},
		{"between when nothing newer ran", ended, between, none, true},
		{"between after a return to the previous release", with(ended, started, returned), between, none, false},
		{"previous release again after its own start", with(ended, previousRan), back, none, true},
		{"the target again", with(ended, dispatched, started), target, none, true},
		{"the target after a newer repair ran", with(ended, dispatched, started, repaired), target, none, false},
		{"the target after a newer repair ran, both proved", with(ended, dispatched, started, repaired), target, proven, true},
		{"newer release needs neither", with(ended, dispatched, started), f.repair("v0.10.1"), none, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := delivery.Recover(s, tc.from, 9, tc.r, tc.checks)
			want := protocol.CodePrecondition
			if tc.accepts {
				want = ""
			}
			if got := refusal(t, err); got != want {
				t.Errorf("refusal = %q, want %q", got, want)
			}
		})
	}
}

func TestRecover_ChecksTheDeliveryState(t *testing.T) {
	f := load(t)
	s, admitted := f.owned(t, protocol.ModeDeploy)
	ended := with(admitted, running(protocol.PhaseFailed, cleaned(protocol.CleanupDone)))
	repair := f.repair("v0.10.1")
	at := func(revision, applied uint64) protocol.Recovery {
		r := repair
		r.ProposedInstalled = ptr(with(*repair.ProposedInstalled, func(i *protocol.Installed) {
			i.ConfigRevision, i.AppliedConfigRevision = revision, applied
		}))
		return r
	}
	open := with(s, func(s *state) { s.ConfigChange = change(3, &admitted.Binding) })
	raised := with(s, func(s *state) { s.Expectation.Installed.MinimumTag = "v0.9.10" })
	onRaised := repair
	onRaised.ProposedInstalled = ptr(with(*repair.ProposedInstalled, func(i *protocol.Installed) { i.MinimumTag = "v0.9.10" }))
	for _, tc := range []struct {
		name     string
		s        state
		revision uint64
		r        protocol.Recovery
		code     protocol.ErrorCode
	}{
		{"current state", s, 9, repair, ""},
		{"configuration that this repair will change", s, 9, at(4, 4), ""},
		{"open change", open, 9, at(4, 4), ""},
		{"raised floor", raised, 9, onRaised, ""},
		{"no owner", f.idle(), 9, repair, protocol.CodeNotOwned},
		{"another owner", with(s, func(s *state) { s.Owner = ptr(with(*s.Owner, func(b *protocol.Binding) { b.Generation++ })) }), 9, repair, protocol.CodeNotOwned},
		{"completed", with(s, func(s *state) { s.Completion = f.completion(*s, protocol.TerminalSucceeded) }), 9, repair, protocol.CodeUnsafeState},
		{"another revision", s, 8, repair, protocol.CodeStale},
		{"polling", with(s, func(s *state) { s.Expectation.Paused = false }), 9, repair, protocol.CodeNotPaused},
		{"abort beside an open change", open, 9, plain(protocol.ActionAbortUnchanged), protocol.CodePrecondition},
		{"open change that the proposal ignores", open, 9, repair, protocol.CodePrecondition},
		{"skipped configuration", s, 9, at(5, 5), protocol.CodePrecondition},
		{"older configuration", s, 9, at(2, 2), protocol.CodePrecondition},
		{"unapplied configuration", s, 9, at(4, 3), protocol.CodePrecondition},
		{"floor before the raise", raised, 9, repair, protocol.CodePrecondition},
		{"below the raised floor", raised, 9, with(onRaised, func(r *protocol.Recovery) {
			r.ProposedInstalled = ptr(with(*r.ProposedInstalled, func(i *protocol.Installed) { i.Release.Tag = "v0.9.9" }))
		}), protocol.CodePrecondition},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := delivery.Recover(tc.s, ended, tc.revision, tc.r, proven)
			if got := refusal(t, err); got != tc.code {
				t.Errorf("refusal = %q, want %q", got, tc.code)
			}
		})
	}
}

func TestEvidenceMode(t *testing.T) {
	_, j := load(t).owned(t, protocol.ModeDeploy)
	for tag, want := range map[protocol.Tag]protocol.Mode{
		"v0.9.8": protocol.ModeRollback, "v0.9.9": protocol.ModeDeploy, "v0.9.10": protocol.ModeDeploy, "v0.11.0": protocol.ModeDeploy,
	} {
		if got := delivery.EvidenceMode(j, protocol.Release{Tag: tag}); got != want {
			t.Errorf("EvidenceMode(%s) = %s, want %s", tag, got, want)
		}
	}
}

func TestReturnsToPrevious(t *testing.T) {
	f := load(t)
	s, j := f.owned(t, protocol.ModeDeploy)
	replaced := with(s, func(s *state) {
		i := &s.Expectation.Installed
		i.ConfigRevision, i.BundleHash, i.BundleCommit = 4, proofHash(77), newCommit
	})
	adopted := func(i *protocol.Installed) { i.BundleHash, i.BundleCommit = proofHash(77), newCommit }
	for _, tc := range []struct {
		name string
		s    state
		edit func(*protocol.Installed)
		want bool
	}{
		{"same snapshot", s, func(*protocol.Installed) {}, true},
		{"raised floor and new revisions", s, func(i *protocol.Installed) {
			i.MinimumTag, i.ConfigRevision, i.AppliedConfigRevision = "v0.9.9", 5, 5
		}, true},
		{"another image", s, func(i *protocol.Installed) { i.Web = proofHash(78) }, false},
		{"unenrolled host files", s, adopted, false},
		{"host files enrolled by the repair", replaced, adopted, true},
		{"host files from before the repair", replaced, func(*protocol.Installed) {}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := delivery.ReturnsToPrevious(tc.s, j, with(j.Previous, tc.edit)); got != tc.want {
				t.Errorf("ReturnsToPrevious = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestRecover_ReturnsWithTheHostFilesOfTheRepair(t *testing.T) {
	f := load(t)
	s, admitted := f.owned(t, protocol.ModeDeploy)
	ended := with(admitted, running(protocol.PhaseFailed, cleaned(protocol.CleanupDone), quiesced))
	ended.ProposedInstalled = f.repair("v0.10.1").ProposedInstalled
	back := f.returning()
	back.ProposedInstalled = ptr(with(*back.ProposedInstalled, func(i *protocol.Installed) { i.BundleHash = proofHash(77) }))
	if _, err := delivery.Recover(s, ended, 9, back, proven); err != nil {
		t.Errorf("Recover = %v, want the previous release accepted after a newer proposal", err)
	}
	back.Migrate = true
	if _, err := delivery.Recover(s, ended, 9, back, proven); refusal(t, err) != protocol.CodePrecondition {
		t.Errorf("Recover with a migration = %v", err)
	}
}

func TestSettle(t *testing.T) {
	f := load(t)
	_, admitted := f.owned(t, protocol.ModeDeploy)
	settle := func(outcome protocol.Outcome) func(journal) (journal, error) {
		return func(j journal) (journal, error) { return delivery.Settle(j, outcome) }
	}
	ends := func(phase protocol.Phase, outcome protocol.Outcome) func(*journal) {
		return func(j *journal) { j.Phase, j.Outcome = phase, outcome }
	}
	ready := func(r *protocol.Recovery) journal {
		return with(admitted, running(protocol.PhaseReadyToCommit, func(j *journal) { j.Recovery = r }))
	}
	recoveries := map[protocol.Outcome]*protocol.Recovery{
		protocol.OutcomeSucceeded: nil,
		protocol.OutcomeAborted:   ptr(plain(protocol.ActionAbortUnchanged)),
		protocol.OutcomeRestored:  ptr(plain(protocol.ActionRestorePrevious)),
		protocol.OutcomeRepaired:  ptr(f.repair("v0.10.1")),
	}
	var cases []journalCase
	for want, r := range recoveries {
		for _, outcome := range protocol.Outcomes() {
			tc := journalCase{string(want) + " as " + string(outcome), ready(r), settle(outcome), protocol.CodePrecondition, nil}
			if outcome == want {
				tc.code, tc.want = "", ends(protocol.PhaseCommitted, want)
			}
			cases = append(cases, tc)
		}
	}
	middle := with(admitted, running(protocol.PhaseRendered, pending(protocol.StepMigrate)))
	for _, outcome := range []protocol.Outcome{protocol.OutcomeFailed, protocol.OutcomeUnknown, protocol.OutcomeManualRequired} {
		cases = append(cases,
			journalCase{"record " + string(outcome), middle, settle(outcome), "", ends(protocol.PhaseFailed, outcome)},
			journalCase{"record " + string(outcome) + " after the end", with(middle, cleaned(protocol.CleanupDone)), settle(outcome), protocol.CodePrecondition, nil},
			journalCase{"record " + string(outcome) + " twice", with(middle, ends(protocol.PhaseFailed, outcome)), settle(outcome), protocol.CodePrecondition, nil},
			journalCase{"record " + string(outcome) + " after the commit", with(ready(nil), ends(protocol.PhaseCommitted, protocol.OutcomeSucceeded)), settle(outcome), protocol.CodePrecondition, nil},
		)
	}
	cases = append(cases,
		journalCase{"commit before it is ready", middle, settle(protocol.OutcomeSucceeded), protocol.CodePrecondition, nil},
		journalCase{"commit during a step", with(ready(nil), pending(protocol.StepActivate)), settle(protocol.OutcomeSucceeded), protocol.CodePrecondition, nil},
		journalCase{"commit twice", with(ready(nil), ends(protocol.PhaseCommitted, protocol.OutcomeSucceeded)), settle(protocol.OutcomeSucceeded), protocol.CodePrecondition, nil},
		journalCase{"repair the journal after a crash", with(ready(nil), func(j *journal) { j.Executor = ptr(executor(0)) }), settle(protocol.OutcomeSucceeded), "", ends(protocol.PhaseCommitted, protocol.OutcomeSucceeded)},
	)
	requireJournals(t, cases)
}
