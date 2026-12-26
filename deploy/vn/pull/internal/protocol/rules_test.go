package protocol_test

import (
	"errors"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type rule struct {
	name  string
	value any
}

func requireRefused(t *testing.T, rules []rule) {
	t.Helper()
	for _, r := range rules {
		if _, err := protocol.Encode(r.value); !errors.Is(err, protocol.ErrInvalid) {
			t.Errorf("%s: %v, want %v", r.name, err, protocol.ErrInvalid)
		}
	}
}

func requireAccepted(t *testing.T, rules []rule) {
	t.Helper()
	for _, r := range rules {
		if _, err := protocol.Encode(r.value); err != nil {
			t.Errorf("%s: %v", r.name, err)
		}
	}
}

func change[T any](value T, edit func(*T)) T {
	edit(&value)
	return value
}

func TestRequest_Rules(t *testing.T) {
	request := example[protocol.Request](t, "Request")
	evidence := protocol.HashBytes(nil)
	type R = protocol.Request
	requireAccepted(t, []rule{
		{"rollback with evidence", change(request, func(r *R) {
			r.Mode, r.Compatibility.RollbackEvidenceHash = protocol.ModeRollback, &evidence
		})},
		{"keeps no observer", change(request, func(r *R) { r.Observer = protocol.Observer{Action: protocol.ObserverKeep} })},
		{"ssh", change(request, func(r *R) {
			r.Authorization, r.Publication = protocol.Authorization{Kind: protocol.AuthorizationSSH}, nil
		})},
		{"earlier owner", change(request, func(r *R) {
			r.Images.Server.Repository = "ghcr.io/dannyota/aboutme-server"
			r.Images.Web.Repository = "ghcr.io/dannyota/aboutme-web"
			r.Images.Caddy.Repository = "ghcr.io/dannyota/aboutme-caddy"
		})},
	})
	requireRefused(t, []rule{
		{"rollback without evidence", change(request, func(r *R) { r.Mode = protocol.ModeRollback })},
		{"deploy with rollback evidence", change(request, func(r *R) { r.Compatibility.RollbackEvidenceHash = &evidence })},
		{"replaces with no observer", change(request, func(r *R) { r.Observer.Image = nil })},
		{"other repository", change(request, func(r *R) { r.Repository = "dannyota/aboutme" })},
		{"other target", change(request, func(r *R) { r.Target = "staging" })},
		{"short expiry", change(request, func(r *R) { r.ExpiresAt = "2026-12-26T01:02:02Z" })},
		{"long expiry", change(request, func(r *R) { r.ExpiresAt = "2026-12-26T01:02:04Z" })},
		{"mixed owners", change(request, func(r *R) { r.Images.Web.Repository = "ghcr.io/dannyota/aboutme-web" })},
		{"swapped images", change(request, func(r *R) { r.Images.Web, r.Images.Server = r.Images.Server, r.Images.Web })},
		{"unknown owner", change(request, func(r *R) { r.Images.Web.Repository = "ghcr.io/other/aboutme-web" })},
		{"second attempt", change(request, func(r *R) { r.Authorization.Attempt = 2 })},
		{"second publication attempt", change(request, func(r *R) {
			publication := *r.Publication
			publication.Attempt, r.Publication = 2, &publication
		})},
		{"ssh with a run", change(request, func(r *R) { r.Authorization.Kind = protocol.AuthorizationSSH })},
		{"repeated document version", change(request, func(r *R) { r.Compatibility.SupportedDocumentVersions = []uint64{1, 1} })},
	})
}

func TestAuthorization_RefusesZeroMembersForSSH(t *testing.T) {
	if _, err := protocol.Decode[protocol.Authorization]([]byte(`{"kind":"ssh","run_id":0}`)); !errors.Is(err, protocol.ErrCanonical) {
		t.Errorf("err = %v", err)
	}
}

func TestDeliveryAndJournal_Rules(t *testing.T) {
	configChange := example[protocol.ConfigChange](t, "ConfigChange")
	journal := example[protocol.Journal](t, "Journal")
	recovery := example[protocol.Recovery](t, "Recovery")
	record := example[protocol.RecoveryRecord](t, "RecoveryRecord")
	status := example[protocol.Status](t, "Status")
	proofs := make([]protocol.Hash, 7)
	for i := range proofs {
		proofs[i] = protocol.HashBytes([]byte{byte(i)})
	}
	type J = protocol.Journal
	versions := example[protocol.Versions](t, "Versions")
	requireAccepted(t, []rule{
		{"no stored document", change(versions, func(v *protocol.Versions) { v.Documents = nil })},
		{"six proofs", change(journal, func(j *J) { j.Proofs = proofs[:6] })},
		{"no proofs", change(journal, func(j *J) { j.Proofs = nil })},
		{"abort", protocol.Recovery{Action: protocol.ActionAbortUnchanged, EvidenceHash: recovery.EvidenceHash}},
	})
	requireRefused(t, []rule{
		{"skipped revision", change(configChange, func(c *protocol.ConfigChange) { c.NextRevision++ })},
		{"exhausted revision", change(configChange, func(c *protocol.ConfigChange) {
			c.PreviousRevision, c.NextRevision = protocol.MaxInteger, protocol.MaxInteger+1
		})},
		{"seven proofs", change(journal, func(j *J) { j.Proofs = proofs })},
		{"repeated proof", change(journal, func(j *J) { j.Proofs = []protocol.Hash{proofs[0], proofs[0]} })},
		{"repeated step", change(journal, func(j *J) { j.FinishedSteps = []protocol.Step{protocol.StepRender, protocol.StepRender} })},
		{"unknown step", change(journal, func(j *J) { j.FinishedSteps = []protocol.Step{"reboot"} })},
		{"other request", change(journal, func(j *J) { j.Request.Nonce = proofs[0] })},
		{"other generation", change(journal, func(j *J) { j.Binding.Generation++ })},
		{"repair without a snapshot", change(recovery, func(r *protocol.Recovery) { r.ProposedInstalled = nil })},
		{"abort with a snapshot", change(recovery, func(r *protocol.Recovery) { r.Action = protocol.ActionAbortUnchanged })},
		{"record without a snapshot", change(record, func(r *protocol.RecoveryRecord) { r.ProposedInstalled = nil })},
		{"other expected state", change(status, func(s *protocol.Status) { s.ExpectedState = proofs[0] })},
		{"no applied migration", change(versions, func(v *protocol.Versions) { v.Migrations = nil })},
		{"goose's own first row", change(versions, func(v *protocol.Versions) { v.Migrations = []protocol.ID{0, 1} })},
		{"migrations out of order", change(versions, func(v *protocol.Versions) { v.Migrations = []protocol.ID{2, 1} })},
		{"repeated stored version", change(versions, func(v *protocol.Versions) { v.Documents = []protocol.ID{3, 3} })},
		{"repeated action", change(example[protocol.OperationView](t, "OperationView"), func(o *protocol.OperationView) {
			o.AllowedActions = []protocol.RecoveryAction{protocol.ActionSettleRepaired, protocol.ActionSettleRepaired}
		})},
	})
}

func TestAttendance_Rules(t *testing.T) {
	ready := example[protocol.ChallengeReply](t, "ChallengeReply/ready")
	pending := example[protocol.ChallengeReply](t, "ChallengeReply/pending")
	maintenance := example[protocol.Receipt](t, "Receipt/maintenance")
	health := example[protocol.Receipt](t, "Receipt/ban")
	yes := true
	type C = protocol.ChallengeReply
	requireAccepted(t, []rule{{"pending before admission", change(pending, func(c *C) { c.Binding = nil })}})
	requireRefused(t, []rule{
		{"pending with a challenge", change(ready, func(c *C) { c.State = protocol.ChallengePending })},
		{"unavailable with a session", change(pending, func(c *C) { c.State = protocol.ChallengeUnavailable })},
		{"ready without a challenge", change(ready, func(c *C) { c.Challenge = nil })},
		{"ready without a binding", change(ready, func(c *C) { c.Binding = nil })},
		{"another session", change(ready, func(c *C) { c.SessionID = c.Binding.DeploymentID })},
		{"another binding", change(ready, func(c *C) {
			binding := *c.Binding
			binding.Generation++
			c.Binding = &binding
		})},
		{"maintenance without a marker", change(maintenance, func(r *protocol.Receipt) { r.MaintenanceMarker = nil })},
		{"maintenance with headers", change(maintenance, func(r *protocol.Receipt) { r.HSTS = &yes })},
		{"ban with a marker", change(health, func(r *protocol.Receipt) { r.MaintenanceMarker = &yes })},
		{"headers without nosniff", change(example[protocol.Receipt](t, "Receipt/headers"), func(r *protocol.Receipt) { r.NoSniff = nil })},
	})
}

func TestAdminCommand_Rules(t *testing.T) {
	command := example[protocol.AdminCommand](t, "AdminCommand/recover")
	type A = protocol.AdminCommand
	requireRefused(t, []rule{
		{"field of another verb", protocol.AdminCommand{Verb: protocol.VerbStatus, Revision: 1}},
		{"unknown verb", protocol.AdminCommand{Verb: "deploy"}},
		{"submit without a request", protocol.AdminCommand{Verb: protocol.VerbSubmit}},
		{"proof without a receipt", protocol.AdminCommand{Verb: protocol.VerbProof}},
		{"recover without a record", change(command, func(c *A) { c.Record = nil })},
		{"other evidence", change(command, func(c *A) {
			recovery := *c.Recovery
			recovery.EvidenceHash, c.Recovery = protocol.HashBytes(nil), &recovery
		})},
		{"other binding", change(command, func(c *A) {
			binding := *c.Binding
			binding.Generation++
			c.Binding = &binding
		})},
		{"other migration choice", change(command, func(c *A) {
			recovery := *c.Recovery
			recovery.Migrate, c.Recovery = false, &recovery
		})},
		{"other snapshot", change(command, func(c *A) {
			recovery, installed := *c.Recovery, *c.Recovery.ProposedInstalled
			installed.ConfigRevision++
			recovery.ProposedInstalled, c.Recovery = &installed, &recovery
		})},
	})
	for _, raw := range []string{`{}`, `{"verb":null}`, `{"verb":"deploy"}`, `{"verb":["status"]}`, `null`, `"status"`} {
		if _, err := protocol.Decode[protocol.AdminCommand]([]byte(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestReply_Rules(t *testing.T) {
	result, err := protocol.NewResult(protocol.ProofResult{Accepted: true})
	if err != nil {
		t.Fatal(err)
	}
	requireAccepted(t, []rule{{"result", result}, {"refusal", protocol.NewRefusal(protocol.CodeBusy)}})
	requireRefused(t, []rule{
		{"both", change(result, func(r *protocol.Reply) { r.Error = protocol.CodeBusy })},
		{"neither", protocol.Reply{Schema: 1}},
		{"success without a result", protocol.Reply{Schema: 1, OK: true}},
		{"refusal with a result", change(result, func(r *protocol.Reply) { r.OK, r.Error = false, protocol.CodeBusy })},
	})
	for _, raw := range []string{
		`{"ok":true,"result":null,"schema":1}`, `{"ok":true,"result":[],"schema":1}`,
		`{"error":"","ok":true,"result":{},"schema":1}`, `{"error":"busy","ok":false,"result":null,"schema":1}`,
	} {
		if _, err := protocol.Decode[protocol.Reply]([]byte(raw)); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	if _, err := protocol.NewResult(protocol.Binding{}); err == nil {
		t.Error("NewResult accepted an invalid value")
	}
}

func TestLists_AreSortedAndUnique(t *testing.T) {
	policy := example[protocol.Policy](t, "Policy")
	managed := example[protocol.Managed](t, "Managed")
	baseline := example[protocol.Baseline](t, "Baseline")
	permit := example[protocol.Permit](t, "Permit")
	bundle := example[protocol.Bundle](t, "Bundle")
	migrations := example[protocol.MigrationManifest](t, "MigrationManifest")
	versions := example[protocol.ControlVersions](t, "ControlVersions")
	quiescence := example[protocol.Quiescence](t, "Quiescence")
	type P = protocol.Policy
	requireRefused(t, []rule{
		{"maintainers", change(policy, func(p *P) { p.MaintainerIDs = []protocol.ID{2, 1} })},
		{"denied commits", change(policy, func(p *P) { p.DeniedCommits = twice(p.DeniedCommits[0]) })},
		{"denied runs", change(policy, func(p *P) { p.DeniedRuns = twice(p.DeniedRuns[0]) })},
		{"denied digests", change(policy, func(p *P) { p.DeniedDigests = twice(p.DeniedDigests[0]) })},
		{"managed files", change(managed, func(m *protocol.Managed) { m.Files = []protocol.ManagedFile{m.Files[1], m.Files[0]} })},
		{"baseline files", change(baseline, func(b *protocol.Baseline) { b.Files = twice(b.Files[0]) })},
		{"baseline secrets", change(baseline, func(b *protocol.Baseline) { b.Secrets = twice(b.Secrets[0]) })},
		{"permit units", change(permit, func(p *protocol.Permit) { p.Units = twice(p.Units[0]) })},
		{"bundle", protocol.Bundle{bundle[1], bundle[0]}},
		{"migrations", protocol.MigrationManifest{migrations[1], migrations[0]}},
		{"control versions", protocol.ControlVersions{versions[1], versions[0]}},
		{"quiescence units", change(quiescence, func(q *protocol.Quiescence) { q.Units = twice(q.Units[0]) })},
		{"containers", change(quiescence, func(q *protocol.Quiescence) { q.Containers = twice("a") })},
	})
}

func twice[T any](v T) []T { return []T{v, v} }

func TestPaths_AreCleanAndInPlace(t *testing.T) {
	file := example[protocol.ManagedFile](t, "ManagedFile")
	type F = protocol.ManagedFile
	var rules []rule
	for _, source := range []string{"", ".", "..", "../x", "/x", "a/../b", "a//b", "a/"} {
		rules = append(rules, rule{"source " + source, change(file, func(f *F) { f.Source = source })})
	}
	for _, target := range []string{"", "etc", "/etc/", "/etc/../x", "//etc"} {
		rules = append(rules, rule{"path " + target, change(file, func(f *F) { f.Path = target })})
	}
	requireRefused(t, rules)
}
