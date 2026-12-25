package delivery_test

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type truth struct {
	moved, ran     protocol.Tag
	units, serving protocol.Tag
	edge           bool
	dispatched     map[uint64]bool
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
}

func untouched(j journal) truth {
	tag := j.Previous.Release.Tag
	return truth{units: tag, serving: tag, edge: true}
}

func wanted(j journal) protocol.Installed {
	if j.Recovery != nil && j.Recovery.ProposedInstalled != nil {
		return *j.Recovery.ProposedInstalled
	}
	return j.Previous
}

func (h host) wantedTag(j journal) protocol.Tag {
	if j.Recovery == nil {
		return j.Request.Release.Tag
	}
	return wanted(j).Release.Tag
}

func highest(tags ...protocol.Tag) protocol.Tag {
	return slices.MaxFunc(tags, protocol.Tag.Compare)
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
		if err != nil {
			h.tb.Fatalf("exit: a completed operation could not settle: %v", err)
		}
		journalled("settle", repaired, nil)
	case completed:
		if released, err := delivery.Release(w.s, j.Binding); err == nil && j.Cleanup == protocol.CleanupDone {
			next := w
			next.s = released
			add("release", next)
		}
	default:
		h.claimEdges(w, journalled)
		h.operatorEdges(w, journalled)
		h.executorEdges(w, add)
	}
	h.cleanupEdges(w, completed, add)
	return out
}

