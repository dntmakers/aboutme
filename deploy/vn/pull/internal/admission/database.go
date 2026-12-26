package admission

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func (d Deps) Recover(
	ctx context.Context, s protocol.DeliveryState, j protocol.Journal, revision uint64, r protocol.Recovery,
	tracked protocol.Tag, e *delivery.Evidence,
) (protocol.Journal, error) {
	o := delivery.Offer{Policy: d.Policy, Evidence: e, Tracked: tracked, Now: d.Now()}
	if r.Action != protocol.ActionAbortUnchanged {
		release := s.Expectation.Installed.Release
		if r.ProposedInstalled != nil {
			release = r.ProposedInstalled.Release
		}
		var err error
		if o.Database, err = d.database(ctx, release); err != nil {
			return protocol.Journal{}, err
		}
	}
	return delivery.Recover(s, j, revision, r, o)
}

func (d Deps) Begin(ctx context.Context, j protocol.Journal, step protocol.Step, run *protocol.MigrationRun) (protocol.Journal, error) {
	f, err := d.Store.Fence(ctx)
	if err != nil {
		return protocol.Journal{}, fmt.Errorf("admission: read fence: %w", err)
	}
	if err = CheckOwner(f, j); err != nil {
		return protocol.Journal{}, err
	}
	var db delivery.Database
	if delivery.NeedsDatabase(step) {
		if db, err = d.database(ctx, delivery.WantedRelease(j)); err != nil {
			return protocol.Journal{}, err
		}
	}
	return delivery.Begin(*f.Delivery, j, step, run, db)
}

func (d Deps) database(ctx context.Context, release protocol.Release) (delivery.Database, error) {
	known, err := d.Evidence.Known(ctx, release.SourceCommit)
	if err != nil {
		return delivery.Database{}, fmt.Errorf("admission: versions of %s: %w", release.Tag, err)
	}
	live, err := d.live(ctx)
	return delivery.Database{Release: release, Known: known, Live: live}, err
}

func (d Deps) live(ctx context.Context) (protocol.Versions, error) {
	if err := d.needHost(); err != nil {
		return protocol.Versions{}, err
	}
	live, err := d.Host.Versions(ctx)
	if err = cmp.Or(err, live.Validate()); err != nil {
		return protocol.Versions{}, fmt.Errorf("admission: read the database: %w", errors.Join(ErrUnavailable, err))
	}
	return live, nil
}

func (d Deps) accept(ctx context.Context, r protocol.Request, enrolled protocol.Installed, tracked protocol.Tag, e delivery.Evidence) error {
	o := delivery.Offer{Policy: d.Policy, Evidence: &e, Tracked: tracked, Now: d.Now()}
	if r.Mode != protocol.ModeActivate {
		live, err := d.live(ctx)
		if err != nil {
			return err
		}
		o.Database = delivery.Database{Release: r.Release, Known: e.Known, Live: live}
	}
	target := delivery.Claims(r).Installs(r.Mode, enrolled)
	return delivery.Accept(r.Mode, enrolled, target, r.Mode == protocol.ModeDeploy, o)
}
