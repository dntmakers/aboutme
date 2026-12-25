package admission

import (
	"context"
	"fmt"
	"slices"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func (d Deps) beginConfig(ctx context.Context, c protocol.AdminCommand) (protocol.DeliveryState, error) {
	var out protocol.DeliveryState
	if err := d.needHost(); err != nil {
		return out, err
	}
	err := d.underLocks(ctx, func(ctx context.Context) error {
		id, err := d.newUUID()
		if err != nil {
			return err
		}
		f, err := d.Store.Fence(ctx)
		if err != nil {
			return fmt.Errorf("admission: read fence: %w", err)
		}
		begun := func(f state.Fence) (protocol.DeliveryState, error) { return d.begun(f, id, c) }
		if _, err = begun(f); err != nil {
			return err
		}
		if c.RecoveryBinding == nil {
			err = d.idle(ctx, f)
		} else {
			err = d.repairing(ctx, *f.Delivery)
		}
		if err != nil {
			return err
		}
		out, err = d.change(ctx, begun)
		return err
	})
	return out, err
}

func (d Deps) begun(f state.Fence, id protocol.UUID, c protocol.AdminCommand) (protocol.DeliveryState, error) {
	s, err := enrolled(f)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	revision := s.Expectation.Installed.ConfigRevision
	begun, err := delivery.BeginConfig(s, c.Epoch, c.Revision, protocol.ConfigChange{
		ChangeID: id, PreviousRevision: revision, NextRevision: revision + 1,
		StartedAt: d.today(), RecoveryBinding: c.RecoveryBinding,
	})
	if err != nil || c.RecoveryBinding != nil {
		return begun, err
	}
	return begun, unowned(f)
}

func (d Deps) repairing(ctx context.Context, s protocol.DeliveryState) error {
	j, err := d.ownedJournal(ctx, s)
	if err != nil {
		return err
	}
	if j == nil || !delivery.Coherent(s, j) {
		return refuse(protocol.CodeUnsafeState)
	}
	claimed := j.Phase == protocol.PhaseRecovering && j.Executor != nil && j.Cleanup == protocol.CleanupPending
	repairs := j.Recovery != nil && j.Recovery.Action == protocol.ActionSettleRepaired
	stopped := slices.Contains(j.FinishedSteps, protocol.StepQuiesce) && j.PendingStep == nil &&
		!slices.Contains(j.FinishedSteps, protocol.StepRender) && !slices.Contains(j.FinishedSteps, protocol.StepStart)
	if !claimed || !repairs || !stopped {
		return refuse(protocol.CodePrecondition)
	}
	unit, err := d.unit(ctx, deployUnit)
	if err != nil {
		return err
	}
	return refuseUnless(unit.ActiveState == "active", protocol.CodePrecondition)
}

func (d Deps) finishConfig(ctx context.Context, c protocol.AdminCommand) (protocol.DeliveryState, error) {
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
		finished := func(f state.Fence) (protocol.DeliveryState, error) { return finished(f, c, m) }
		if _, err = finished(f); err != nil {
			return err
		}
		inputs, err := d.inputs(ctx)
		if err != nil {
			return err
		}
		if err = d.Store.PutBaseline(ctx, c.Epoch, f.Delivery.ConfigChange.NextRevision, inputs); err != nil {
			return fmt.Errorf("admission: write baseline: %w", err)
		}
		out, err = d.change(ctx, finished)
		return err
	})
	return out, err
}

func finished(f state.Fence, c protocol.AdminCommand, m Measured) (protocol.DeliveryState, error) {
	s, err := enrolled(f)
	if err != nil {
		return protocol.DeliveryState{}, err
	}
	return delivery.FinishConfig(s, c.Epoch, c.Revision, delivery.FinishedConfig{
		ChangeID: c.ChangeID, Recovery: c.RecoveryBinding, BundleCommit: c.BundleCommit,
		BundleHash: m.Candidate.BundleHash, Applied: c.RecoveryBinding == nil && m.applied(),
	})
}
