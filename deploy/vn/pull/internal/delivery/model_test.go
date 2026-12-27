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

type contract struct{ migrations, documents int }

type truth struct {
	holds                  contract
	units, serving, writer protocol.Tag
	edge                   bool
	config                 uint64
	renewed                renewal
	dispatched             map[uint64]bool
}

type renewal struct{ stopped, rendered, started bool }

type world struct {
	s     state
	j     *journal
	truth truth
	first truth

	denied []protocol.SHA
}

type edge struct {
	name string
	next world
}

type host struct {
	tb    testing.TB
	f     fixture
	knows func(protocol.Tag) contract
	rules
}

type rules struct {
	denied  []protocol.Tag
	floors  map[protocol.Tag]protocol.Tag
	tracked protocol.Tag
}

func (r rules) permits(tag protocol.Tag) bool {
	floor, ok := r.floors[tag]
	return !slices.Contains(r.denied, tag) && (!ok || floor.Compare(tag) <= 0 && floor.Compare(r.tracked) <= 0)
}

func (h host) settled(tag protocol.Tag, holds contract) truth {
	return truth{holds: holds, units: tag, serving: tag, writer: tag, edge: true, config: 3}
}

var numbers = func() []protocol.ID {
	out := make([]protocol.ID, 256)
	for i := range out {
		out[i] = protocol.ID(i + 1)
	}
	return out
}()

func (c contract) versions() protocol.Versions {
	return protocol.Versions{Migrations: numbers[:c.migrations], Documents: numbers[:c.documents]}
}

func (h host) recover(w world, r protocol.Recovery) (journal, error) {
	return h.recoverAt(w, w.s.Expectation.Revision, r)
}

func (h host) requireRule(w world, name string, accepted, safe bool) {
	if accepted != safe {
		h.tb.Fatalf("safe_release: recover %s was accepted: %t, want %t, from %s", name, accepted, safe, describe(w))
	}
}

func (h host) runs(w world, tag protocol.Tag) bool {
	known, holds := h.knows(tag), w.truth.holds
	return known.migrations == holds.migrations && known.documents >= holds.documents
}

func (h host) accepts(w world, tag protocol.Tag, migrates bool) bool {
	known, holds := h.knows(tag), w.truth.holds
	return h.runs(w, tag) || migrates && known.migrations >= holds.migrations && known.documents >= holds.documents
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
		h.claimEdges(w, add)
		h.operatorEdges(w, journalled)
		h.executorEdges(w, add)
	}
	h.cleanupEdges(w, completed, add)
	h.writeEdge(w, add)
	return out
}

func (h host) unwritten(t truth) int {
	if t.writer == "" {
		return 0
	}
	if newest := h.knows(t.writer).documents; newest > t.holds.documents {
		return newest
	}
	return 0
}

func (h host) writeEdge(w world, add func(string, world)) {
	if newest := h.unwritten(w.truth); newest > 0 {
		w.truth.holds.documents = newest
		add("write new documents", w)
	}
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
				after.truth = stopped(after.truth)
			}
			add(fmt.Sprintf("cleanup %s %t", next, broken), after)
		}
	}
}

func stopped(t truth) truth {
	t.serving, t.writer, t.edge = "", "", false
	return t
}

func (h host) claimEdges(w world, add func(string, world)) {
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
		after := w
		after.j, after.truth.renewed = &claimed, renewal{}
		add("claim", after)
	}
}

func attemptOf(j journal) uint64 {
	if j.Executor == nil {
		return 0
	}
	return j.Executor.RecoveryAttempt
}

type repair struct {
	name   string
	record protocol.Recovery
}

