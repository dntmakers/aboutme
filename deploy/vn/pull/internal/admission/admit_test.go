package admission_test

import (
	"bytes"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func TestAdmit_ConsumesTheGenerationInOneFenceWrite(t *testing.T) {
	x := newFixture(t).seed()
	b, err := admission.Admit(t.Context(), x.deps(), x.request)
	must(t, err)
	if b.Generation != x.request.Generation || b.RequestHash != hashOf(t, x.request) || b.Validate() != nil {
		t.Errorf("binding = %+v", b)
	}
	f := x.fence()
	if f.Delivery.Owner == nil || *f.Delivery.Owner != b || f.Delivery.Expectation.Generation != uint64(b.Generation) {
		t.Errorf("delivery = %+v", f.Delivery)
	}
	if f.Delivery.Expectation.Revision != x.state.Expectation.Revision || !f.Delivery.Expectation.Paused {
		t.Errorf("expectation = %+v", f.Delivery.Expectation)
	}
	token, err := protocol.Token(b)
	must(t, err)
	want := state.Operation{ID: token, Kind: "deploy", Tag: "v0.10.0", StartedAt: "2026-12-25T02:00:00Z", CheckedAt: "2026-12-25T02:00:00Z"}
	if f.Operation == nil || *f.Operation != want {
		t.Errorf("operation = %+v, want %+v", f.Operation, want)
	}
	raw, _ := x.disk.Get(journalPath(b.DeploymentID, "journal.json"))
	j, err := protocol.Decode[protocol.Journal](raw)
	must(t, err)
	if hashOf(t, j.Target) != hashOf(t, x.evidence.evidence.Installs(x.policy, protocol.ModeDeploy, x.state.Expectation.Installed)) {
		t.Errorf("target = %+v", j.Target)
	}
	if j.Phase != protocol.PhaseAdmitted || j.Executor != nil || j.Binding != b ||
		hashOf(t, j.Previous) != hashOf(t, x.state.Expectation.Installed) {
		t.Errorf("journal = %+v", j)
	}
	if record, _ := x.disk.Get(journalPath(b.DeploymentID, "previous-release.json")); !bytes.Equal(record, x.host.measured.ReleaseJSON) {
		t.Errorf("previous release = %s", record)
	}
	x.wantLocks("bundle", "delivery", "fence")
	x.wantOrder("lock bundle", "lock delivery", "write previous-release.json", "write journal.json", "write fence.json",
		"write deploy-status.json", "unlock delivery", "unlock bundle")
}

func TestAdmit_AcceptsEachMode(t *testing.T) {
	for _, tc := range []struct {
		name    string
		prepare func(*fixture)
	}{
		{"approved deployment while polling", func(x *fixture) {
			x.state.Expectation.Paused = false
			x.request.Authorization = example[protocol.Request](x.t, "Request").Authorization
			x.rebind()
		}},
		{"same release again", func(x *fixture) { x.installedRequest(protocol.ModeDeploy) }},
		{"same release after a configuration change", func(x *fixture) {
			x.state.Expectation.Installed.AppliedConfigRevision = 2
			x.host.measured.Applied = false
			x.installedRequest(protocol.ModeDeploy)
		}},
		{"activation", func(x *fixture) { x.installedRequest(protocol.ModeActivate) }},
		{"rollback", func(x *fixture) { rollback(x) }},
		{"rollback from a denied release", func(x *fixture) {
			rollback(x)
			x.request.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: x.state.Expectation.Installed.Observer}
			x.rebind()
			i := x.state.Expectation.Installed
			x.policy.DeniedCommits = []protocol.SHA{i.Observer.SourceCommit, i.Release.SourceCommit}
		}},
		{"release without a schema floor", func(x *fixture) { x.evidence.evidence.SchemaFloor = nil }},
		{"no observer", func(x *fixture) {
			x.state.Expectation.Installed.Observer = nil
			x.host.measured.Candidate.Observer = nil
			x.request.Observer = protocol.Observer{Action: protocol.ObserverKeep}
			x.rebind()
		}},
		{"policy and toolchain replaced since the last deployment", func(x *fixture) {
			x.host.measured.Candidate.PolicyHash = digest("a")
			x.host.measured.Candidate.ToolchainHash = digest("b")
			x.request.Coordinator.PolicyHash = digest("a")
			x.request.Coordinator.ToolchainHash = digest("b")
			x.rebind()
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			tc.prepare(x)
			x.seed()
			b, err := admission.Admit(t.Context(), x.deps(), x.request)
			must(t, err)
			if f := x.fence(); *f.Delivery.Owner != b || f.Operation.Kind != string(x.request.Mode) {
				t.Errorf("fence = %+v, %+v", f.Delivery.Owner, f.Operation)
			}
		})
	}
}

