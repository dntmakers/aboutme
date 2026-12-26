package delivery

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

const (
	operationReserve = 1 << 20
	changeReserve    = 3
)

type Refusal struct{ Code protocol.ErrorCode }

func (r Refusal) Error() string { return string(r.Code) }

type FinishedConfig struct {
	ChangeID     protocol.UUID
	Recovery     *protocol.Binding
	BundleCommit *protocol.SHA
	BundleHash   protocol.Hash
	Applied      bool
}

func Enroll(c protocol.Candidate, epoch protocol.UUID, applied bool) protocol.DeliveryState {
	installed := protocol.Installed{
		Release: c.Release, Server: c.Server, Web: c.Web, Caddy: c.Caddy,
		Observer: copied(c.Observer), Maintenance: c.Maintenance,
		BundleCommit: c.BundleCommit, BundleHash: c.BundleHash,
		PolicyHash: c.PolicyHash, ToolchainHash: c.ToolchainHash, MinimumTag: c.MinimumTag,
	}
	if !applied {
		installed.ConfigRevision = 1
	}
	return protocol.DeliveryState{
		Schema:      protocol.SchemaVersion,
		Expectation: protocol.Expectation{Epoch: epoch, Paused: true, Installed: installed},
	}
}

func Pause(s protocol.DeliveryState, epoch protocol.UUID, revision uint64) (protocol.DeliveryState, error) {
	if !current(s, epoch, revision) {
		return refuseState(protocol.CodeStale)
	}
	if !hasRoom(revision, 1) {
		return refuseState(protocol.CodePrecondition)
	}
	s.Expectation.Paused = true
	s.Expectation.Revision++
	return s, nil
}

func Hold(s protocol.DeliveryState) protocol.DeliveryState {
	s.Expectation.Paused = true
	return s
}

func Resume(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, policy protocol.Hash) (protocol.DeliveryState, error) {
	installed := &s.Expectation.Installed
	switch {
	case Contradictory(s):
		return refuseState(protocol.CodeUnsafeState)
	case !current(s, epoch, revision):
		return refuseState(protocol.CodeStale)
	case !s.Expectation.Paused:
		return refuseState(protocol.CodeNotPaused)
	case s.Owner != nil:
		return refuseState(protocol.CodeOwned)
	case s.ConfigChange != nil:
		return refuseState(protocol.CodeConfigOpen)
	case installed.ConfigRevision != installed.AppliedConfigRevision, !hasRoom(revision, 1):
		return refuseState(protocol.CodePrecondition)
	}
	installed.PolicyHash = policy
	s.Expectation.Paused = false
	s.Expectation.Revision++
	return s, nil
}

func BeginConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, c protocol.ConfigChange, j *protocol.Journal) (protocol.DeliveryState, error) {
	enrolled := s.Expectation.Installed.ConfigRevision
	switch {
	case Contradictory(s):
		return refuseState(protocol.CodeUnsafeState)
	case !current(s, epoch, revision):
		return refuseState(protocol.CodeStale)
	case !s.Expectation.Paused:
		return refuseState(protocol.CodeNotPaused)
	case s.ConfigChange != nil:
		return refuseState(protocol.CodeConfigOpen)
	case c.RecoveryBinding == nil && s.Owner != nil:
		return refuseState(protocol.CodeOwned)
	case c.RecoveryBinding != nil && !same(s.Owner, c.RecoveryBinding):
		return refuseState(protocol.CodeNotOwned)
	case c.RecoveryBinding != nil && completed(s, *c.RecoveryBinding):
		return refuseState(protocol.CodePrecondition)
	case !hasRoom(revision, changeReserve), !hasRoom(enrolled, 1):
		return refuseState(protocol.CodePrecondition)
	case c.PreviousRevision != enrolled, c.NextRevision != enrolled+1:
		return refuseState(protocol.CodeStale)
	}
	if c.RecoveryBinding != nil {
		if code := unready(s, j); code != "" {
			return refuseState(code)
		}
	}
	c.RecoveryBinding = copied(c.RecoveryBinding)
	s.ConfigChange = &c
	s.Expectation.Revision++
	return s, nil
}

func FinishConfig(s protocol.DeliveryState, epoch protocol.UUID, revision uint64, f FinishedConfig, j *protocol.Journal) (protocol.DeliveryState, error) {
	installed := &s.Expectation.Installed
	change := s.ConfigChange
	switch {
	case Contradictory(s):
		return refuseState(protocol.CodeUnsafeState)
	case !current(s, epoch, revision):
		return refuseState(protocol.CodeStale)
	case change == nil:
		return refuseState(protocol.CodePrecondition)
	case change.ChangeID != f.ChangeID, !same(change.RecoveryBinding, f.Recovery):
		return refuseState(protocol.CodeStale)
	case f.Applied && f.Recovery != nil, !hasRoom(revision, 1):
		return refuseState(protocol.CodePrecondition)
	case f.BundleCommit == nil && f.BundleHash != installed.BundleHash:
		return refuseState(protocol.CodeDrift)
	}
	if f.Recovery != nil {
		if code := unready(s, j); code != "" {
			return refuseState(code)
		}
	}
	if f.BundleCommit != nil {
		installed.BundleCommit, installed.BundleHash = *f.BundleCommit, f.BundleHash
	}
	installed.ConfigRevision = change.NextRevision
	if f.Applied {
		installed.AppliedConfigRevision = change.NextRevision
	}
	s.ConfigChange = nil
	s.Expectation.Revision++
	return s, nil
}

