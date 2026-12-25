package delivery_test

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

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
	for _, tag := range []protocol.Tag{after.truth.moved, after.truth.ran} {
		if tag != "" && (after.j.HighWater == nil || after.j.HighWater.Tag.Compare(tag) < 0) {
			return "high_water: " + string(tag) + " changed the database without its record"
		}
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
	case was.HighWater != nil && (is.HighWater == nil || is.HighWater.Tag.Compare(was.HighWater.Tag) < 0):
		return "high_water: the newest release that ran was forgotten"
	case is.PendingStep != nil && len(is.Proofs) > 6:
		return "proved_commit: too many proofs"
	}
	return ""
}