func rollback(x *fixture) {
	x.request.Mode = protocol.ModeRollback
	x.request.Release.Tag = "v0.9.8"
	x.request.Publication = nil
	x.request.Compatibility.RollbackEvidenceHash = put(digest("c"))
	x.rebind()
}

type refusal struct {
	name    string
	code    protocol.ErrorCode
	prepare func(*fixture)
}

func requestRefusals() []refusal {
	return []refusal{
		{"invalid request", protocol.CodeInvalidRequest, func(x *fixture) { x.request.Nonce = "" }},
		{"another repository", protocol.CodeInvalidRequest, func(x *fixture) { x.request.RepositoryID++ }},
		{"approved rollback", protocol.CodePrecondition, func(x *fixture) {
			x.state.Expectation.Paused = false
			rollback(x)
			x.request.Authorization = example[protocol.Request](x.t, "Request").Authorization
		}},
		{"activation with a new observer", protocol.CodePrecondition, func(x *fixture) {
			x.installedRequest(protocol.ModeActivate)
			x.request.Observer.Action = protocol.ObserverReplace
		}},
		{"created in the future", protocol.CodePrecondition, func(x *fixture) { x.now = x.now.Add(-2 * time.Minute) }},
		{"expired", protocol.CodeStale, func(x *fixture) { x.now = x.now.Add(24*time.Hour - time.Minute) }},
		{"another epoch", protocol.CodeStale, func(x *fixture) { x.request.Epoch = "00000009-0000-4000-8000-000000000009" }},
		{"consumed generation", protocol.CodeStale, func(x *fixture) { x.request.Generation-- }},
		{"skipped generation", protocol.CodeStale, func(x *fixture) { x.request.Generation++ }},
		{"another expected state", protocol.CodeStale, func(x *fixture) { x.request.ExpectedState = digest("d") }},
		{"SSH request while polling", protocol.CodeNotPaused, func(x *fixture) {
			x.state.Expectation.Paused = false
			x.rebind()
		}},
		{"approved request while paused", protocol.CodePrecondition, func(x *fixture) {
			x.request.Authorization = example[protocol.Request](x.t, "Request").Authorization
		}},
		{"older release", protocol.CodePrecondition, func(x *fixture) {
			x.request.Release.Tag, x.request.Publication = "v0.9.8", nil
		}},
		{"same tag, other image", protocol.CodePrecondition, func(x *fixture) {
			x.installedRequest(protocol.ModeDeploy)
			x.request.Images.Web.AMD64Digest = digest("e")
		}},
		{"same tag, other commit", protocol.CodePrecondition, func(x *fixture) {
			x.installedRequest(protocol.ModeDeploy)
			x.request.Release.SourceCommit = x.request.Coordinator.Commit
		}},
		{"rollback to the same release", protocol.CodePrecondition, func(x *fixture) {
			x.installedRequest(protocol.ModeDeploy)
			x.request.Mode = protocol.ModeRollback
			x.request.Compatibility.RollbackEvidenceHash = put(digest("c"))
		}},
		{"rollback below the security floor", protocol.CodePrecondition, func(x *fixture) {
			rollback(x)
			x.request.Release.Tag = "v0.9.7"
		}},
		{"activation of another release", protocol.CodePrecondition, func(x *fixture) {
			x.request.Mode, x.request.Observer.Action = protocol.ModeActivate, protocol.ObserverKeep
		}},
		{"activation with an unapplied configuration", protocol.CodePrecondition, func(x *fixture) {
			x.state.Expectation.Installed.AppliedConfigRevision = 2
			x.installedRequest(protocol.ModeActivate)
		}},
		{"kept observer that is not installed", protocol.CodePrecondition, func(x *fixture) {
			x.request.Observer = protocol.Observer{Action: protocol.ObserverKeep}
		}},
		{"modern release without publication", protocol.CodeEvidenceRefused, func(x *fixture) { x.request.Publication = nil }},
		{"legacy release with publication", protocol.CodeEvidenceRefused, func(x *fixture) {
			x.policy.Floor.Tag = "v0.10.1"
		}},
		{"publication without an enrolled floor", protocol.CodeEvidenceRefused, func(x *fixture) { x.policy.Floor = nil }},
		{"another publication workflow", protocol.CodeEvidenceRefused, func(x *fixture) { x.request.Publication.WorkflowID++ }},
		{"approved release below the floor", protocol.CodePrecondition, func(x *fixture) {
			approved(x)
			x.request.Publication, x.policy.Floor.Tag = nil, "v0.10.1"
		}},
		{"another approval workflow", protocol.CodeEvidenceRefused, func(x *fixture) {
			approved(x)
			x.request.Authorization.WorkflowID++
		}},
		{"another environment", protocol.CodeEvidenceRefused, func(x *fixture) {
			approved(x)
			x.request.Authorization.EnvironmentID++
		}},
		{"denied commit", protocol.CodeEvidenceRefused, func(x *fixture) {
			x.policy.DeniedCommits = []protocol.SHA{x.request.Coordinator.Commit}
		}},
	}
}