func (h host) cleanupEdges(w world, completed bool, add func(string, world)) {
	for _, next := range protocol.Cleanups()[1:] {
		for _, broken := range []bool{false, true} {
			if completed && broken {
				continue
			}
			cleaned, err := delivery.Cleanup(*w.j, next, w.s.Completion, broken)
			if err != nil {
				continue
			}
			after := w
			after.j = &cleaned
			if next == protocol.CleanupDone && !completed && cleaned.QuiesceIntent {
				after.truth.serving, after.truth.edge = "", false
			}
			add(fmt.Sprintf("cleanup %s %t", next, broken), after)
		}
	}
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

func (h host) checks(w world) delivery.PreviousChecks {
	return delivery.PreviousChecks{SchemaUnchanged: w.truth.moved == "", SameDocuments: h.sameDocuments}
}

type repair struct {
	name   string
	must   bool
	record protocol.Recovery
}

func (h host) repairs(w world) []repair {
	j := *w.j
	planned := h.newer(w, false)
	planned.ProposedInstalled = ptr(with(*planned.ProposedInstalled, func(i *protocol.Installed) {
		i.ConfigRevision = w.s.Expectation.Installed.ConfigRevision + 1
		i.AppliedConfigRevision = i.ConfigRevision
	}))
	out := []repair{
		{"newer", true, h.newer(w, false)},
		{"newer with a migration", true, h.newer(w, true)},
		{"newer with a new configuration", true, planned},
		{"previous", h.returnable(w), h.proposal(w, j.Previous)},
	}
	last := j.Request.Release.Tag
	if j.ProposedInstalled != nil {
		last = highest(last, j.ProposedInstalled.Release.Tag)
	}
	if between := nextTag(h.tb, j.Previous.Release.Tag); between.Compare(last) < 0 {
		i := h.f.target(j.Request)
		i.Release.Tag, i.Release.SourceCommit = between, newCommit
		out = append(out, repair{"between", false, h.proposal(w, i)})
	}
	if j.Request.Mode == protocol.ModeDeploy {
		again := h.proposal(w, h.f.target(j.Request))
		again.Migrate = true
		out = append(out, repair{"target", false, again})
	}
	return out
}

func (h host) operatorEdges(w world, journalled func(string, journal, error)) {
	revision := w.s.Expectation.Revision
	for _, action := range delivery.AllowedActions(w.s, *w.j) {
		if action != protocol.ActionSettleRepaired {
			next, err := delivery.Recover(w.s, *w.j, revision, plain(action), delivery.PreviousChecks{})
			if err != nil {
				h.tb.Fatalf("allowed_actions: %s was offered and refused", action)
			}
			journalled("recover "+string(action), next, nil)
			continue
		}
		for _, r := range h.repairs(w) {
			next, err := delivery.Recover(w.s, *w.j, revision, r.record, h.checks(w))
			if err != nil && r.must {
				h.tb.Fatalf("exit: a repair with the %s release was refused from %s", r.name, describe(w))
			}
			journalled("recover "+r.name, next, err)
		}
	}
}

func (h host) returnable(w world) bool {
	schema := w.j.Migration == nil || w.truth.moved == ""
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

func (h host) newer(w world, migrate bool) protocol.Recovery {
	i := h.f.target(w.j.Request)
	known := []protocol.Tag{i.Release.Tag, w.j.Previous.Release.Tag, w.s.Expectation.Installed.MinimumTag}
	if w.j.ProposedInstalled != nil {
		known = append(known, w.j.ProposedInstalled.Release.Tag)
	}
	if w.j.HighWater != nil {
		known = append(known, w.j.HighWater.Tag)
	}
	i.Release.Tag, i.Release.SourceCommit = nextTag(h.tb, highest(known...)), newCommit
	r := h.proposal(w, i)
	r.Migrate = migrate
	return r
}

func nextTag(tb testing.TB, tag protocol.Tag) protocol.Tag {
	tb.Helper()
	dot := strings.LastIndexByte(string(tag), '.')
	patch, err := strconv.Atoi(string(tag[dot+1:]))
	if err != nil {
		tb.Fatal(err)
	}
	if patch < 999 {
		return tag[:dot+1] + protocol.Tag(strconv.Itoa(patch+1))
	}
	middle := strings.IndexByte(string(tag), '.')
	minor, err := strconv.Atoi(string(tag[middle+1 : dot]))
	if err != nil {
		tb.Fatal(err)
	}
	return tag[:middle+1] + protocol.Tag(strconv.Itoa(minor+1)) + ".0"
}

func (h host) executorEdges(w world, add func(string, world)) {
	j := *w.j
	if w.s.ConfigChange == nil {
		for _, step := range protocol.Steps() {
			h.beginEdges(w, step, add)
		}
		h.finishEdges(w, add)
	}
	for _, outcome := range protocol.Outcomes() {
		next, err := delivery.Settle(j, outcome)
		if err == nil && next.Phase != protocol.PhaseCommitted {
			after := w
			after.j = &next
			add("record "+string(outcome), after)
		}
	}
	for _, broken := range []bool{false, true} {
		next, err := delivery.Cleanup(j, protocol.CleanupPending, w.s.Completion, broken)
		if err != nil {
			continue
		}
		after := w
		after.j = &next
		if j.PendingStep != nil {
			after.truth.serving, after.truth.edge = "", false
		}
		add(fmt.Sprintf("maintenance failed %t", broken), after)
	}
	h.stateEdges(w, add)
}

func (h host) finishEdges(w world, add func(string, world)) {
	j := *w.j
	if j.PendingStep != nil && *j.PendingStep == protocol.StepBackup {
		j.BackupLabel = ptr("20261220-010000F")
	}
	fresh := proofHash(byte(len(j.Proofs)))
	for _, phase := range protocol.Phases() {
		for _, proof := range []*protocol.Hash{nil, &fresh} {
			next, err := delivery.Finish(j, phase, proof)
			if err != nil {
				continue
			}
			after := w
			after.j = &next
			if j.PendingStep != nil {
				after.truth = h.finishEffect(w, *j.PendingStep)
			}
			add("finish "+string(phase), after)
		}
	}
}

func (h host) finishEffect(w world, step protocol.Step) truth {
	t := w.truth
	target := h.wantedTag(*w.j)
	switch step {
	case protocol.StepQuiesce:
		t.serving, t.edge = "", false
	case protocol.StepRender:
		t.units = target
	case protocol.StepStart:
		if t.units != target {
			h.tb.Fatalf("installed: started %s while the units name %q, from %s", target, t.units, describe(w))
		}
		t.serving = target
	case protocol.StepSwitchEdge:
		if t.serving != target {
			h.tb.Fatalf("installed: the edge opened before %s ran, from %s", target, describe(w))
		}
		t.edge = true
	}
	return t
}

func (h host) beginEdges(w world, step protocol.Step, add func(string, world)) {
	j := *w.j
	var run *protocol.MigrationRun
	target := h.wantedTag(j)
	if step == protocol.StepMigrate && j.Executor != nil {
		source := j.Request.Release.SourceCommit
		if j.Recovery != nil {
			source = wanted(j).Release.SourceCommit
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
	if slices.Contains([]protocol.Step{protocol.StepHostApply, protocol.StepRender, protocol.StepMigrate, protocol.StepStart}, step) && w.truth.serving != "" {
		h.tb.Fatalf("stopped_first: %s began while %s could serve, from %s", step, w.truth.serving, describe(w))
	}
	switch step {
	case protocol.StepRender:
		next.truth.units = ""
		add(name, next)
	case protocol.StepMigrate:
		h.checkDispatch(w, begun)
		next.truth.dispatched = map[uint64]bool{run.RecoveryAttempt: true}
		for attempt := range w.truth.dispatched {
			next.truth.dispatched[attempt] = true
		}
		add(name+" before its effect", next)
		raised := next
		raised.s = h.raise(next.s, target)
		add(name+" after the floor", raised)
		moved := target
		if w.truth.moved != "" {
			moved = highest(w.truth.moved, target)
		}
		next.truth.moved, raised.truth.moved = moved, moved
		add(name+" with its effect", next)
		add(name+" after the floor with its effect", raised)
	case protocol.StepActivate:
		add(name+" before its effect", next)
		next.s = h.raise(next.s, target)
		add(name+" with its effect", next)
	case protocol.StepStart:
		h.checkRun(w, target, "start")
		if target != j.Previous.Release.Tag {
			next.truth.ran = target
			if w.truth.ran != "" {
				next.truth.ran = highest(w.truth.ran, target)
			}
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
	case w.truth.units != h.wantedTag(begun):
		h.tb.Fatal("installed: a migration ran before its release was rendered")
	case begun.Recovery != nil && !begun.Recovery.Migrate:
		h.tb.Fatal("one_dispatch: a recovery migrated without the operator's choice")
	}
}

func (h host) checkRun(w world, tag protocol.Tag, during string) {
	if w.truth.moved != "" && tag.Compare(w.truth.moved) < 0 {
		h.tb.Fatalf("safe_release: %s of %s after %s moved the schema, from %s", during, tag, w.truth.moved, describe(w))
	}
	if w.truth.ran != "" && tag.Compare(w.truth.ran) < 0 && !h.sameDocuments {
		h.tb.Fatalf("safe_release: %s of %s after %s wrote documents, from %s", during, tag, w.truth.ran, describe(w))
	}
}

func (h host) raise(s state, to protocol.Tag) state {
	if to.Compare(s.Expectation.Installed.MinimumTag) > 0 {
		s.Expectation.Installed.MinimumTag = to
		s.Expectation.Revision++
	}
	return s
}

func repairable(j journal) bool {
	return j.Phase == protocol.PhaseRecovering && j.Recovery.Action == protocol.ActionSettleRepaired &&
		j.Executor != nil && j.Cleanup == protocol.CleanupPending && j.PendingStep == nil &&
		slices.Contains(j.FinishedSteps, protocol.StepQuiesce) &&
		!slices.Contains(j.FinishedSteps, protocol.StepRender) && !slices.Contains(j.FinishedSteps, protocol.StepStart)
}

func (h host) stateEdges(w world, add func(string, world)) {
	j := *w.j
	revision := w.s.Expectation.Revision
	next := w
	if repairable(j) {
		config := change(w.s.Expectation.Installed.ConfigRevision, w.s.Owner)
		if begun, err := delivery.BeginConfig(w.s, epoch, revision, *config); err == nil {
			next.s = begun
			add("begin config", next)
		}
	}
	if w.s.ConfigChange != nil {
		finished, err := delivery.FinishConfig(w.s, epoch, revision, delivery.FinishedConfig{
			ChangeID: w.s.ConfigChange.ChangeID, Recovery: &j.Binding, BundleHash: w.s.Expectation.Installed.BundleHash,
		})
		if err != nil {
			h.tb.Fatal("exit: an open recovery change could not finish")
		}
		next.s = finished
		add("finish config", next)
	}
	if j.Phase != protocol.PhaseReadyToCommit || j.Cleanup != protocol.CleanupPending {
		return
	}
	h.checkCommit(w)
	planned := j.Recovery != nil && j.Recovery.ProposedInstalled != nil &&
		j.Recovery.ProposedInstalled.ConfigRevision != w.s.Expectation.Installed.ConfigRevision
	committed, err := delivery.Commit(w.s, j, h.measured(w))
	if (err == nil) == (planned || w.s.ConfigChange != nil) {
		h.tb.Fatalf("proved_commit: Commit = %v from %s", err, describe(w))
	}
	if err == nil {
		next.s = committed
		add("commit", next)
	}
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
	target := h.wantedTag(j)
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
	case w.truth.units != target || w.truth.serving != target || !w.truth.edge:
		h.tb.Fatalf("installed: a commit of %s while %+v, from %s", target, w.truth, describe(w))
	case j.Recovery != nil && j.Recovery.Migrate && !w.truth.dispatched[attemptOf(j)]:
		h.tb.Fatal("installed: a repair committed without the migration that was asked for")
	}
	if !aborted {
		h.checkRun(w, target, "commit")
	}
}
