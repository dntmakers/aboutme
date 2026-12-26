package admission

import (
	"cmp"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func CheckOwner(f state.Fence, j protocol.Journal) error {
	s, err := enrolled(f)
	if err != nil {
		return err
	}
	if !samePointee(s.Owner, &j.Binding) {
		return refuse(protocol.CodeNotOwned)
	}
	token, err := protocol.Token(j.Binding)
	if err != nil {
		return refuse(protocol.CodeUnsafeState)
	}
	o := f.Operation
	bound := o != nil && o.ID == token && o.Kind == string(j.Request.Mode) && o.Tag == string(delivery.WantedRelease(j).Tag)
	return cmp.Or(
		refuseUnless(bound && delivery.Coherent(s, &j), protocol.CodeUnsafeState),
		refuseUnless(s.ConfigChange == nil, protocol.CodeConfigOpen),
	)
}

func ReleaseOwner(f *state.Fence, j protocol.Journal) error {
	s, err := enrolled(*f)
	if err != nil {
		return err
	}
	released, err := delivery.Release(s, j.Binding)
	if err != nil {
		return err
	}
	if j.Phase != protocol.PhaseCommitted || j.Cleanup != protocol.CleanupDone {
		return refuse(protocol.CodePrecondition)
	}
	clears, err := clearsOperation(*f)
	if err != nil {
		return err
	}
	if clears {
		f.Operation = nil
	}
	f.Delivery = &released
	return nil
}

func (d Deps) CheckProposal(s protocol.DeliveryState, j protocol.Journal, r protocol.Recovery, tracked protocol.Tag, e *Evidence) error {
	if r.Action == protocol.ActionAbortUnchanged {
		return nil
	}
	i := j.Previous
	if r.Action == protocol.ActionSettleRepaired {
		if r.ProposedInstalled == nil {
			return refuse(protocol.CodeInvalidRequest)
		}
		i = *r.ProposedInstalled
	}
	if err := installedAllowed(d.Policy, i); err != nil {
		return err
	}
	if r.Action == protocol.ActionRestorePrevious || delivery.ReturnsToPrevious(s, j, i) {
		return nil
	}
	if e == nil {
		return refuse(protocol.CodeEvidenceRefused)
	}
	mode := delivery.EvidenceMode(j, i.Release)
	return cmp.Or(
		fresh(*e, d.Now()),
		proposalProved(i, s.Expectation.Installed, *e),
		publication(d.Policy, i.Release.Tag, e.Publication),
		refuseUnless((mode == protocol.ModeRollback) == (e.RollbackEvidence != nil), protocol.CodeEvidenceRefused),
		floors(mode, i.Release.Tag, *e, tracked),
	)
}

func installedAllowed(p protocol.Policy, i protocol.Installed) error {
	commits := []protocol.SHA{i.Release.SourceCommit, i.Maintenance.SourceCommit, i.BundleCommit}
	if i.Observer != nil {
		commits = append(commits, i.Observer.SourceCommit)
	}
	return allowed(p, commits, []protocol.Hash{i.Server, i.Web, i.Caddy, i.Maintenance.Digest, observerDigest(i.Observer)})
}

func proposalProved(i, enrolled protocol.Installed, e Evidence) error {
	observer := e.Observer.Image
	if e.Observer.Action == protocol.ObserverKeep {
		observer = enrolled.Observer
	}
	keepsBundle := i.BundleHash == enrolled.BundleHash && i.BundleCommit == enrolled.BundleCommit
	same := e.Release == i.Release && e.Images.Server.AMD64Digest == i.Server &&
		e.Images.Web.AMD64Digest == i.Web && e.Images.Caddy.AMD64Digest == i.Caddy &&
		samePointee(observer, i.Observer) && (keepsBundle || i.BundleHash == e.BundleHash)
	return refuseUnless(same, protocol.CodeEvidenceRefused)
}