func approved(x *fixture) {
	x.state.Expectation.Paused = false
	x.request.Authorization = example[protocol.Request](x.t, "Request").Authorization
	x.rebind()
}

func stateRefusals() []refusal {
	return []refusal{
		{"not enrolled", protocol.CodeNotEnrolled, func(x *fixture) { x.putFence() }},
		{"unreadable delivery", protocol.CodeUnsafeState, func(x *fixture) { x.putFence(`"delivery": {"schema":1}`) }},
		{"another owner", protocol.CodeOwned, func(x *fixture) {
			next := x.request
			x.own()
			x.request.Nonce = digest("9")
			x.seed()
			x.request.Generation = next.Generation
		}},
		{"host operation", protocol.CodeOwned, func(x *fixture) { x.seed(operationFields) }},
		{"open configuration change", protocol.CodeConfigOpen, func(x *fixture) {
			x.state.ConfigChange = openChange()
			x.seed()
		}},
		{"missing baseline", protocol.CodeUnsafeState, func(x *fixture) {
			must(x.t, x.disk.Remove(baselinePath(x.state.Expectation.Epoch, 3)))
		}},
	}
}

func openChange() *protocol.ConfigChange {
	return &protocol.ConfigChange{
		ChangeID: "00000003-0000-4000-8000-000000000003", PreviousRevision: 3, NextRevision: 4, StartedAt: "2026-12-25T01:30:00Z",
	}
}

