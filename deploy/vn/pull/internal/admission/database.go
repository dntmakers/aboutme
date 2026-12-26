package admission

import (
	"cmp"
	"context"
	"errors"
	"fmt"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func (d Deps) Recover(ctx context.Context, s protocol.DeliveryState, j protocol.Journal, revision uint64, r protocol.Recovery) (protocol.Journal, error) {
	if r.Action == protocol.ActionAbortUnchanged {
		return delivery.Recover(s, j, revision, r, delivery.Database{})
	}
	release := j.Previous.Release
	if r.ProposedInstalled != nil {
		release = r.ProposedInstalled.Release
	}
	db, err := d.database(ctx, release)
	if err != nil {
		return protocol.Journal{}, err
	}
	return delivery.Recover(s, j, revision, r, db)
}

func (d Deps) Begin(ctx context.Context, j protocol.Journal, step protocol.Step, run *protocol.MigrationRun) (protocol.Journal, error) {
	if !delivery.NeedsDatabase(step) {
		return delivery.Begin(j, step, run, delivery.Database{})
	}
	db, err := d.database(ctx, delivery.WantedRelease(j))
	if err != nil {
		return protocol.Journal{}, err
	}
	return delivery.Begin(j, step, run, db)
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

func (d Deps) runnable(ctx context.Context, r protocol.Request, known protocol.Versions) error {
	if r.Mode == protocol.ModeActivate {
		return nil
	}
	live, err := d.live(ctx)
	if err != nil {
		return err
	}
	return refuseUnless(delivery.Covers(known, live, r.Mode == protocol.ModeDeploy), protocol.CodePrecondition)
}
