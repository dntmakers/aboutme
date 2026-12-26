package admission

import (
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
	return refuseUnless(bound && delivery.Coherent(s, &j), protocol.CodeUnsafeState)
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