func hostRefusals() []refusal {
	return []refusal{
		{"unsynchronized clock", protocol.CodePrecondition, func(x *fixture) { x.host.measured.ClockSynced = false }},
		{"host at work", protocol.CodeBusy, func(x *fixture) { x.host.measured.Quiet = false }},
		{"serving differs from its record", protocol.CodeDrift, func(x *fixture) { x.host.measured.Consistent = false }},
		{"marker", protocol.CodePrecondition, func(x *fixture) { x.host.marker = true }},
		{"deploy unit", protocol.CodeBusy, func(x *fixture) { x.host.active[deploy] = true }},
		{"converge unit", protocol.CodeBusy, func(x *fixture) { x.host.active[converge] = true }},
		{"reconcile unit", protocol.CodeBusy, func(x *fixture) { x.host.active[reconcile] = true }},
		{"unmeasurable host", protocol.CodeInternal, func(x *fixture) { x.host.err = errors.New("no answer") }},
		{"activation of a stopped release", protocol.CodePrecondition, func(x *fixture) {
			x.installedRequest(protocol.ModeActivate)
			x.host.measured.Applied = false
		}},
		{"activation above the tracked floor", protocol.CodePrecondition, func(x *fixture) {
			x.installedRequest(protocol.ModeActivate)
			x.host.measured.TrackedFloor = "v0.9.8"
		}},
		{"schema floor above the tracked floor", protocol.CodePrecondition, func(x *fixture) {
			x.evidence.evidence.SchemaFloor = put(protocol.Tag("v0.9.9"))
			x.host.measured.TrackedFloor = "v0.9.8"
		}},
		{"schema floor above the release", protocol.CodePrecondition, func(x *fixture) {
			x.evidence.evidence.SchemaFloor = put(protocol.Tag("v0.10.1"))
			x.host.measured.TrackedFloor = "v0.11.0"
		}},
		{"malformed schema floor", protocol.CodeEvidenceRefused, func(x *fixture) {
			x.evidence.evidence.SchemaFloor = put(protocol.Tag("0.9.8"))
		}},
	}
}

func evidenceRefusals() []refusal {
	refused := func(name string, change func(*delivery.Evidence)) refusal {
		return refusal{name, protocol.CodeEvidenceRefused, func(x *fixture) { change(&x.evidence.evidence) }}
	}
	return []refusal{
		{"refused", protocol.CodeEvidenceRefused, func(x *fixture) { x.evidence.err = admission.ErrRefused }},
		{"unavailable", protocol.CodeEvidenceUnavailable, func(x *fixture) { x.evidence.err = admission.ErrUnavailable }},
		{"another error", protocol.CodeInternal, func(x *fixture) { x.evidence.err = errors.New("parser failed") }},
		{"too old", protocol.CodeEvidenceUnavailable, func(x *fixture) { x.evidence.evidence.OldestRead = x.now.Add(-121 * time.Second) }},
		{"read in the future", protocol.CodeEvidenceUnavailable, func(x *fixture) { x.evidence.evidence.OldestRead = x.now.Add(time.Second) }},
		{"without a time", protocol.CodeEvidenceUnavailable, func(x *fixture) { x.evidence.evidence.OldestRead = time.Time{} }},
		refused("another publication", func(e *delivery.Evidence) {
			e.Publication = put(*e.Publication)
			e.Publication.DigestsAssetHash = digest("f")
		}),
		refused("no publication", func(e *delivery.Evidence) { e.Publication = nil }),
		refused("rollback evidence that nobody asked for", func(e *delivery.Evidence) { e.RollbackEvidence = put(digest("f")) }),
		{"another rollback evidence", protocol.CodeEvidenceRefused, func(x *fixture) {
			rollback(x)
			x.evidence.evidence.RollbackEvidence = put(digest("f"))
		}},
		refused("another release", func(e *delivery.Evidence) { e.Release.ReleaseID++ }),
		refused("another image", func(e *delivery.Evidence) { e.Images.Web.IndexDigest = digest("f") }),
		refused("another observer", func(e *delivery.Evidence) { e.Observer.Image = nil }),
		refused("another bundle", func(e *delivery.Evidence) { e.BundleHash = digest("f") }),
		refused("another bundle commit", func(e *delivery.Evidence) { e.BundleCommit = e.Release.SourceCommit }),
		{"activation with host files of another commit", protocol.CodeEvidenceRefused, func(x *fixture) {
			x.installedRequest(protocol.ModeActivate)
			x.evidence.evidence.BundleCommit = x.request.Release.SourceCommit
		}},
		refused("another migration manifest", func(e *delivery.Evidence) { e.MigrationManifest = digest("f") }),
		refused("other document versions", func(e *delivery.Evidence) { e.Known.Documents = []protocol.ID{1, 2} }),
	}
}