func unready(s protocol.DeliveryState, j *protocol.Journal) protocol.ErrorCode {
	if j == nil || !Coherent(s, j) {
		return protocol.CodeUnsafeState
	}
	repairs := j.Recovery != nil && j.Recovery.ProposedInstalled != nil
	if !live(*j) || j.Phase != protocol.PhaseRecovering || !repairs || j.PendingStep != nil ||
		!finished(*j, protocol.StepQuiesce) || finished(*j, protocol.StepRender) {
		return protocol.CodePrecondition
	}
	return ""
}

func Commit(s protocol.DeliveryState, j protocol.Journal, c protocol.Completion) (protocol.DeliveryState, error) {
	installed := s.Expectation.Installed
	switch {
	case Contradictory(s):
		return refuseState(protocol.CodeUnsafeState)
	case !same(s.Owner, &c.Binding):
		return refuseState(protocol.CodeNotOwned)
	case !Coherent(s, &j):
		return refuseState(protocol.CodeUnsafeState)
	case s.ConfigChange != nil:
		return refuseState(protocol.CodeConfigOpen)
	case completed(s, c.Binding), !live(j), j.Phase != protocol.PhaseReadyToCommit, j.PendingStep != nil,
		protocol.Outcome(c.Outcome) != terminal(j), !hasRoom(s.Expectation.Revision, 1):
		return refuseState(protocol.CodePrecondition)
	case c.Installed.MinimumTag != installed.MinimumTag, c.Installed.ConfigRevision != installed.ConfigRevision,
		!delivers(installed, j, c.Installed):
		return refuseState(protocol.CodeDrift)
	case c.Installed.Release.Tag.Compare(installed.MinimumTag) < 0:
		return refuseState(protocol.CodePrecondition)
	}
	c.Installed.Observer = copied(c.Installed.Observer)
	s.Completion = &c
	s.Expectation.Installed = c.Installed
	s.Expectation.Revision++
	return s, nil
}

func delivers(before protocol.Installed, j protocol.Journal, measured protocol.Installed) bool {
	latest := measured.AppliedConfigRevision == measured.ConfigRevision
	kept := measured.AppliedConfigRevision == before.AppliedConfigRevision
	if j.Recovery == nil {
		return latest && sameSnapshot(Claims(j.Request).Installs(j.Request.Mode, before), measured)
	}
	switch j.Recovery.Action {
	case protocol.ActionAbortUnchanged:
		return kept && sameSnapshot(before, measured)
	case protocol.ActionRestorePrevious:
		return (kept || latest) && sameSnapshot(before, measured)
	default:
		proposed := j.Recovery.ProposedInstalled
		return latest && proposed != nil && proposed.ConfigRevision == measured.ConfigRevision &&
			sameSnapshot(*proposed, measured)
	}
}

func Release(s protocol.DeliveryState, b protocol.Binding) (protocol.DeliveryState, error) {
	switch {
	case Contradictory(s):
		return refuseState(protocol.CodeUnsafeState)
	case !same(s.Owner, &b):
		return refuseState(protocol.CodeNotOwned)
	case s.ConfigChange != nil:
		return refuseState(protocol.CodeConfigOpen)
	case !completed(s, b):
		return refuseState(protocol.CodePrecondition)
	}
	s.Owner = nil
	return s, nil
}

func refuseState(code protocol.ErrorCode) (protocol.DeliveryState, error) {
	return protocol.DeliveryState{}, Refusal{Code: code}
}

func current(s protocol.DeliveryState, epoch protocol.UUID, revision uint64) bool {
	return s.Expectation.Epoch == epoch && s.Expectation.Revision == revision
}

func completed(s protocol.DeliveryState, b protocol.Binding) bool {
	return s.Completion != nil && s.Completion.Binding == b
}

func hasRoom(value, increments uint64) bool { return value <= protocol.MaxInteger-increments }

func same[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func copied[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func sameSnapshot(a, b protocol.Installed) bool {
	if !same(a.Observer, b.Observer) {
		return false
	}
	a.Observer, b.Observer = nil, nil
	a.MinimumTag = b.MinimumTag
	a.ConfigRevision, a.AppliedConfigRevision = b.ConfigRevision, b.AppliedConfigRevision
	a.PolicyHash, a.ToolchainHash = b.PolicyHash, b.ToolchainHash
	return a == b
}