func (h host) repairs(w world) []repair {
	j := *w.j
	target, previous := withoutDenied(h.f.target(j.Request), w.denied), withoutDenied(j.Previous, w.denied)
	at := func(tag protocol.Tag) protocol.Installed {
		i := target
		i.Release.Tag, i.Release.SourceCommit, i.Observer = tag, source(tag), observerOf(tag)
		i.Maintenance = protocol.ObserverState{Tag: tag, SourceCommit: source(tag), Digest: i.Caddy}
		if tag.Compare(previous.Release.Tag) < 0 {
			i.Maintenance = j.Previous.Maintenance
		}
		return withoutDenied(i, w.denied)
	}
	newer := at(newest(h.tb, w))
	planned := h.proposal(w, newer, true)
	planned.ProposedInstalled = ptr(with(*planned.ProposedInstalled, func(i *protocol.Installed) {
		i.ConfigRevision = w.s.Expectation.Installed.ConfigRevision + 1
		i.AppliedConfigRevision = i.ConfigRevision
	}))
	out := []repair{
		{"newer", h.proposal(w, newer, false)},
		{"newer with a migration", h.proposal(w, newer, true)},
		{"newer with a new configuration", planned},
		{"previous", h.proposal(w, previous, false)},
		{"older", h.proposal(w, at(j.Previous.MinimumTag), false)},
	}
	if h.knows(previous.Release.Tag).migrations > w.truth.holds.migrations {
		out = append(out,
			repair{"previous with a migration", h.proposal(w, previous, true)},
			repair{"older with a migration", h.proposal(w, at(j.Previous.MinimumTag), true)},
		)
	}
	if j.Request.Mode == protocol.ModeDeploy {
		out = append(out, repair{"target", h.proposal(w, target, true)})
		if between := nextTag(h.tb, previous.Release.Tag); between.Compare(target.Release.Tag) < 0 {
			out = append(out, repair{"between", h.proposal(w, at(between), false)})
		}
	}
	return out
}

func newest(tb testing.TB, w world) protocol.Tag {
	next := nextTag(tb, highest(w.j.Request.Release.Tag, w.j.Previous.Release.Tag))
	return highest(next, w.s.Expectation.Installed.MinimumTag)
}

func (h host) operatorEdges(w world, journalled func(string, journal, error)) {
	for _, action := range delivery.AllowedActions(w.s, *w.j) {
		if action != protocol.ActionSettleRepaired {
			next, err := h.recover(w, plain(action))
			safe := action == protocol.ActionAbortUnchanged ||
				h.runs(w, w.j.Previous.Release.Tag) && !runsDenied(w.j.Previous, w.denied)
			h.requireRule(w, string(action), err == nil, safe)
			journalled("recover "+string(action), next, err)
			continue
		}
		for _, r := range h.repairs(w) {
			next, err := h.recover(w, r.record)
			tag := r.record.ProposedInstalled.Release.Tag
			safe := tag.Compare(w.s.Expectation.Installed.MinimumTag) >= 0 && h.accepts(w, tag, r.record.Migrate) && h.permits(tag) &&
				!slices.Contains(w.denied, r.record.ProposedInstalled.Release.SourceCommit)
			h.requireRule(w, r.name, err == nil, safe)
			journalled("recover "+r.name, next, err)
		}
	}
}

func (h host) proposal(w world, i protocol.Installed, migrate bool) protocol.Recovery {
	installed := w.s.Expectation.Installed
	i.MinimumTag = installed.MinimumTag
	i.BundleCommit, i.BundleHash = installed.BundleCommit, installed.BundleHash
	i.ConfigRevision = installed.ConfigRevision
	if w.s.ConfigChange != nil {
		i.ConfigRevision++
	}
	i.AppliedConfigRevision = i.ConfigRevision
	return protocol.Recovery{Action: protocol.ActionSettleRepaired, EvidenceHash: proofHash(90), ProposedInstalled: &i, Migrate: migrate}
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
	for _, step := range protocol.Steps() {
		h.beginEdges(w, step, add)
	}
	h.finishEdges(w, add)
	for _, outcome := range protocol.Outcomes() {
		next, err := delivery.Settle(j, outcome)
		if err == nil && next.Phase != protocol.PhaseCommitted {
			after := w
			after.j = &next
			add("record "+string(outcome), after)
		}
	}
	if next, err := delivery.StoppedWithoutMaintenance(j); err == nil {
		after := w
		after.j, after.truth = &next, h.finishEffect(w, *j.PendingStep)
		add("maintenance failed", after)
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
		t = stopped(t)
		t.renewed.stopped = true
	case protocol.StepRender:
		t.units, t.renewed.rendered = target, true
		t.config = w.s.Expectation.Installed.ConfigRevision
	case protocol.StepMigrate:
		t.holds.migrations = max(t.holds.migrations, h.knows(target).migrations)
	case protocol.StepStart:
		if t.units != target {
			h.tb.Fatalf("installed: started %s while the units name %q, from %s", target, t.units, describe(w))
		}
		t.serving, t.renewed.started = target, true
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
	}
	begun, err := h.begin(w, step, run)
	if err != nil {
		return
	}
	if w.s.ConfigChange != nil && step != protocol.StepQuiesce {
		h.tb.Fatalf("barrier: %s began beside an open change, from %s", step, describe(w))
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
		moved := max(w.truth.holds.migrations, h.knows(target).migrations)
		next.truth.holds.migrations, raised.truth.holds.migrations = moved, moved
		add(name+" with its effect", next)
		add(name+" after the floor with its effect", raised)
	case protocol.StepActivate:
		add(name+" before its effect", next)
		next.s = h.raise(next.s, target)
		add(name+" with its effect", next)
	case protocol.StepStart:
		h.checkRun(w, target, "start")
		if target != j.Previous.Release.Tag && !begun.StartupIntent {
			h.tb.Fatal("intent_before_effect: another release starts without its intent")
		}
		next.truth.writer = target
		add(name, next)
	default:
		add(name, next)
	}
}