func sessionRefusals() []refusal {
	refused := func(name string, edit func(*fixture, *protocol.Attendance)) refusal {
		return refusal{name, protocol.CodePrecondition, func(x *fixture) {
			x.sessions.edit = func(a *protocol.Attendance) { edit(x, a) }
		}}
	}
	return []refusal{
		{"none", protocol.CodePrecondition, func(x *fixture) { x.sessions.err = admission.ErrNoSession }},
		{"unreadable", protocol.CodeInternal, func(x *fixture) { x.sessions.err = errors.New("no answer") }},
		refused("empty", func(_ *fixture, a *protocol.Attendance) { *a = protocol.Attendance{} }),
		refused("another epoch", func(_ *fixture, a *protocol.Attendance) { a.Epoch = "00000009-0000-4000-8000-000000000009" }),
		refused("another generation", func(_ *fixture, a *protocol.Attendance) { a.Generation++ }),
		refused("another request", func(_ *fixture, a *protocol.Attendance) { a.RequestHash = digest("9") }),
		refused("created in the future", func(x *fixture, a *protocol.Attendance) {
			a.CreatedAt = protocol.NewTime(x.now.Add(time.Second))
		}),
		refused("no longer armed", func(x *fixture, a *protocol.Attendance) { a.AdmitUntil = protocol.NewTime(x.now) }),
		refused("armed for too long", func(x *fixture, a *protocol.Attendance) {
			a.AdmitUntil = protocol.NewTime(x.now.Add(8*time.Minute + time.Second))
		}),
	}
}

func TestAdmit_ReadsTheSessionUnderTheDeliveryLock(t *testing.T) {
	x := newFixture(t).seed()
	_, err := admission.Admit(t.Context(), x.deps(), x.request)
	must(t, err)
	x.wantOrder("lock delivery", "read session", "write previous-release.json", "write fence.json", "unlock delivery")
}

func TestAdmit_NeedsASessionByDefault(t *testing.T) {
	x := newFixture(t).seed()
	d := x.deps()
	d.Sessions = admission.NoSessions{}
	_, err := admission.Admit(t.Context(), d, x.request)
	wantCode(t, err, protocol.CodePrecondition)
	x.wantUntouched()
}

func TestAdmit_RefusesWithoutAWrite(t *testing.T) {
	for group, cases := range map[string][]refusal{
		"request": requestRefusals(), "state": stateRefusals(), "host": hostRefusals(), "evidence": evidenceRefusals(),
		"session": sessionRefusals(),
	} {
		for _, tc := range cases {
			t.Run(group+"/"+tc.name, func(t *testing.T) {
				x := newFixture(t)
				if group == "state" {
					x.seed()
					tc.prepare(x)
				} else {
					tc.prepare(x)
					x.seed()
				}
				_, err := admission.Admit(t.Context(), x.deps(), x.request)
				wantCode(t, err, tc.code)
				x.wantUntouched()
				if (group == "request" || group == "state" && tc.name != "missing baseline") && x.evidence.calls != 0 {
					t.Error("evidence was read before the cheap checks")
				}
			})
		}
	}
}

