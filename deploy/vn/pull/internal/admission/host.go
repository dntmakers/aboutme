package admission

import (
	"context"
	"fmt"
	"io"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

const (
	pullTimer     = "aboutme-pull.timer"
	deployUnit    = "aboutme-deploy.service"
	reconcileUnit = "aboutme-deploy-reconcile.service"
	convergeUnit  = "aboutme-converge.service"
)

func (d Deps) needHost() error { return refuseUnless(d.Host != nil, protocol.CodePrecondition) }

func (d Deps) underLocks(ctx context.Context, do func(context.Context) error) error {
	return d.Store.WithBundle(ctx, func(ctx context.Context) error {
		return d.Store.WithDelivery(ctx, do)
	})
}

func enrolled(f state.Fence) (protocol.DeliveryState, error) {
	switch {
	case f.DeliveryErr != nil:
		return protocol.DeliveryState{}, refuse(protocol.CodeUnsafeState)
	case f.Delivery == nil:
		return protocol.DeliveryState{}, refuse(protocol.CodeNotEnrolled)
	default:
		return *f.Delivery, nil
	}
}

func unowned(f state.Fence) error {
	if s := f.Delivery; s != nil {
		if delivery.Contradictory(*s) {
			return refuse(protocol.CodeUnsafeState)
		}
		if s.Owner != nil {
			return refuse(protocol.CodeOwned)
		}
		if s.ConfigChange != nil {
			return refuse(protocol.CodeConfigOpen)
		}
	}
	return refuseUnless(f.Operation == nil, protocol.CodeOwned)
}

func (d Deps) idle(ctx context.Context, f state.Fence) error {
	if err := unowned(f); err != nil {
		return err
	}
	marked, err := d.Host.Marker(ctx)
	if err != nil {
		return fmt.Errorf("admission: read markers: %w", err)
	}
	if marked {
		return refuse(protocol.CodePrecondition)
	}
	return d.unitsStopped(ctx)
}

func (d Deps) unitsStopped(ctx context.Context) error {
	for _, unit := range []string{deployUnit, convergeUnit, reconcileUnit} {
		active, err := d.active(ctx, unit)
		if err != nil {
			return err
		}
		if active {
			return refuse(protocol.CodeBusy)
		}
	}
	return nil
}

func (d Deps) active(ctx context.Context, unit string) (bool, error) {
	active, err := d.Host.Active(ctx, unit)
	if err != nil {
		return false, fmt.Errorf("admission: read %s: %w", unit, err)
	}
	return active, nil
}

func (d Deps) enable(ctx context.Context, unit string, enabled bool) error {
	if err := d.Host.SetEnabled(ctx, unit, enabled); err != nil {
		return fmt.Errorf("admission: enable %s: %w", unit, err)
	}
	return nil
}

func (d Deps) measure(ctx context.Context) (Measured, error) {
	m, err := d.Host.Measure(ctx)
	if err != nil {
		return Measured{}, fmt.Errorf("admission: measure host: %w", err)
	}
	return m, nil
}

func (m Measured) settled() error {
	if !m.Quiet {
		return refuse(protocol.CodeBusy)
	}
	return refuseUnless(m.Consistent, protocol.CodeDrift)
}

func (m Measured) applied() bool { return m.Applied && m.ClockSynced }

func (d Deps) inputs(ctx context.Context) (protocol.Baseline, error) {
	b, err := d.Host.Inputs(ctx)
	if err != nil {
		return protocol.Baseline{}, fmt.Errorf("admission: read inputs: %w", err)
	}
	return b, nil
}

func (d Deps) inputsUnchanged(ctx context.Context, e protocol.Expectation) error {
	enrolled, err := d.Store.Baseline(ctx, e.Epoch, e.Installed.ConfigRevision)
	if damaged(err) {
		return refuse(protocol.CodeUnsafeState)
	}
	if err != nil {
		return fmt.Errorf("admission: read baseline: %w", err)
	}
	current, err := d.inputs(ctx)
	if err != nil {
		return err
	}
	want, err := protocol.HashOf(enrolled)
	if err != nil {
		return fmt.Errorf("admission: enrolled baseline: %w", err)
	}
	got, err := protocol.HashOf(current)
	if err != nil {
		return fmt.Errorf("admission: current inputs: %w", err)
	}
	return refuseUnless(got == want, protocol.CodeDrift)
}

func (d Deps) today() protocol.Time { return protocol.NewTime(d.Now()) }

func (d Deps) newUUID() (protocol.UUID, error) {
	var b [16]byte
	if _, err := io.ReadFull(d.Random, b[:]); err != nil {
		return "", fmt.Errorf("admission: random: %w", err)
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return protocol.UUID(fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])), nil
}

func since(now time.Time, then time.Time, limit time.Duration) bool {
	age := now.Sub(then)
	return age >= 0 && age <= limit
}

func sameBinding(a, b *protocol.Binding) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
