package delivery

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

func Admit(s protocol.DeliveryState, r protocol.Request, b protocol.Binding) (protocol.DeliveryState, error) {
	expected, err := protocol.HashOf(s.Expectation)
	if err != nil {
		return refuseState(protocol.CodeUnsafeState)
	}
	hash, err := protocol.HashOf(r)
	if err != nil {
		return refuseState(protocol.CodeInvalidRequest)
	}
	ssh := r.Authorization.Kind == protocol.AuthorizationSSH
	switch {
	case b.RequestHash != hash, b.Generation != r.Generation:
		return refuseState(protocol.CodeInternal)
	case Contradictory(s):
		return refuseState(protocol.CodeUnsafeState)
	case s.Owner != nil:
		return refuseState(protocol.CodeOwned)
	case s.ConfigChange != nil:
		return refuseState(protocol.CodeConfigOpen)
	case !hasRoom(s.Expectation.Generation, 1), !hasRoom(s.Expectation.Revision, operationReserve):
		return refuseState(protocol.CodePrecondition)
	case r.Epoch != s.Expectation.Epoch, uint64(r.Generation) != s.Expectation.Generation+1, r.ExpectedState != expected:
		return refuseState(protocol.CodeStale)
	case ssh && !s.Expectation.Paused:
		return refuseState(protocol.CodeNotPaused)
	case !ssh && (s.Expectation.Paused || r.Mode != protocol.ModeDeploy), !eligible(s.Expectation.Installed, r):
		return refuseState(protocol.CodePrecondition)
	}
	s.Owner = &b
	s.Expectation.Generation = uint64(r.Generation)
	return s, nil
}

func eligible(installed protocol.Installed, r protocol.Request) bool {
	if r.Release.Tag.Compare(installed.MinimumTag) < 0 {
		return false
	}
	keeps := r.Observer.Action == protocol.ObserverKeep
	if keeps && !same(r.Observer.Image, installed.Observer) {
		return false
	}
	digests := r.Images.Server.AMD64Digest == installed.Server &&
		r.Images.Web.AMD64Digest == installed.Web && r.Images.Caddy.AMD64Digest == installed.Caddy
	order := r.Release.Tag.Compare(installed.Release.Tag)
	switch r.Mode {
	case protocol.ModeDeploy:
		return order > 0 || digests && sameSource(r.Release, installed.Release)
	case protocol.ModeRollback:
		return order < 0
	case protocol.ModeActivate:
		return keeps && digests && r.Release == installed.Release &&
			installed.ConfigRevision == installed.AppliedConfigRevision
	default:
		return false
	}
}

func sameSource(a, b protocol.Release) bool {
	return a.Tag == b.Tag && a.TagObject == b.TagObject && a.SourceCommit == b.SourceCommit
}
