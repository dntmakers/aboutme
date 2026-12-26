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

const Unreadable = "unreadable"

func Enroll(ctx context.Context, d Deps, c protocol.Candidate, confirm protocol.Hash, replace string) (protocol.Expectation, error) {
	hash, err := protocol.HashOf(c)
	if err != nil || hash != confirm {
		return protocol.Expectation{}, refuse(protocol.CodeInvalidRequest)
	}
	if replace != "" && replace != Unreadable && protocol.UUID(replace).Validate() != nil {
		return protocol.Expectation{}, refuse(protocol.CodeInvalidRequest)
	}
	if hostErr := d.needHost(); hostErr != nil {
		return protocol.Expectation{}, hostErr
	}
	var out protocol.Expectation
	err = d.underLocks(ctx, func(ctx context.Context) error {
		s, enrollErr := d.enroll(ctx, c, replace)
		out = s.Expectation
		return enrollErr
	})
	if err != nil {
		return protocol.Expectation{}, err
	}
	return out, nil
}

func (d Deps) enroll(ctx context.Context, c protocol.Candidate, replace string) (protocol.DeliveryState, error) {
	f, err := d.Store.Fence(ctx)
	if err != nil {
		return protocol.DeliveryState{}, fmt.Errorf("admission: read fence: %w", err)
	}
	if replaceErr := d.replaceable(ctx, f, replace); replaceErr != nil {
		return protocol.DeliveryState{}, replaceErr
	}
	m, err := d.measure(ctx)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	if agreeErr := cmp.Or(m.settled(), candidateAgrees(c, m, f.MinimumTag)); agreeErr != nil {
		return protocol.DeliveryState{}, agreeErr
	}
	inputs, err := d.inputs(ctx)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	epoch, err := d.newUUID()
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	s := delivery.Enroll(c, epoch, m.applied())
	if err := d.Store.PutBaseline(ctx, epoch, s.Expectation.Installed.ConfigRevision, inputs); err != nil {
		return protocol.DeliveryState{}, fmt.Errorf("admission: write baseline: %w", err)
	}
	if err := d.enable(ctx, reconcileUnit, true); err != nil {
		return protocol.DeliveryState{}, err
	}
	if replace != "" {
		if err := d.enable(ctx, pullTimer, false); err != nil {
			return protocol.DeliveryState{}, err
		}
	}
	return s, d.Store.UpdateFence(ctx, func(now *state.Fence) error {
		if err := sameClaim(f, *now); err != nil {
			return err
		}
		clears, err := clearsOperation(*now)
		if err != nil {
			return err
		}
		if clears {
			now.Operation = nil
		}
		now.Delivery, now.DeliveryErr = &s, nil
		return nil
	})
}

func (d Deps) replaceable(ctx context.Context, f state.Fence, replace string) error {
	if replace == Unreadable {
		if f.DeliveryErr == nil {
			return refuse(protocol.CodePrecondition)
		}
		return d.unitsStopped(ctx)
	}
	if f.DeliveryErr != nil {
		return refuse(protocol.CodeUnsafeState)
	}
	if replace == "" {
		if f.Delivery != nil {
			return refuse(protocol.CodePrecondition)
		}
		return d.idle(ctx, f)
	}
	if f.Delivery == nil {
		return refuse(protocol.CodeNotEnrolled)
	}
	if f.Delivery.Expectation.Epoch != protocol.UUID(replace) {
		return refuse(protocol.CodeStale)
	}
	j, err := d.ownedJournal(ctx, *f.Delivery)
	if err != nil {
		return err
	}
	if delivery.Coherent(*f.Delivery, j) {
		return d.idle(ctx, f)
	}
	return d.unitsStopped(ctx)
}

