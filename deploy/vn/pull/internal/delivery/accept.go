package delivery

import (
	"slices"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const evidenceLifetime = 120 * time.Second

type Evidence struct {
	Release           protocol.Release
	Images            protocol.Images
	Observer          protocol.Observer
	BundleCommit      protocol.SHA
	BundleHash        protocol.Hash
	SchemaFloor       *protocol.Tag
	MigrationManifest protocol.Hash
	Known             protocol.Versions
	Publication       *protocol.Publication
	RollbackEvidence  *protocol.Hash
	OldestRead        time.Time
}

type Offer struct {
	Policy   protocol.Policy
	Evidence *Evidence
	Tracked  protocol.Tag
	Now      time.Time
	Database Database
}

func Claims(r protocol.Request) Evidence {
	return Evidence{
		Release: r.Release, Images: r.Images, Observer: r.Observer,
		BundleCommit: r.Coordinator.Commit, BundleHash: r.Coordinator.BundleHash,
		MigrationManifest: r.Compatibility.MigrationManifest,
		Publication:       r.Publication, RollbackEvidence: r.Compatibility.RollbackEvidenceHash,
	}
}

func (e Evidence) Installs(p protocol.Policy, mode protocol.Mode, enrolled protocol.Installed) protocol.Installed {
	next := enrolled
	next.Release = e.Release
	next.Server, next.Web, next.Caddy = e.Images.Server.AMD64Digest, e.Images.Web.AMD64Digest, e.Images.Caddy.AMD64Digest
	if mode == protocol.ModeActivate {
		return next
	}
	next = retained(p, next)
	next.BundleCommit, next.BundleHash = e.BundleCommit, e.BundleHash
	if e.Observer.Action == protocol.ObserverReplace {
		next.Observer = copied(e.Observer.Image)
	}
	if mode == protocol.ModeDeploy {
		next.Maintenance = ownMaintenance(next)
	}
	return next
}

func retained(p protocol.Policy, i protocol.Installed) protocol.Installed {
	if denied(p, i.Maintenance.SourceCommit) {
		i.Maintenance = ownMaintenance(i)
	}
	if i.Observer != nil && denied(p, i.Observer.SourceCommit) {
		i.Observer = nil
	}
	return i
}

func ownMaintenance(i protocol.Installed) protocol.ObserverState {
	return protocol.ObserverState{Tag: i.Release.Tag, SourceCommit: i.Release.SourceCommit, Digest: i.Caddy}
}

func denied(p protocol.Policy, commit protocol.SHA) bool {
	return slices.Contains(p.DeniedCommits, commit)
}

func EvidenceMode(enrolled protocol.Installed, tag protocol.Tag) protocol.Mode {
	if tag.Compare(enrolled.Release.Tag) < 0 {
		return protocol.ModeRollback
	}
	return protocol.ModeDeploy
}

func Accept(mode protocol.Mode, enrolled, target protocol.Installed, migrates bool, o Offer) error {
	if err := Permitted(o.Policy, mode, enrolled, target, o.Evidence); err != nil {
		return err
	}
	if o.Evidence == nil {
		if migrates || !sameSnapshot(target, retained(o.Policy, enrolled)) {
			return Refusal{Code: protocol.CodeEvidenceRefused}
		}
	} else if err := o.Evidence.supports(mode, enrolled, target, o); err != nil {
		return err
	}
	if mode != protocol.ModeActivate && !o.Database.runs(target.Release, migrates) {
		return Refusal{Code: protocol.CodePrecondition}
	}
	return nil
}

func Permitted(p protocol.Policy, mode protocol.Mode, enrolled, target protocol.Installed, e *Evidence) error {
	refused := denied(p, target.Release.SourceCommit) || denied(p, target.Maintenance.SourceCommit) ||
		target.Observer != nil && denied(p, target.Observer.SourceCommit) ||
		target.BundleCommit != enrolled.BundleCommit && denied(p, target.BundleCommit)
	proved := e == nil || published(p, target.Release.Tag, e.Publication) &&
		(mode == protocol.ModeRollback) == (e.RollbackEvidence != nil)
	if refused || !proved {
		return Refusal{Code: protocol.CodeEvidenceRefused}
	}
	return nil
}

func (e Evidence) supports(mode protocol.Mode, enrolled, target protocol.Installed, o Offer) error {
	if err := e.Fresh(o.Now); err != nil {
		return err
	}
	want := e.Installs(o.Policy, mode, enrolled)
	keeps := want
	keeps.BundleCommit, keeps.BundleHash = enrolled.BundleCommit, enrolled.BundleHash
	if !sameSnapshot(target, want) && !sameSnapshot(target, keeps) || e.SchemaFloor != nil && e.SchemaFloor.Validate() != nil {
		return Refusal{Code: protocol.CodeEvidenceRefused}
	}
	tag := target.Release.Tag
	above := e.SchemaFloor != nil && (e.SchemaFloor.Compare(tag) > 0 || e.SchemaFloor.Compare(o.Tracked) > 0)
	if above || mode == protocol.ModeActivate && tag.Compare(o.Tracked) > 0 {
		return Refusal{Code: protocol.CodePrecondition}
	}
	return nil
}

func (e Evidence) Fresh(now time.Time) error {
	age := now.Sub(e.OldestRead)
	comparable := monotonic(e.OldestRead) || !monotonic(now)
	if !comparable || age < 0 || age > evidenceLifetime {
		return Refusal{Code: protocol.CodeEvidenceUnavailable}
	}
	return nil
}

func monotonic(t time.Time) bool { return t != t.Round(0) }

func Modern(p protocol.Policy, tag protocol.Tag) bool {
	return p.Floor != nil && tag.Compare(p.Floor.Tag) >= 0
}

func published(p protocol.Policy, tag protocol.Tag, publication *protocol.Publication) bool {
	if !Modern(p, tag) {
		return publication == nil
	}
	return publication != nil && p.ReleaseWorkflowID != nil && *p.ReleaseWorkflowID == publication.WorkflowID
}
