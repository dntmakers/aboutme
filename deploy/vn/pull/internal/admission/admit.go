package admission

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"

	"danny.vn/aboutme/deploy/vn/pull/control"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

const previousRelease = "previous-release.json"

func Admit(ctx context.Context, d Deps, r protocol.Request) (protocol.Binding, error) {
	hash, err := protocol.HashOf(r)
	if err != nil {
		return protocol.Binding{}, refuse(protocol.CodeInvalidRequest)
	}
	if preErr := cmp.Or(refuseUnless(r.RepositoryID == d.Policy.RepositoryID, protocol.CodeInvalidRequest), d.needHost()); preErr != nil {
		return protocol.Binding{}, preErr
	}
	id, err := d.newUUID()
	if err != nil {
		return protocol.Binding{}, err
	}
	b := protocol.Binding{DeploymentID: id, RequestHash: hash, Generation: r.Generation}
	f, err := d.Store.Fence(ctx)
	if err != nil {
		return protocol.Binding{}, fmt.Errorf("admission: read fence: %w", err)
	}
	if owner := alreadyAdmitted(f, b); owner != nil {
		return *owner, d.confirmOwner(ctx, *owner)
	}
	if _, nextErr := d.next(f, r, b, d.Now()); nextErr != nil {
		return protocol.Binding{}, nextErr
	}
	e, err := d.Evidence.ForRequest(ctx, r)
	if err != nil {
		return protocol.Binding{}, fmt.Errorf("admission: evidence: %w", err)
	}
	if provedErr := proved(r, e); provedErr != nil {
		return protocol.Binding{}, provedErr
	}
	err = d.underLocks(ctx, func(ctx context.Context) error {
		owner, admitErr := d.admit(ctx, r, b, e)
		b = owner
		return admitErr
	})
	if err != nil {
		return protocol.Binding{}, err
	}
	return b, nil
}

func alreadyAdmitted(f state.Fence, b protocol.Binding) *protocol.Binding {
	if f.DeliveryErr != nil || f.Delivery == nil || f.Delivery.Owner == nil {
		return nil
	}
	owner := *f.Delivery.Owner
	if owner.RequestHash != b.RequestHash || owner.Generation != b.Generation {
		return nil
	}
	return &owner
}

func (d Deps) admit(ctx context.Context, r protocol.Request, b protocol.Binding, e Evidence) (protocol.Binding, error) {
	f, err := d.Store.Fence(ctx)
	if err != nil {
		return b, fmt.Errorf("admission: read fence: %w", err)
	}
	if owner := alreadyAdmitted(f, b); owner != nil {
		return *owner, d.confirmOwner(ctx, *owner)
	}
	if _, err = d.next(f, r, b, d.Now()); err != nil {
		return b, err
	}
	if err = fresh(e, d.Now()); err != nil {
		return b, err
	}
	session, err := d.Sessions.ForRequest(ctx, b.RequestHash)
	if err != nil {
		return b, fmt.Errorf("admission: session: %w", err)
	}
	if err = armed(session, r, b, d.Now()); err != nil {
		return b, err
	}
	if err = d.idle(ctx, f); err != nil {
		return b, err
	}
	m, err := d.measure(ctx)
	if err != nil {
		return b, err
	}
	expected := f.Delivery.Expectation
	if err := cmp.Or(
		hostMatches(r, expected.Installed, m, f.MinimumTag),
		floors(r.Mode, r.Release.Tag, e, m.TrackedFloor),
	); err != nil {
		return b, err
	}
	if err := d.inputsUnchanged(ctx, expected); err != nil {
		return b, err
	}
	if err := d.runnable(ctx, r, e.Known); err != nil {
		return b, err
	}
	if err := d.stage(ctx, r, b, expected.Installed, m.ReleaseJSON); err != nil {
		return b, err
	}
	return b, d.consume(ctx, r, b, e, session)
}

func hostMatches(r protocol.Request, i protocol.Installed, m Measured, minimum protocol.Tag) error {
	version, err := control.Version()
	if err != nil {
		return fmt.Errorf("admission: control version: %w", err)
	}
	c := r.Coordinator
	coordinated := c.BundleHash == m.Candidate.BundleHash && c.PolicyHash == m.Candidate.PolicyHash &&
		c.ToolchainHash == m.Candidate.ToolchainHash && c.ControlVersion == version
	return cmp.Or(
		refuseUnless(m.ClockSynced, protocol.CodePrecondition),
		m.settled(),
		refuseUnless(coordinated, protocol.CodeDrift),
		unchanged(i, m, minimum),
		recordAgrees(m.ReleaseJSON, i),
		refuseUnless(r.Mode != protocol.ModeActivate || m.Applied, protocol.CodePrecondition),
	)
}

func (d Deps) stage(ctx context.Context, r protocol.Request, b protocol.Binding, previous protocol.Installed, record []byte) error {
	if err := d.discardStaged(ctx); err != nil {
		return err
	}
	if err := d.Store.PutPrivate(ctx, b.DeploymentID, previousRelease, record); err != nil {
		return fmt.Errorf("admission: write previous release: %w", err)
	}
	err := d.Store.PutJournal(ctx, delivery.NewJournal(r, b, previous, d.today()))
	if err != nil && !errors.Is(err, state.ErrStatus) {
		return fmt.Errorf("admission: write journal: %w", err)
	}
	return nil
}

func (d Deps) consume(ctx context.Context, r protocol.Request, b protocol.Binding, e Evidence, session protocol.Attendance) error {
	token, err := protocol.Token(b)
	if err != nil {
		return fmt.Errorf("admission: token: %w", err)
	}
	err = d.Store.UpdateFence(ctx, func(f *state.Fence) error {
		now := d.Now()
		s, nextErr := d.next(*f, r, b, now)
		if nextErr != nil {
			return nextErr
		}
		if nowErr := cmp.Or(fresh(e, now), armed(session, r, b, now)); nowErr != nil {
			return nowErr
		}
		at := string(protocol.NewTime(now))
		f.Delivery = &s
		f.Operation = &state.Operation{
			ID: token, Kind: string(r.Mode), Tag: string(r.Release.Tag), StartedAt: at, CheckedAt: at,
		}
		return nil
	})
	return durable(err)
}

func durable(err error) error {
	if errors.Is(err, state.ErrStatus) {
		return nil
	}
	return err
}

func (d Deps) confirm(ctx context.Context, still func(state.Fence) bool) error {
	return durable(d.Store.UpdateFence(ctx, func(f *state.Fence) error {
		return refuseUnless(still(*f), protocol.CodeStale)
	}))
}

func (d Deps) confirmOwner(ctx context.Context, owner protocol.Binding) error {
	return d.confirm(ctx, func(f state.Fence) bool {
		return f.Delivery != nil && samePointee(f.Delivery.Owner, &owner)
	})
}

func (d Deps) discardStaged(ctx context.Context) error {
	ids, err := d.Store.Journals(ctx)
	if err != nil {
		return fmt.Errorf("admission: list journals: %w", err)
	}
	for _, id := range ids {
		staged, err := d.staged(ctx, id)
		if err != nil {
			return err
		}
		if !staged {
			continue
		}
		if err := d.Store.RemoveJournal(ctx, id); err != nil {
			return fmt.Errorf("admission: remove staged journal: %w", err)
		}
	}
	return nil
}

func (d Deps) staged(ctx context.Context, id protocol.UUID) (bool, error) {
	j, err := d.Store.Journal(ctx, id)
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	unclaimed := err == nil && j.Phase == protocol.PhaseAdmitted && j.Executor == nil
	return unclaimed || errors.Is(err, fs.ErrNotExist), nil
}