func TestAdmit_RefusesDriftInEachMeasuredField(t *testing.T) {
	other := digest("9")
	for name, change := range map[string]func(*fixture, *admission.Measured){
		"release tag":        func(_ *fixture, m *admission.Measured) { m.Candidate.Release.Tag = "v0.9.8" },
		"server":             func(_ *fixture, m *admission.Measured) { m.Candidate.Server = other },
		"web":                func(_ *fixture, m *admission.Measured) { m.Candidate.Web = other },
		"caddy":              func(_ *fixture, m *admission.Measured) { m.Candidate.Caddy = other },
		"maintenance tag":    func(_ *fixture, m *admission.Measured) { m.Candidate.Maintenance.Tag = "v0.9.8" },
		"maintenance digest": func(_ *fixture, m *admission.Measured) { m.Candidate.Maintenance.Digest = other },
		"observer digest":    func(_ *fixture, m *admission.Measured) { m.Candidate.Observer.Digest = other },
		"observer absent":    func(_ *fixture, m *admission.Measured) { m.Candidate.Observer = nil },
		"bundle":             func(_ *fixture, m *admission.Measured) { m.Candidate.BundleHash = other },
		"policy":             func(_ *fixture, m *admission.Measured) { m.Candidate.PolicyHash = other },
		"toolchain":          func(_ *fixture, m *admission.Measured) { m.Candidate.ToolchainHash = other },
		"minimum tag":        func(_ *fixture, m *admission.Measured) { m.Candidate.MinimumTag = "v0.9.9" },
		"control version":    func(x *fixture, _ *admission.Measured) { x.request.Coordinator.ControlVersion++ },
		"requested bundle": func(x *fixture, _ *admission.Measured) {
			x.request.Coordinator.BundleHash = other
			x.evidence.evidence.BundleHash = other
		},
		"host and requested bundle": func(x *fixture, m *admission.Measured) {
			x.request.Coordinator.BundleHash = other
			x.evidence.evidence.BundleHash = other
			m.Candidate.BundleHash = other
		},
		"release record": func(_ *fixture, m *admission.Measured) {
			m.ReleaseJSON = bytes.Replace(m.ReleaseJSON, []byte("v0.9.9"), []byte("v0.9.8"), 1)
		},
		"no release record": func(_ *fixture, m *admission.Measured) { m.ReleaseJSON = nil },
		"environment file":  func(x *fixture, _ *admission.Measured) { x.host.inputs.Files[0].Fingerprint = other },
		"secret version":    func(x *fixture, _ *admission.Measured) { x.host.inputs.Secrets[0].ID = "ffff" },
	} {
		t.Run(name, func(t *testing.T) {
			x := newFixture(t)
			change(x, &x.host.measured)
			x.seed()
			_, err := admission.Admit(t.Context(), x.deps(), x.request)
			wantCode(t, err, protocol.CodeDrift)
			x.wantUntouched()
		})
	}
}

func TestAdmit_RefusesEachImageInTheReleaseRecord(t *testing.T) {
	for _, component := range []string{"server_image", "web_image", "caddy_image", "maintenance_image"} {
		t.Run(component, func(t *testing.T) {
			x := newFixture(t).seed()
			lines := strings.Split(string(x.host.measured.ReleaseJSON), "\n")
			i := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, component) })
			lines[i] = `  "` + component + `": "ghcr.io/dntmakers/aboutme-server@` + string(digest("9")) + `",`
			x.host.measured.ReleaseJSON = []byte(strings.Join(lines, "\n"))
			_, err := admission.Admit(t.Context(), x.deps(), x.request)
			wantCode(t, err, protocol.CodeDrift)
			x.wantUntouched()
		})
	}
}

func TestAdmit_AnswersARepeatedRequestWithItsBinding(t *testing.T) {
	x := newFixture(t).seed()
	first, err := admission.Admit(t.Context(), x.deps(), x.request)
	must(t, err)
	before := x.fenceBytes()
	second, err := admission.Admit(t.Context(), x.deps(), x.request)
	must(t, err)
	if first != second || !bytes.Equal(before, x.fenceBytes()) {
		t.Errorf("second binding %+v, want %+v without a write", second, first)
	}
	x.request.Nonce = digest("8")
	_, err = admission.Admit(t.Context(), x.deps(), x.request)
	wantCode(t, err, protocol.CodeOwned)
}

func TestAdmit_WaitsForTheBundleLockThenAnswersBusy(t *testing.T) {
	x := newFixture(t).seed()
	x.disk.Hold(bundleLock())
	_, err := admission.Admit(t.Context(), x.deps(), x.request)
	wantCode(t, err, protocol.CodeBusy)
	x.wantUntouched()
}

