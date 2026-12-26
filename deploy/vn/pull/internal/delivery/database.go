package delivery

import (
	"slices"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type Database struct {
	Release     protocol.Release
	Known, Live protocol.Versions
}

func NeedsDatabase(step protocol.Step) bool {
	switch step {
	case protocol.StepHostApply, protocol.StepRender, protocol.StepMigrate, protocol.StepStart:
		return true
	default:
		return false
	}
}

func Covers(known, live protocol.Versions, migrates bool) bool {
	return known.Validate() == nil && live.Validate() == nil && len(known.Documents) > 0 &&
		contains(known.Migrations, live.Migrations) && contains(known.Documents, live.Documents) &&
		(migrates || contains(live.Migrations, known.Migrations))
}

func (db Database) runs(release protocol.Release, migrates bool) bool {
	return db.Release == release && Covers(db.Known, db.Live, migrates)
}

func contains(all, some []protocol.ID) bool {
	return !slices.ContainsFunc(some, func(v protocol.ID) bool { return !slices.Contains(all, v) })
}

func migrates(j protocol.Journal) bool {
	if j.Recovery != nil {
		return j.Recovery.Migrate
	}
	return j.Request.Mode == protocol.ModeDeploy
}
