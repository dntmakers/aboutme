package admission

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

var errNotEnrolled = errors.New("admission: nothing to hold")

func Hold(ctx context.Context, d Deps) (bool, error) {
	err := d.Store.UpdateFence(ctx, func(f *state.Fence) error {
		if f.DeliveryErr == nil && f.Delivery == nil {
			return errNotEnrolled
		}
		s, err := enrolled(*f)
		if err != nil {
			return err
		}
		held := delivery.Hold(s)
		f.Delivery = &held
		return nil
	})
	if errors.Is(err, errNotEnrolled) {
		return false, nil
	}
	return err == nil, err
}

func RefreshStatus(ctx context.Context, d Deps) (bool, error) {
	if err := d.Store.WriteStatus(ctx); err != nil {
		return false, err
	}
	f, err := d.Store.Fence(ctx)
	if err != nil {
		return false, fmt.Errorf("admission: read fence: %w", err)
	}
	if f.DeliveryErr == nil && f.Delivery == nil {
		return false, nil
	}
	_, err = enrolled(f)
	return err == nil, err
}

func (d Deps) change(ctx context.Context, apply func(state.Fence) (protocol.DeliveryState, error)) (protocol.DeliveryState, error) {
	var out protocol.DeliveryState
	err := d.Store.UpdateFence(ctx, func(f *state.Fence) error {
		s, err := apply(*f)
		if err != nil {
			return err
		}
		f.Delivery, out = &s, s
		return nil
	})
	return out, err
}

func (d Deps) pause(ctx context.Context, epoch protocol.UUID, revision uint64) (protocol.DeliveryState, error) {
	if err := d.needHost(); err != nil {
		return protocol.DeliveryState{}, err
	}
	s, err := d.change(ctx, func(f state.Fence) (protocol.DeliveryState, error) {
		current, err := enrolled(f)
		if err != nil {
			return protocol.DeliveryState{}, err
		}
		return delivery.Pause(current, epoch, revision)
	})
	if err != nil && !errors.Is(err, state.ErrStatus) {
		return protocol.DeliveryState{}, err
	}
	return s, errors.Join(err, d.enable(ctx, pullTimer, false))
}

func (d Deps) resume(ctx context.Context, epoch protocol.UUID, revision uint64) (protocol.DeliveryState, error) {
	var out protocol.DeliveryState
	if err := d.needHost(); err != nil {
		return out, err
	}
	err := d.underLocks(ctx, func(ctx context.Context) error {
		f, err := d.Store.Fence(ctx)
		if err != nil {
			return fmt.Errorf("admission: read fence: %w", err)
		}
		m, err := d.measure(ctx)
		if err != nil {
			return err
		}
		resumed := func(f state.Fence) (protocol.DeliveryState, error) {
			return d.resumed(f, epoch, revision, m)
		}
		if _, err = resumed(f); err != nil {
			return err
		}
		if err = d.idle(ctx, f); err != nil {
			return err
		}
		if err = healthy(m); err != nil {
			return err
		}
		if err = d.inputsUnchanged(ctx, f.Delivery.Expectation); err != nil {
			return err
		}
		if err = d.enable(ctx, pullTimer, true); err != nil {
			return err
		}
		out, err = d.change(ctx, resumed)
		return err
	})
	return out, err
}

func (d Deps) resumed(f state.Fence, epoch protocol.UUID, revision uint64, m Measured) (protocol.DeliveryState, error) {
	s, err := enrolled(f)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	next, err := delivery.Resume(s, epoch, revision, m.Candidate.PolicyHash)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	i := s.Expectation.Installed
	return next, cmp.Or(
		unowned(f),
		refuseUnless(switchable(d.Policy) && delivery.Modern(d.Policy, i.Release.Tag), protocol.CodePrecondition),
		unchanged(i, m, f.MinimumTag),
	)
}

func healthy(m Measured) error {
	return cmp.Or(m.settled(), refuseUnless(m.applied(), protocol.CodePrecondition))
}

func switchable(p protocol.Policy) bool {
	return p.Floor != nil && p.CIWorkflowID != nil && p.ReleaseWorkflowID != nil &&
		p.ApprovalWorkflowID != nil && p.EnvironmentID != nil && len(p.MaintainerIDs) > 0
}
