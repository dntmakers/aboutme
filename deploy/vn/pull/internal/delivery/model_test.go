package delivery_test

import (
	"fmt"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type truth struct {
	schemaMoved bool
	newerRan    bool
	dispatched  map[uint64]bool
}

type world struct {
	s     state
	j     *journal
	truth truth
}

type edge struct {
	name string
	next world
}

type host struct {
	tb            testing.TB
	f             fixture
	sameDocuments bool
	raises        bool
}

func (h host) edges(w world) []edge {
	var out []edge
	add := func(name string, next world) { out = append(out, edge{name, next}) }
	if w.j == nil {
		return nil
	}
	journalled := func(name string, j journal, err error) {
		if err == nil {
			next := w
			next.j = &j
			add(name, next)
		}
	}
	owned := w.s.Owner != nil
	completed := owned && w.s.Completion != nil && w.s.Completion.Binding == *w.s.Owner
	j := *w.j
	switch {
	case !owned:
		done, err := delivery.Finish(j, protocol.PhaseComplete, nil)
		journalled("complete", done, err)
		return out
	case completed && j.Phase != protocol.PhaseCommitted:
		repaired, err := delivery.Settle(j, protocol.Outcome(w.s.Completion.Outcome))
		journalled("settle", repaired, err)
		return out
	case completed:
		if released, err := delivery.Release(w.s, j.Binding); err == nil && j.Cleanup == protocol.CleanupDone {
			next := w
			next.s = released
			add("release", next)
		}
	default:
		h.claimEdges(w, journalled)
		h.operatorEdges(w, journalled)
		h.executorEdges(w, add, journalled)
	}
	for _, next := range protocol.Cleanups()[1:] {
		for _, broken := range []bool{false, true} {
			if completed && broken {
				continue
			}
			cleaned, err := delivery.Cleanup(j, next, broken)
			journalled(fmt.Sprintf("cleanup %s %t", next, broken), cleaned, err)
		}
	}
	return out
}

func (h host) claimEdges(w world, journalled func(string, journal, error)) {
	for _, attempt := range []uint64{0, attemptOf(*w.j), attemptOf(*w.j) + 1} {
		claimed, err := delivery.Claim(*w.j, executor(attempt))
		if err != nil {
			continue
		}
		if _, err := delivery.Claim(claimed, executor(attempt)); err == nil {
			h.tb.Fatal("single_start: a claimed journal was claimed again")
		}
		if _, err := delivery.Claim(claimed, executor(attempt+1)); err == nil {
			h.tb.Fatal("single_start: a claimed journal was claimed by the next attempt")
		}
		journalled("claim", claimed, nil)
	}
}

func attemptOf(j journal) uint64 {
	if j.Executor == nil {
		return 0
	}
	return j.Executor.RecoveryAttempt
}

func (h host) operatorEdges(w world, journalled func(string, journal, error)) {
	for _, action := range delivery.AllowedActions(w.s, *w.j) {
		if action != protocol.ActionSettleRepaired {
			next, err := delivery.Recover(*w.j, plain(action), delivery.PreviousChecks{})
			if err != nil {
				h.tb.Fatalf("allowed_actions: %s was offered and refused", action)
			}
			journalled("recover "+string(action), next, nil)
			continue
		}
		for _, migrate := range []bool{false, true} {
			next, err := delivery.Recover(*w.j, h.newer(w, migrate), delivery.PreviousChecks{})
			if err != nil {
				h.tb.Fatal("allowed_actions: a repair with a newer release was refused")
			}
			journalled(fmt.Sprintf("recover newer %t", migrate), next, nil)
		}
		next, err := delivery.Recover(*w.j, h.previous(w), delivery.PreviousChecks{
			SchemaUnchanged: !w.truth.schemaMoved, SameDocuments: h.sameDocuments,
		})
		if err != nil && h.returnable(w) {
			h.tb.Fatal("offline_exit: the previous release was refused although its checks pass")
		}
		journalled("recover previous", next, err)
	}
}

func (h host) returnable(w world) bool {
	schema := w.j.Migration == nil || !w.truth.schemaMoved
	documents := !w.j.StartupIntent || h.sameDocuments
	floor := w.j.Previous.Release.Tag.Compare(w.s.Expectation.Installed.MinimumTag) >= 0
	return schema && documents && floor
}

func (h host) proposal(w world, i protocol.Installed) protocol.Recovery {
	installed := w.s.Expectation.Installed
	i.MinimumTag = installed.MinimumTag
	i.ConfigRevision = installed.ConfigRevision
	if w.s.ConfigChange != nil {
		i.ConfigRevision++
	}
	i.AppliedConfigRevision = i.ConfigRevision
	return protocol.Recovery{Action: protocol.ActionSettleRepaired, EvidenceHash: proofHash(90), ProposedInstalled: &i}
}

func (h host) previous(w world) protocol.Recovery { return h.proposal(w, w.j.Previous) }

func (h host) newer(w world, migrate bool) protocol.Recovery {
	i := h.f.target(w.j.Request)
	for _, known := range []protocol.Tag{w.j.Previous.Release.Tag, w.s.Expectation.Installed.MinimumTag} {
		if known.Compare(i.Release.Tag) > 0 {
			i.Release.Tag = known
		}
	}
	if last := w.j.ProposedInstalled; last != nil && last.Release.Tag.Compare(i.Release.Tag) > 0 {
		i.Release.Tag = last.Release.Tag
	}
	i.Release.Tag = nextTag(h.tb, i.Release.Tag)
	i.Release.SourceCommit = newCommit
	r := h.proposal(w, i)
	r.Migrate = migrate
	return r
}

func nextTag(tb testing.TB, tag protocol.Tag) protocol.Tag {
	tb.Helper()
	var major, minor, patch int
	if _, err := fmt.Sscanf(string(tag), "v%d.%d.%d", &major, &minor, &patch); err != nil {
		tb.Fatal(err)
	}
	if patch++; patch > 999 {
		minor, patch = minor+1, 0
	}
	return protocol.Tag(fmt.Sprintf("v%d.%d.%d", major, minor, patch))
}

func returning(j journal) bool {
	return j.Recovery != nil && (j.Recovery.ProposedInstalled == nil ||
		j.Recovery.ProposedInstalled.Release == j.Previous.Release)
}

func (h host) executorEdges(w world, add func(string, world), journalled func(string, journal, error)) {
	j := *w.j
	for _, step := range protocol.Steps() {
		h.beginEdges(w, step, add)
	}
	if j.PendingStep != nil && *j.PendingStep == protocol.StepBackup {
		j.BackupLabel = ptr("20261220-010000F")
	}
	fresh := proofHash(byte(len(j.Proofs)))
	for _, phase := range protocol.Phases() {
		for _, proof := range []*protocol.Hash{nil, &fresh} {
			next, err := delivery.Finish(j, phase, proof)
			journalled("finish "+string(phase), next, err)
		}
	}
	for _, outcome := range protocol.Outcomes() {
		next, err := delivery.Settle(*w.j, outcome)
		if err == nil && next.Phase == protocol.PhaseCommitted {
			continue
		}
		journalled("record "+string(outcome), next, err)
	}
	for _, broken := range []bool{false, true} {
		next, err := delivery.Cleanup(*w.j, protocol.CleanupPending, broken)
		journalled(fmt.Sprintf("maintenance failed %t", broken), next, err)
	}
	h.stateEdges(w, add)
}

func (h host) beginEdges(w world, step protocol.Step, add func(string, world)) {
	j := *w.j
	var run *protocol.MigrationRun
	if step == protocol.StepMigrate && j.Executor != nil {
		source := j.Request.Release.SourceCommit
		if j.Recovery != nil && j.Recovery.ProposedInstalled != nil {
			source = j.Recovery.ProposedInstalled.Release.SourceCommit
		}
		run = dispatch(j.Executor.RecoveryAttempt, source)
		if j.SchemaBefore == nil {
			j.SchemaBefore = ptr("27:28")
		}
	}
	begun, err := delivery.Begin(j, step, run)
	if err != nil {
		return
	}
	next := w
	next.j = &begun
	name := "begin " + string(step)
	switch step {
	case protocol.StepMigrate:
		h.checkDispatch(w, begun)
		next.truth.dispatched = map[uint64]bool{run.RecoveryAttempt: true}
		for attempt := range w.truth.dispatched {
			next.truth.dispatched[attempt] = true
		}
		add(name+" before its effect", next)
		if h.raises {
			next.s = h.raise(next.s, w.s.Expectation.Installed.MinimumTag, begun.Request.Release.Tag)
			add(name+" after the floor", next)
		}
		next.truth.schemaMoved = true
		add(name+" with its effect", next)
	case protocol.StepActivate:
		add(name+" before its effect", next)
		next.s = h.raise(next.s, w.s.Expectation.Installed.MinimumTag, begun.Request.Release.Tag)
		add(name+" with its effect", next)
	case protocol.StepStart:
		if returning(begun) {
			h.checkReturn(w, "start")
		} else {
			next.truth.newerRan = true
			if !begun.StartupIntent {
				h.tb.Fatal("intent_before_effect: another release starts without its intent")
			}
		}
		add(name, next)
	default:
		add(name, next)
	}
}

func (h host) checkDispatch(w world, begun journal) {
	switch {
	case w.truth.dispatched[begun.Executor.RecoveryAttempt]:
		h.tb.Fatal("one_dispatch: an attempt dispatched its migration twice")
	case !begun.MigrationIntent || begun.Migration == nil || begun.SchemaBefore == nil:
		h.tb.Fatal("intent_before_effect: a migration was dispatched without its record")
	case !begun.QuiesceIntent || w.s.Completion != nil && w.s.Completion.Binding == begun.Binding:
		h.tb.Fatal("intent_before_effect: a migration was dispatched beside a serving release")
	case begun.Recovery != nil && !begun.Recovery.Migrate:
		h.tb.Fatal("one_dispatch: a recovery migrated without the operator's choice")
	}
}

func (h host) checkReturn(w world, during string) {
	if w.truth.schemaMoved || w.truth.newerRan && !h.sameDocuments {
		h.tb.Fatalf("safe_return: %s of the previous release after its schema or documents changed", during)
	}
}

func (h host) raise(s state, from, to protocol.Tag) state {
	if to.Compare(from) > 0 {
		s.Expectation.Installed.MinimumTag = to
		s.Expectation.Revision++
	}
	return s
}

func (h host) stateEdges(w world, add func(string, world)) {
	j := *w.j
	revision := w.s.Expectation.Revision
	next := w
	repairing := j.Phase == protocol.PhaseRecovering && j.Recovery.Action == protocol.ActionSettleRepaired &&
		j.Executor != nil && j.Cleanup == protocol.CleanupPending
	if repairing && j.QuiesceIntent && j.PendingStep == nil {
		config := change(w.s.Expectation.Installed.ConfigRevision, w.s.Owner)
		if begun, err := delivery.BeginConfig(w.s, epoch, revision, *config); err == nil {
			next.s = begun
			add("begin config", next)
		}
	}
	if repairing && w.s.ConfigChange != nil {
		finished, err := delivery.FinishConfig(w.s, epoch, revision, delivery.FinishedConfig{
			ChangeID: w.s.ConfigChange.ChangeID, Recovery: &j.Binding, BundleHash: w.s.Expectation.Installed.BundleHash,
		})
		if err != nil {
			h.tb.Fatal("exit: an open recovery change could not finish")
		}
		next.s = finished
		add("finish config", next)
	}
	if j.Phase != protocol.PhaseReadyToCommit {
		return
	}
	committed, err := delivery.Commit(w.s, h.measured(w))
	if err != nil {
		if w.s.ConfigChange == nil {
			h.tb.Fatalf("exit: a ready journal could not commit: %v", err)
		}
		return
	}
	h.checkCommit(w)
	next.s = committed
	add("commit", next)
}

func (h host) measured(w world) protocol.Completion {
	installed := w.s.Expectation.Installed
	c := protocol.Completion{Binding: w.j.Binding, Installed: installed, CommittedAt: now}
	switch {
	case w.j.Recovery == nil:
		c.Outcome, c.Installed = protocol.TerminalSucceeded, h.f.target(w.j.Request)
	case w.j.Recovery.Action == protocol.ActionAbortUnchanged:
		c.Outcome = protocol.TerminalAborted
		return c
	case w.j.Recovery.Action == protocol.ActionRestorePrevious:
		c.Outcome = protocol.TerminalRestored
		return c
	default:
		c.Outcome, c.Installed = protocol.TerminalRepaired, *w.j.Recovery.ProposedInstalled
	}
	c.Installed.MinimumTag = installed.MinimumTag
	c.Installed.ConfigRevision, c.Installed.AppliedConfigRevision = installed.ConfigRevision, installed.ConfigRevision
	return c
}

func (h host) checkCommit(w world) {
	j := *w.j
	aborted := j.Recovery != nil && j.Recovery.Action == protocol.ActionAbortUnchanged
	want := 6
	switch {
	case j.Recovery == nil && j.Request.Mode == protocol.ModeActivate:
		want = 3
	case j.Recovery != nil && (!j.QuiesceIntent || j.MaintenanceFailed):
		want = 5
	}
	switch {
	case !aborted && len(j.Proofs) != want:
		h.tb.Fatalf("proved_commit: %d proofs before the commit, want %d", len(j.Proofs), want)
	case aborted && (j.QuiesceIntent || j.ActivationIntent):
		h.tb.Fatal("proved_commit: a changed host was settled as unchanged")
	case j.PendingStep != nil || j.Executor == nil || j.Cleanup != protocol.CleanupPending:
		h.tb.Fatal("proved_commit: a commit without a live executor or with a pending step")
	case w.s.ConfigChange != nil:
		h.tb.Fatal("barrier: a commit passed an open configuration change")
	}
	if returning(j) {
		h.checkReturn(w, "commit")
	}
}

type intent struct {
	name string
	of   func(journal) bool
}

func intents() []intent {
	return []intent{
		{"quiesce", func(j journal) bool { return j.QuiesceIntent }},
		{"host write", func(j journal) bool { return j.HostWriteIntent }},
		{"render", func(j journal) bool { return j.RenderIntent }},
		{"migration", func(j journal) bool { return j.MigrationIntent }},
		{"startup", func(j journal) bool { return j.StartupIntent }},
		{"activation", func(j journal) bool { return j.ActivationIntent }},
	}
}

func broken(before, after world) string {
	was, is := before.s.Expectation, after.s.Expectation
	switch {
	case is.Revision < was.Revision, is.Generation < was.Generation, is.Generation > was.Generation+1:
		return "monotonic: a revision or generation went back or skipped"
	case is.Installed.ConfigRevision < was.Installed.ConfigRevision, is.Installed.ConfigRevision > was.Installed.ConfigRevision+1:
		return "monotonic: a configuration revision went back or skipped"
	case is.Installed.AppliedConfigRevision > is.Installed.ConfigRevision:
		return "configuration: an unknown configuration is marked applied"
	case is.Installed != was.Installed && is.Revision == was.Revision:
		return "monotonic: the installed snapshot changed without a revision"
	case before.s.Owner != nil && after.s.Owner == nil && (before.s.Completion == nil || before.s.Completion.Binding != *before.s.Owner):
		return "retained_owner: ownership ended without a completion"
	case before.s.Owner != nil && after.s.Owner != nil && *before.s.Owner != *after.s.Owner:
		return "retained_owner: one owner replaced another"
	case before.s.ConfigChange != nil && after.s.Owner != nil && before.s.Owner == nil:
		return "barrier: an admission passed an open configuration change"
	case after.s.ConfigChange != nil && !is.Paused:
		return "barrier: polling resumed beside an open configuration change"
	case before.j == nil || after.j == nil || before.j.Binding != after.j.Binding:
		return ""
	}
	return brokenJournal(*before.j, *after.j)
}

func brokenJournal(was, is journal) string {
	for _, i := range intents() {
		if i.of(was) && !i.of(is) {
			return "sticky_intents: " + i.name + " was cleared"
		}
	}
	switch {
	case was.Previous.Release != is.Previous.Release || was.Request.Nonce != is.Request.Nonce || was.CreatedAt != is.CreatedAt:
		return "identity: the operation changed"
	case was.SchemaBefore != nil && *was.SchemaBefore != *is.SchemaBefore:
		return "identity: the prior schema changed"
	case attemptOf(is) < attemptOf(was) || attemptOf(is) > attemptOf(was)+1:
		return "single_start: an attempt went back or skipped"
	case was.Phase == protocol.PhaseCommitted && is.Phase != protocol.PhaseCommitted && is.Phase != protocol.PhaseComplete:
		return "committed: a committed operation changed its result"
	case is.Phase == protocol.PhaseFailed && is.Outcome == protocol.OutcomeInProgress:
		return "outcome: a failure has no outcome"
	case is.PendingStep != nil && len(is.Proofs) > 6:
		return "proved_commit: too many proofs"
	}
	return ""
}
