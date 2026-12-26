package delivery_test

import (
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func versions(migrations, documents []protocol.ID) protocol.Versions {
	return protocol.Versions{Migrations: migrations, Documents: documents}
}

func TestCovers(t *testing.T) {
	type ids = []protocol.ID
	known := versions(ids{1, 2, 4}, ids{1, 2, 3})
	for _, tc := range []struct {
		name           string
		known, live    protocol.Versions
		starts, before bool
	}{
		{"same migrations", known, versions(ids{1, 2, 4}, ids{1, 3}), true, true},
		{"no stored document", known, versions(ids{1, 2, 4}, nil), true, true},
		{"migration still to apply", known, versions(ids{1, 2}, ids{1}), false, true},
		{"newer migration", known, versions(ids{1, 2, 4, 5}, ids{1}), false, false},
		{"unknown migration with the same head and count", known, versions(ids{1, 3, 4}, ids{1}), false, false},
		{"unknown migration below the head", known, versions(ids{1, 2, 3, 4}, ids{1}), false, false},
		{"missing migration below the head", known, versions(ids{1, 4}, ids{1}), false, true},
		{"newer document", known, versions(ids{1, 2, 4}, ids{1, 4}), false, false},
		{"unmeasured database", known, protocol.Versions{}, false, false},
		{"unreadable release", protocol.Versions{}, known, false, false},
		{"release without document versions", versions(ids{1}, nil), versions(ids{1}, nil), false, false},
		{"unsorted release", versions(ids{2, 1, 4}, ids{1}), versions(ids{1, 2, 4}, ids{1}), false, false},
		{"unsorted measurement", known, versions(ids{2, 1, 4}, ids{1}), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := delivery.Covers(tc.known, tc.live, false); got != tc.starts {
				t.Errorf("Covers = %t, want %t", got, tc.starts)
			}
			if got := delivery.Covers(tc.known, tc.live, true); got != tc.before {
				t.Errorf("Covers before a migration = %t, want %t", got, tc.before)
			}
		})
	}
}

func TestRecover_ComparesTheReleaseWithTheLiveDatabase(t *testing.T) {
	f := load(t)
	s, admitted := f.owned(t, protocol.ModeDeploy)
	ended := with(admitted, running(protocol.PhaseFailed, cleaned(protocol.CleanupDone)))
	repair, back, restore := f.repair("v0.10.1"), f.returning(), plain(protocol.ActionRestorePrevious)
	older := f.repair("v0.9.8")
	migrating := with(repair, func(r *protocol.Recovery) { r.Migrate = true })
	for _, tc := range []struct {
		name        string
		r           protocol.Recovery
		known, live contract
		accepts     bool
	}{
		{"repair on its own schema", repair, contract{3, 3}, contract{3, 2}, true},
		{"repair before its migration", migrating, contract{3, 3}, contract{2, 2}, true},
		{"repair without the migration that it needs", repair, contract{3, 3}, contract{2, 2}, false},
		{"previous release", back, contract{2, 2}, contract{2, 2}, true},
		{"previous release on a newer schema", back, contract{2, 2}, contract{3, 2}, false},
		{"previous release with a newer document", back, contract{2, 2}, contract{2, 3}, false},
		{"release below the previous one", older, contract{2, 1}, contract{2, 1}, true},
		{"release below the one whose own deployment migrated", older, contract{1, 2}, contract{2, 2}, false},
		{"release that cannot read what an earlier one wrote", older, contract{2, 1}, contract{2, 2}, false},
		{"restore", restore, contract{2, 2}, contract{2, 2}, true},
		{"restore on a newer schema", restore, contract{2, 2}, contract{3, 2}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := offerFor(s, tc.r)
			o.Database.Known, o.Database.Live = tc.known.versions(), tc.live.versions()
			_, err := delivery.Recover(s, ended, 9, tc.r, o)
			if want := map[bool]protocol.ErrorCode{false: protocol.CodePrecondition}[tc.accepts]; refusal(t, err) != want {
				t.Errorf("Recover = %v, want %q", err, want)
			}
		})
	}
	t.Run("unmeasured", func(t *testing.T) {
		for _, r := range []protocol.Recovery{repair, back, restore} {
			o := offerFor(s, r)
			o.Database = delivery.Database{}
			if _, err := delivery.Recover(s, ended, 9, r, o); refusal(t, err) != protocol.CodePrecondition {
				t.Errorf("Recover(%s) = %v", r.Action, err)
			}
		}
		if _, err := delivery.Recover(s, ended, 9, plain(protocol.ActionAbortUnchanged), delivery.Offer{}); err != nil {
			t.Errorf("abort_unchanged starts nothing, but Recover = %v", err)
		}
	})
	t.Run("versions of another release", func(t *testing.T) {
		o := offerFor(s, repair)
		o.Database = current(back.ProposedInstalled.Release)
		if _, err := delivery.Recover(s, ended, 9, repair, o); refusal(t, err) != protocol.CodePrecondition {
			t.Errorf("Recover = %v", err)
		}
	})
}