func (d Deps) ownedJournal(ctx context.Context, s protocol.DeliveryState) (*protocol.Journal, error) {
	if s.Owner == nil {
		return nil, nil
	}
	j, err := d.Store.Journal(ctx, s.Owner.DeploymentID)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	switch {
	case err == nil && j.Binding == *s.Owner:
		return &j, nil
	case err == nil || state.Damaged(err):
		return nil, nil
	default:
		return nil, fmt.Errorf("admission: read journal: %w", err)
	}
}

func candidateAgrees(c protocol.Candidate, m Measured, minimum protocol.Tag) error {
	same := candidateFacts(c) == candidateFacts(m.Candidate) &&
		c.PolicyHash == m.Candidate.PolicyHash && c.ToolchainHash == m.Candidate.ToolchainHash &&
		c.MinimumTag == m.Candidate.MinimumTag && c.MinimumTag == minimum
	return refuseUnless(same, protocol.CodeDrift)
}

func sameClaim(seen, now state.Fence) error {
	if (seen.DeliveryErr == nil) != (now.DeliveryErr == nil) || (seen.Delivery == nil) != (now.Delivery == nil) ||
		(seen.Operation == nil) != (now.Operation == nil) || seen.MinimumTag != now.MinimumTag {
		return refuse(protocol.CodeStale)
	}
	if seen.Operation != nil && seen.Operation.ID != now.Operation.ID {
		return refuse(protocol.CodeStale)
	}
	if seen.Delivery == nil {
		return nil
	}
	before, after := seen.Delivery, now.Delivery
	same := before.Expectation.Epoch == after.Expectation.Epoch && samePointee(before.Owner, after.Owner) &&
		(before.ConfigChange == nil) == (after.ConfigChange == nil)
	return refuseUnless(same, protocol.CodeStale)
}

func clearsOperation(f state.Fence) (bool, error) {
	if f.Operation == nil {
		return false, nil
	}
	if f.DeliveryErr != nil {
		switch protocol.Mode(f.Operation.Kind) {
		case protocol.ModeDeploy, protocol.ModeRollback, protocol.ModeActivate:
			return true, nil
		default:
			return false, nil
		}
	}
	if f.Delivery == nil || f.Delivery.Owner == nil {
		return false, nil
	}
	token, err := protocol.Token(*f.Delivery.Owner)
	if err != nil {
		return false, fmt.Errorf("admission: token: %w", err)
	}
	return token == f.Operation.ID, nil
}

func Unenroll(ctx context.Context, d Deps, epoch protocol.UUID) error {
	if epoch.Validate() != nil {
		return refuse(protocol.CodeInvalidRequest)
	}
	if err := d.needHost(); err != nil {
		return err
	}
	return d.underLocks(ctx, func(ctx context.Context) error {
		err := d.unenroll(ctx, epoch)
		if err != nil && !errors.Is(err, state.ErrStatus) {
			return err
		}
		return errors.Join(err, d.enable(ctx, pullTimer, false), d.enable(ctx, reconcileUnit, false))
	})
}

func (d Deps) unenroll(ctx context.Context, epoch protocol.UUID) error {
	f, err := d.Store.Fence(ctx)
	if err != nil {
		return fmt.Errorf("admission: read fence: %w", err)
	}
	if f.Delivery == nil && f.DeliveryErr == nil {
		return nil
	}
	if err := removable(f, epoch); err != nil {
		return err
	}
	if err := d.idle(ctx, f); err != nil {
		return err
	}
	return d.Store.UpdateFence(ctx, func(now *state.Fence) error {
		if err := removable(*now, epoch); err != nil {
			return err
		}
		now.Delivery = nil
		return nil
	})
}

func removable(f state.Fence, epoch protocol.UUID) error {
	s, err := enrolled(f)
	if err != nil {
		return err
	}
	return cmp.Or(
		refuseUnless(s.Expectation.Epoch == epoch, protocol.CodeStale),
		refuseUnless(s.Expectation.Paused, protocol.CodeNotPaused),
		unowned(f),
	)
}