func TestAdmit_ChecksAgainInsideTheFenceWrite(t *testing.T) {
	for _, tc := range []struct {
		name   string
		code   protocol.ErrorCode
		change func(*fixture)
	}{
		{"pause", protocol.CodeStale, func(x *fixture) {
			x.state.Expectation.Revision++
			x.seed()
		}},
		{"host operation", protocol.CodeOwned, func(x *fixture) { x.seed(operationFields) }},
		{"aged evidence", protocol.CodeEvidenceUnavailable, func(x *fixture) { x.now = x.now.Add(91 * time.Second) }},
		{"expired request", protocol.CodeStale, func(x *fixture) { x.now = x.now.Add(24 * time.Hour) }},
		{"expired session", protocol.CodePrecondition, func(x *fixture) { x.now = x.now.Add(61 * time.Second) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t).seed()
			if tc.name == "expired session" {
				x.sessions.edit = func(a *protocol.Attendance) {
					a.CreatedAt = protocol.NewTime(x.now.Add(-9 * time.Minute))
					a.AdmitUntil = protocol.NewTime(x.now.Add(time.Minute))
				}
			}
			x.files.written = func(path string) {
				if strings.HasSuffix(path, "journal.json") {
					tc.change(x)
				}
			}
			_, err := admission.Admit(t.Context(), x.deps(), x.request)
			wantCode(t, err, tc.code)
			if !bytes.Equal(x.fenceBytes(), x.seeded) {
				t.Errorf("fence changed:\n%s", x.fenceBytes())
			}
		})
	}
}

func TestAdmit_DeletesOnlyJournalsWithoutAuthority(t *testing.T) {
	x := newFixture(t).seed()
	staged := x.own()
	x.state.Owner = nil
	staged.Binding.DeploymentID = "0000000a-0000-4000-8000-00000000000a"
	x.putJournal(staged)
	x.disk.Put(journalPath("0000000b-0000-4000-8000-00000000000b", "previous-release.json"), []byte("{}"), 0o600)
	finished := staged
	finished.Binding.DeploymentID = "0000000c-0000-4000-8000-00000000000c"
	finished.Phase = protocol.PhaseComplete
	x.putJournal(finished)
	claimed := staged
	claimed.Binding.DeploymentID = "0000000d-0000-4000-8000-00000000000d"
	claimed.Executor = &protocol.Executor{BootID: "0000000e-0000-4000-8000-00000000000e", InvocationID: "1"}
	x.putJournal(claimed)
	x.disk.Put(journalPath("0000000f-0000-4000-8000-00000000000f", "journal.json"), []byte("{"), 0o600)
	b, err := admission.Admit(t.Context(), x.deps(), x.request)
	must(t, err)
	ids, err := x.deps().Store.Journals(t.Context())
	must(t, err)
	want := []protocol.UUID{
		finished.Binding.DeploymentID, claimed.Binding.DeploymentID, "0000000f-0000-4000-8000-00000000000f", b.DeploymentID,
	}
	slices.Sort(want)
	slices.Sort(ids)
	if !slices.Equal(ids, want) {
		t.Errorf("journals = %v, want %v", ids, want)
	}
}

func TestAdmit_WaitsForEveryUnitToEnd(t *testing.T) {
	for _, tc := range []struct {
		name string
		unit protocol.QuiescenceUnit
		busy bool
	}{
		{"never started", protocol.QuiescenceUnit{ActiveState: "inactive"}, false},
		{"failed", protocol.QuiescenceUnit{ActiveState: "failed"}, false},
		{"running oneshot", protocol.QuiescenceUnit{ActiveState: "activating"}, true},
		{"cleaning up", protocol.QuiescenceUnit{ActiveState: "deactivating"}, true},
		{"queued", protocol.QuiescenceUnit{ActiveState: "inactive", Job: "start"}, true},
		{"unknown state", protocol.QuiescenceUnit{}, true},
	} {
		for _, name := range []string{deploy, reconcile, converge} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				x := newFixture(t).seed()
				x.host.units[name] = tc.unit
				_, err := admission.Admit(t.Context(), x.deps(), x.request)
				if !tc.busy {
					must(t, err)
					return
				}
				wantCode(t, err, protocol.CodeBusy)
				x.wantUntouched()
			})
		}
	}
}