func TestBegin_ComparesTheReleaseWithTheLiveDatabase(t *testing.T) {
	f := load(t)
	s, deploy := f.owned(t, protocol.ModeDeploy)
	_, rollback := f.owned(t, protocol.ModeRollback)
	known := contract{2, 2}
	pendingMigration, applied, newerSchema, newerDocument := contract{1, 2}, contract{2, 2}, contract{3, 2}, contract{2, 3}
	checking := running(protocol.PhaseMaintenanceProved, proved(1), quiesced)
	rendering := running(protocol.PhaseHostApplied, proved(1), quiesced)
	run := dispatch(0, deploy.Request.Release.SourceCommit)
	repair := f.repair("v0.10.1")
	migrating := with(repair, func(r *protocol.Recovery) { r.Migrate = true })
	repairs := func(r protocol.Recovery, steps ...protocol.Step) journal {
		return with(deploy, recovering(r, quiesced, proved(1), did(append(steps, protocol.StepQuiesce)...)))
	}
	for _, tc := range []struct {
		name    string
		j       journal
		step    protocol.Step
		run     *protocol.MigrationRun
		accepts []contract
	}{
		{"deploy host files", with(deploy, checking), protocol.StepHostApply, nil, []contract{pendingMigration, applied}},
		{"deploy render", with(deploy, rendering), protocol.StepRender, nil, []contract{pendingMigration, applied}},
		{"deploy migration", with(deploy, running(protocol.PhaseRendered, proved(1))), protocol.StepMigrate, run, []contract{pendingMigration, applied}},
		{"deploy start", with(deploy, running(protocol.PhaseMigrated, proved(1), did(protocol.StepMigrate))), protocol.StepStart, nil, []contract{applied}},
		{"repair host files", repairs(repair), protocol.StepHostApply, nil, []contract{applied}},
		{"repair render", repairs(repair), protocol.StepRender, nil, []contract{applied}},
		{"repair start", repairs(repair, protocol.StepRender), protocol.StepStart, nil, []contract{applied}},
		{"repair host files before a migration", repairs(migrating), protocol.StepHostApply, nil, []contract{pendingMigration, applied}},
		{"repair migration", repairs(migrating, protocol.StepRender), protocol.StepMigrate, dispatch(1, newCommit), []contract{pendingMigration, applied}},
		{"repair start after its migration", repairs(migrating, protocol.StepRender, protocol.StepMigrate), protocol.StepStart, nil, []contract{applied}},
		{"rollback host files", with(rollback, checking), protocol.StepHostApply, nil, []contract{applied}},
		{"rollback render", with(rollback, rendering), protocol.StepRender, nil, []contract{applied}},
		{"rollback start", with(rollback, running(protocol.PhaseRendered, proved(1))), protocol.StepStart, nil, []contract{applied}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			accepted := map[contract]bool{}
			for _, live := range tc.accepts {
				accepted[live] = true
			}
			owned := with(s, func(s *state) { s.Owner = &tc.j.Binding })
			db := delivery.Database{Release: delivery.WantedRelease(tc.j), Known: known.versions()}
			for _, live := range []contract{pendingMigration, applied, newerSchema, newerDocument} {
				db.Live = live.versions()
				if _, err := delivery.Begin(owned, tc.j, tc.step, tc.run, db); (err == nil) != accepted[live] {
					t.Errorf("Begin on %+v = %v, want accepted %t", live, err, accepted[live])
				}
			}
			for name, db := range map[string]delivery.Database{
				"unmeasured": {}, "of another release": current(tc.j.Previous.Release),
			} {
				if _, err := delivery.Begin(owned, tc.j, tc.step, tc.run, db); refusal(t, err) != protocol.CodePrecondition {
					t.Errorf("Begin %s = %v", name, err)
				}
			}
		})
	}
}