func (h host) checkDispatch(w world, begun journal) {
	switch {
	case w.truth.dispatched[begun.Executor.RecoveryAttempt]:
		h.tb.Fatal("one_dispatch: an attempt dispatched its migration twice")
	case !begun.MigrationIntent || begun.Migration == nil:
		h.tb.Fatal("intent_before_effect: a migration was dispatched without its record")
	case !h.permits(h.wantedTag(begun)):
		h.tb.Fatalf("safe_release: %s migrates against a denial or its schema floor, from %s", h.wantedTag(begun), describe(w))
	case w.truth.units != h.wantedTag(begun):
		h.tb.Fatal("installed: a migration ran before its release was rendered")
	case begun.Recovery != nil && !begun.Recovery.Migrate:
		h.tb.Fatal("one_dispatch: a recovery migrated without the operator's choice")
	}
}

func (h host) checkRun(w world, tag protocol.Tag, during string) {
	if slices.Contains(h.denied, tag) {
		h.tb.Fatalf("safe_release: %s of the denied %s, from %s", during, tag, describe(w))
	}
	if !h.runs(w, tag) {
		h.tb.Fatalf("safe_release: %s of %s, which knows %+v, while the database holds %+v, from %s",
			during, tag, h.knows(tag), w.truth.holds, describe(w))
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
		if begun, err := h.beginConfig(w, revision, *config); err == nil {
			next.s = begun
			add("begin config", next)
		}
	}
	if w.s.ConfigChange != nil {
		finished, err := h.finishConfig(w, revision, delivery.FinishedConfig{
			ChangeID: w.s.ConfigChange.ChangeID, Recovery: &j.Binding, BundleHash: w.s.Expectation.Installed.BundleHash,
		})
		proved := repairable(j) && w.truth.renewed.stopped
		if (err == nil) != proved {
			h.tb.Fatalf("barrier: a repair change finished: %t, want %t, from %s", err == nil, proved, describe(w))
		}
		if err == nil {
			next.s = finished
			add("finish config", next)
		}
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
		aborted := j.Recovery != nil && j.Recovery.Action == protocol.ActionAbortUnchanged
		if !aborted && runsDenied(committed.Expectation.Installed, w.denied) {
			h.tb.Fatalf("safe_release: a commit keeps a denied image, from %s", describe(w))
		}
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
		switch w.j.Request.Mode {
		case protocol.ModeRollback:
			c.Installed.Maintenance = installed.Maintenance
		case protocol.ModeActivate:
			c.Installed = installed
		}
		if w.j.Request.Mode != protocol.ModeActivate {
			c.Installed = withoutDenied(c.Installed, w.denied)
		}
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
	c.Installed.ConfigRevision, c.Installed.AppliedConfigRevision = installed.ConfigRevision, w.truth.config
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
	repaired := j.Recovery != nil && j.Recovery.Action == protocol.ActionSettleRepaired
	unchanged := w.truth.units == w.first.units && w.truth.serving == w.first.serving && w.truth.edge == w.first.edge
	switch {
	case !aborted && len(j.Proofs) != want:
		h.tb.Fatalf("proved_commit: %d proofs before the commit, want %d", len(j.Proofs), want)
	case repaired && w.truth.renewed != (renewal{true, true, true}):
		h.tb.Fatalf("stopped_first: a repair committed after only %+v, from %s", w.truth.renewed, describe(w))
	case aborted && !unchanged:
		h.tb.Fatalf("installed: an abort of a changed host, from %s", describe(w))
	case !aborted && w.truth.units != target || !aborted && w.truth.serving != target || !aborted && !w.truth.edge:
		h.tb.Fatalf("installed: a commit of %s while %+v, from %s", target, w.truth, describe(w))
	case j.Recovery != nil && j.Recovery.Migrate && !w.truth.dispatched[attemptOf(j)]:
		h.tb.Fatal("installed: a repair committed without the migration that was asked for")
	}
	if !aborted {
		h.checkRun(w, target, "commit")
	}
}