func TestAdmit_NeedsAMonotonicReadingOfItsEvidence(t *testing.T) {
	x := newFixture(t).seed()
	x.now = time.Now()
	x.request = x.sshRequest()
	x.evidence.evidence = x.evidenceFor(x.request)
	x.evidence.evidence.OldestRead = x.evidence.evidence.OldestRead.Round(0)
	_, err := admission.Admit(t.Context(), x.deps(), x.request)
	wantCode(t, err, protocol.CodeEvidenceUnavailable)
	x.wantUntouched()
	x.evidence.evidence = x.evidenceFor(x.request)
	must(t, admitOnce(x))
}

func TestAdmit_AnswersBusyWhenTheFenceIsHeldDuringStaging(t *testing.T) {
	x := newFixture(t).seed()
	x.files.written = func(path string) {
		if strings.HasSuffix(path, "journal.json") {
			x.disk.Hold(fenceLock())
		}
	}
	_, err := admission.Admit(t.Context(), x.deps(), x.request)
	wantCode(t, err, protocol.CodeBusy)
	if !bytes.Equal(x.fenceBytes(), x.seeded) {
		t.Error("the fence changed")
	}
}

func TestAdmit_SucceedsWhenOnlyPublicStatusIsOld(t *testing.T) {
	x := newFixture(t).seed()
	x.files.written = func(path string) {
		if path == paths().Fence {
			x.disk.Chmod(filepath.Dir(paths().Status), 0o777)
		}
	}
	b, err := admission.Admit(t.Context(), x.deps(), x.request)
	must(t, err)
	if owner := x.fence().Delivery.Owner; owner == nil || *owner != b {
		t.Errorf("owner = %+v, want %+v", owner, b)
	}
}

func TestAdmit_NeedsAHost(t *testing.T) {
	x := newFixture(t).seed()
	d := x.deps()
	d.Host = nil
	_, err := admission.Admit(t.Context(), d, x.request)
	wantCode(t, err, protocol.CodePrecondition)
	x.wantUntouched()
}

func TestAdmit_RefusesEveryRequestWithoutAVerifier(t *testing.T) {
	x := newFixture(t).seed()
	d := x.deps()
	d.Evidence = admission.RefusingSource{}
	_, err := admission.Admit(t.Context(), d, x.request)
	wantCode(t, err, protocol.CodeEvidenceRefused)
	x.wantUntouched()
}

func TestAdmit_RecordsWhatReplacesTheDeniedImages(t *testing.T) {
	x := newFixture(t)
	i := x.state.Expectation.Installed
	rollback(x)
	x.request.Observer = protocol.Observer{Action: protocol.ObserverKeep, Image: i.Observer}
	x.rebind()
	x.policy.DeniedCommits = []protocol.SHA{i.Observer.SourceCommit, i.Release.SourceCommit}
	x.seed()
	b, err := admission.Admit(t.Context(), x.deps(), x.request)
	must(t, err)
	j, err := x.deps().Store.Journal(t.Context(), b.DeploymentID)
	must(t, err)
	want := protocol.ObserverState{
		Tag: "v0.9.8", SourceCommit: x.request.Release.SourceCommit, Digest: x.request.Images.Caddy.AMD64Digest,
	}
	if j.Target.Maintenance != want || j.Target.Observer != nil || j.Previous.Maintenance != i.Maintenance {
		t.Errorf("target = %+v", j.Target)
	}
}

func TestAdmit_RefusesBesideAJournalThatItCannotRead(t *testing.T) {
	x := newFixture(t).seed()
	staged := x.own()
	x.state.Owner = nil
	staged.Binding.DeploymentID = "0000000a-0000-4000-8000-00000000000a"
	x.putJournal(staged)
	x.files.stuck = filepath.Dir(journalPath(staged.Binding.DeploymentID, "journal.json"))
	wantCode(t, admitOnce(x), protocol.CodeInternal)
	if !bytes.Equal(x.fenceBytes(), x.seeded) {
		t.Error("the fence changed")
	}
}
