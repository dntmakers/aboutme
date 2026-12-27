package delivery_test

import (
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestEvidenceMode(t *testing.T) {
	enrolled := load(t).installed
	for tag, want := range map[protocol.Tag]protocol.Mode{
		"v0.9.8": protocol.ModeRollback, "v0.9.9": protocol.ModeDeploy, "v0.9.10": protocol.ModeDeploy, "v0.11.0": protocol.ModeDeploy,
	} {
		if got := delivery.EvidenceMode(enrolled, tag); got != want {
			t.Errorf("EvidenceMode(%s) = %s, want %s", tag, got, want)
		}
	}
}

func denying(commits ...protocol.SHA) protocol.Policy { return protocol.Policy{DeniedCommits: commits} }

func TestInstalls(t *testing.T) {
	f := load(t)
	claims := delivery.Claims(f.request)
	kept := with(claims, func(e *delivery.Evidence) { e.Observer.Action = protocol.ObserverKeep })
	kept.Observer.Image = nil
	target := with(f.target(f.request), func(i *protocol.Installed) { i.AppliedConfigRevision = 2 })
	for _, tc := range []struct {
		name   string
		mode   protocol.Mode
		e      delivery.Evidence
		policy protocol.Policy
		edit   func(*protocol.Installed)
	}{
		{"deploy", protocol.ModeDeploy, claims, protocol.Policy{}, func(*protocol.Installed) {}},
		{"deploy that keeps the observer", protocol.ModeDeploy, kept, protocol.Policy{}, func(i *protocol.Installed) { i.Observer = f.installed.Observer }},
		{"rollback keeps the maintenance image", protocol.ModeRollback, claims, protocol.Policy{}, func(i *protocol.Installed) { i.Maintenance = f.installed.Maintenance }},
		{"activation changes no file", protocol.ModeActivate, claims, protocol.Policy{}, func(i *protocol.Installed) {
			i.Maintenance, i.Observer = f.installed.Maintenance, f.installed.Observer
			i.BundleCommit, i.BundleHash = f.installed.BundleCommit, f.installed.BundleHash
		}},
		{"rollback leaves a denied maintenance image", protocol.ModeRollback, claims, denying(f.installed.Maintenance.SourceCommit), func(*protocol.Installed) {}},
		{"rollback removes a denied observer", protocol.ModeRollback, kept, denying(f.installed.Observer.SourceCommit), func(i *protocol.Installed) {
			i.Maintenance, i.Observer = f.installed.Maintenance, nil
		}},
		{"deploy removes a denied observer", protocol.ModeDeploy, kept, denying(f.installed.Observer.SourceCommit), func(i *protocol.Installed) { i.Observer = nil }},
		{"requested observer stays named when it is denied", protocol.ModeDeploy, claims, denying(f.request.Observer.Image.SourceCommit), func(*protocol.Installed) {}},
	} {
		if got, want := tc.e.Installs(tc.policy, tc.mode, f.installed), with(target, tc.edit); hash(t, got) != hash(t, want) {
			t.Errorf("%s: Installs = %+v, want %+v", tc.name, got, want)
		}
	}
}

func TestAccept(t *testing.T) {
	f := load(t)
	enrolled := f.installed
	type input struct {
		mode     protocol.Mode
		target   protocol.Installed
		migrates bool
		o        delivery.Offer
	}
	offering := func(tag protocol.Tag) input {
		i := *f.repair(tag).ProposedInstalled
		e := evidenceFor(enrolled, i)
		e.Images = f.request.Images
		return input{delivery.EvidenceMode(enrolled, tag), i, false, delivery.Offer{
			Evidence: e, Tracked: "v0.10.1", Now: clock, Database: current(i.Release),
		}}
	}
	denyCommit := func(commit func(*input) protocol.SHA) func(*input) {
		return func(in *input) { in.o.Policy.DeniedCommits = []protocol.SHA{commit(in)} }
	}
	floor := func(tag, tracked protocol.Tag) func(*input) {
		return func(in *input) { in.o.Evidence.SchemaFloor, in.o.Tracked = &tag, tracked }
	}
	returning := func(in *input) { in.target, in.o.Evidence, in.o.Database = enrolled, nil, current(enrolled.Release) }
	modern := func(in *input) {
		in.o.Policy.Floor, in.o.Policy.ReleaseWorkflowID = &protocol.Floor{Tag: "v0.10.0"}, ptr(f.request.Publication.WorkflowID)
		in.o.Evidence.Publication = f.request.Publication
	}
	for _, tc := range []struct {
		name string
		tag  protocol.Tag
		code protocol.ErrorCode
		edit func(*input)
	}{
		{"newer release", "v0.10.1", "", func(*input) {}},
		{"older release", "v0.9.8", "", func(*input) {}},
		{"modern release", "v0.10.1", "", modern},
		{"host files that are enrolled", "v0.10.1", "", func(in *input) {
			in.target.BundleCommit, in.target.BundleHash = enrolled.BundleCommit, enrolled.BundleHash
			in.o.Evidence.BundleHash = proofHash(60)
		}},
		{"enrolled release without evidence", "v0.10.1", "", returning},
		{"schema floor at the release and the tracked floor", "v0.10.1", "", floor("v0.10.1", "v0.10.1")},

		{"denied source", "v0.9.8", protocol.CodeEvidenceRefused, denyCommit(func(in *input) protocol.SHA { return in.target.Release.SourceCommit })},
		{"denied new host files", "v0.10.1", protocol.CodeEvidenceRefused, denyCommit(func(in *input) protocol.SHA { return in.target.BundleCommit })},
		{"denied host files that stay enrolled", "v0.10.1", "", func(in *input) {
			in.target.BundleCommit, in.target.BundleHash = enrolled.BundleCommit, enrolled.BundleHash
			in.o.Policy = denying(enrolled.BundleCommit)
		}},
		{"denied maintenance image that is replaced", "v0.9.8", "", func(in *input) {
			in.o.Policy = denying(enrolled.Maintenance.SourceCommit)
			in.target.Maintenance = protocol.ObserverState{Tag: "v0.9.8", SourceCommit: newCommit, Digest: in.target.Caddy}
		}},
		{"denied kept observer that is removed", "v0.9.8", "", func(in *input) {
			in.o.Policy = denying(enrolled.Observer.SourceCommit)
			in.o.Evidence.Observer, in.target.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: enrolled.Observer}, nil
		}},
		{"denied observer source", "v0.10.1", protocol.CodeEvidenceRefused, denyCommit(func(in *input) protocol.SHA { return in.target.Observer.SourceCommit })},
		{"denied maintenance source", "v0.9.8", protocol.CodeEvidenceRefused, denyCommit(func(*input) protocol.SHA { return enrolled.Maintenance.SourceCommit })},
		{"denied enrolled release", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) {
			returning(in)
			in.o.Policy.DeniedCommits = []protocol.SHA{enrolled.Release.SourceCommit}
		}},
		{"modern release without publication", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) {
			modern(in)
			in.o.Evidence.Publication = nil
		}},
		{"legacy release with publication", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) { in.o.Evidence.Publication = f.request.Publication }},

		{"schema floor above the release", "v0.10.1", protocol.CodePrecondition, floor("v0.10.2", "v0.11.0")},
		{"schema floor above the tracked floor", "v0.10.1", protocol.CodePrecondition, floor("v0.10.1", "v0.10.0")},
		{"older release that migrates above the tracked floor", "v0.9.8", protocol.CodePrecondition, func(in *input) {
			floor("v0.9.8", "v0.9.7")(in)
			in.migrates = true
		}},
		{"malformed schema floor", "v0.10.1", protocol.CodeEvidenceRefused, floor("0.10.1", "v0.11.0")},
		{"old evidence", "v0.10.1", protocol.CodeEvidenceUnavailable, func(in *input) { in.o.Now = clock.Add(121 * time.Second) }},

		{"no evidence", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) { in.o.Evidence = nil }},
		{"enrolled release that migrates without evidence", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) {
			returning(in)
			in.migrates = true
		}},
		{"enrolled release with other host files", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) {
			returning(in)
			in.target.BundleHash = proofHash(77)
		}},
		{"older release without its record", "v0.9.8", protocol.CodeEvidenceRefused, func(in *input) { in.o.Evidence.RollbackEvidence = nil }},
		{"newer release with a rollback record", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) { in.o.Evidence.RollbackEvidence = ptr(proofHash(99)) }},
		{"another release", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) { in.target.Release.ReleaseID++ }},
		{"another image", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) { in.target.Web = proofHash(61) }},
		{"another observer", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) { in.target.Observer = nil }},
		{"host files of another commit", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) {
			in.target.BundleHash, in.o.Evidence.BundleHash = proofHash(60), proofHash(60)
			in.target.BundleCommit = enrolled.BundleCommit
		}},
		{"maintenance image of the enrolled release", "v0.10.1", protocol.CodeEvidenceRefused, func(in *input) { in.target.Maintenance = enrolled.Maintenance }},
		{"older release with its own maintenance image", "v0.9.8", protocol.CodeEvidenceRefused, func(in *input) {
			in.target.Maintenance = protocol.ObserverState{Tag: "v0.9.8", SourceCommit: newCommit, Digest: in.target.Caddy}
		}},
		{"uncovered database", "v0.10.1", protocol.CodePrecondition, func(in *input) { in.o.Database.Live = contract{3, 2}.versions() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := offering(tc.tag)
			tc.edit(&in)
			err := delivery.Accept(in.mode, enrolled, in.target, in.migrates, in.o)
			if got := refusal(t, err); got != tc.code {
				t.Errorf("Accept = %q, want %q", got, tc.code)
			}
		})
	}
	t.Run("activation above the tracked floor", func(t *testing.T) {
		claims := delivery.Claims(f.request)
		claims.Publication, claims.OldestRead = nil, clock
		o := delivery.Offer{Evidence: &claims, Tracked: "v0.9.9", Now: clock}
		target := claims.Installs(o.Policy, protocol.ModeActivate, enrolled)
		if err := delivery.Accept(protocol.ModeActivate, enrolled, target, false, o); refusal(t, err) != protocol.CodePrecondition {
			t.Errorf("Accept = %v", err)
		}
		o.Tracked, o.Policy = "v0.10.0", denying(enrolled.Maintenance.SourceCommit)
		if err := delivery.Accept(protocol.ModeActivate, enrolled, target, false, o); refusal(t, err) != protocol.CodeEvidenceRefused {
			t.Errorf("Accept beside a denied maintenance image = %v", err)
		}
		o.Policy = protocol.Policy{}
		if err := delivery.Accept(protocol.ModeActivate, enrolled, target, false, o); err != nil {
			t.Errorf("Accept = %v", err)
		}
	})
}

func TestAccept_ReturnsWithoutTheDeniedImagesThatAnEarlierRollbackKept(t *testing.T) {
	f := load(t)
	enrolled, denied := f.installed, source("v0.9.10")
	enrolled.Maintenance = protocol.ObserverState{Tag: "v0.9.10", SourceCommit: denied, Digest: proofHash(30)}
	enrolled.Observer = &protocol.ObserverState{Tag: "v0.9.10", SourceCommit: denied, Digest: proofHash(31)}
	o := delivery.Offer{Policy: denying(denied), Now: clock, Database: current(enrolled.Release)}
	if err := delivery.Accept(protocol.ModeDeploy, enrolled, enrolled, false, o); refusal(t, err) != protocol.CodeEvidenceRefused {
		t.Errorf("Accept of the snapshot that keeps them = %v", err)
	}
	back := withoutDenied(enrolled, o.Policy.DeniedCommits)
	if err := delivery.Accept(protocol.ModeDeploy, enrolled, back, false, o); err != nil || back.Observer != nil || back.Maintenance.Tag != "v0.9.9" {
		t.Errorf("Accept of %+v = %v", back, err)
	}
}
