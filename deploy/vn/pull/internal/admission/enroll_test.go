package admission_test

import (
	"bytes"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func candidate(x *fixture) protocol.Candidate {
	x.t.Helper()
	return example[protocol.Candidate](x.t, "Candidate")
}

func (x *fixture) enroll(c protocol.Candidate, replace string) (protocol.Expectation, error) {
	x.t.Helper()
	return admission.Enroll(x.t.Context(), x.deps(), c, hashOf(x.t, c), replace)
}

func TestEnroll_WritesAPausedEnrollment(t *testing.T) {
	for _, tc := range []struct {
		name            string
		applied, synced bool
		revision        uint64
	}{
		{"applied configuration", true, true, 0},
		{"stopped or outdated units", false, true, 1},
		{"unsynchronized clock", true, false, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			x.putFence()
			x.host.measured.Applied, x.host.measured.ClockSynced = tc.applied, tc.synced
			e, err := x.enroll(candidate(x), "")
			must(t, err)
			i := e.Installed
			if !e.Paused || e.Generation != 0 || e.Epoch.Validate() != nil || i.ConfigRevision != tc.revision || i.AppliedConfigRevision != 0 {
				t.Errorf("expectation = %+v", e)
			}
			f := x.fence()
			if hashOf(t, f.Delivery.Expectation) != hashOf(t, e) || f.Delivery.Owner != nil || f.Delivery.ConfigChange != nil {
				t.Errorf("delivery = %+v", f.Delivery)
			}
			baseline, err := x.deps().Store.Baseline(t.Context(), e.Epoch, tc.revision)
			must(t, err)
			if hashOf(t, baseline) != hashOf(t, x.host.inputs) {
				t.Errorf("baseline = %+v", baseline)
			}
			x.wantLocks("bundle", "delivery", "fence")
			x.wantOrder("lock bundle", "lock delivery", "enable aboutme-deploy-reconcile.service true", "lock fence", "write fence.json")
		})
	}
}

func TestEnroll_TakesBoundFieldsFromTheCandidate(t *testing.T) {
	x := newFixture(t)
	x.putFence()
	c := candidate(x)
	commit := protocol.SHA(strings.Repeat("a", 40))
	c.Release.TagObject, c.Release.SourceCommit, c.Release.ReleaseID = commit, commit, 999
	c.Maintenance.SourceCommit, c.BundleCommit = commit, commit
	c.Observer.Tag, c.Observer.SourceCommit = "v0.9.7", commit
	e, err := x.enroll(c, "")
	must(t, err)
	i := e.Installed
	if i.Release != c.Release || i.Maintenance != c.Maintenance || *i.Observer != *c.Observer || i.BundleCommit != commit {
		t.Errorf("installed = %+v", i)
	}
}

func TestEnroll_RefusesEachFieldTheHostMeasuresDifferently(t *testing.T) {
	other := digest("9")
	for name, change := range map[string]func(*protocol.Candidate){
		"release tag":        func(c *protocol.Candidate) { c.Release.Tag = "v0.9.8" },
		"server":             func(c *protocol.Candidate) { c.Server = other },
		"web":                func(c *protocol.Candidate) { c.Web = other },
		"caddy":              func(c *protocol.Candidate) { c.Caddy = other },
		"maintenance tag":    func(c *protocol.Candidate) { c.Maintenance.Tag = "v0.9.8" },
		"maintenance digest": func(c *protocol.Candidate) { c.Maintenance.Digest = other },
		"observer digest":    func(c *protocol.Candidate) { c.Observer.Digest = other },
		"observer absent":    func(c *protocol.Candidate) { c.Observer = nil },
		"bundle":             func(c *protocol.Candidate) { c.BundleHash = other },
		"policy":             func(c *protocol.Candidate) { c.PolicyHash = other },
		"toolchain":          func(c *protocol.Candidate) { c.ToolchainHash = other },
		"minimum tag":        func(c *protocol.Candidate) { c.MinimumTag = "v0.9.7" },
	} {
		t.Run(name, func(t *testing.T) {
			x := newFixture(t)
			x.putFence()
			c := candidate(x)
			change(&c)
			_, err := x.enroll(c, "")
			wantCode(t, err, protocol.CodeDrift)
			x.wantUntouched()
		})
	}
	t.Run("minimum tag differs from the fence", func(t *testing.T) {
		x := newFixture(t)
		x.putFence()
		c := candidate(x)
		c.MinimumTag, x.host.measured.Candidate.MinimumTag = "v0.9.7", "v0.9.7"
		_, err := x.enroll(c, "")
		wantCode(t, err, protocol.CodeDrift)
		x.wantUntouched()
	})
}

func TestEnroll_RefusesUnconfirmedInput(t *testing.T) {
	x := newFixture(t)
	x.putFence()
	c := candidate(x)
	confirmed := hashOf(t, c)
	changed := c
	changed.BundleCommit = c.Release.TagObject
	for name, try := range map[string]func() error{
		"another candidate": func() error {
			_, err := admission.Enroll(t.Context(), x.deps(), changed, confirmed, "")
			return err
		},
		"empty hash": func() error {
			_, err := admission.Enroll(t.Context(), x.deps(), c, "", "")
			return err
		},
		"invalid candidate": func() error {
			_, err := admission.Enroll(t.Context(), x.deps(), protocol.Candidate{}, confirmed, "")
			return err
		},
		"malformed epoch": func() error {
			_, err := admission.Enroll(t.Context(), x.deps(), c, confirmed, "current")
			return err
		},
	} {
		wantCode(t, try(), protocol.CodeInvalidRequest)
		if x.wantUntouched(); len(*x.trace) != 0 {
			t.Errorf("%s: trace %v", name, *x.trace)
		}
	}
}

func TestEnroll_ChecksItsPreconditions(t *testing.T) {
	epoch := string(example[protocol.DeliveryState](t, "DeliveryState").Expectation.Epoch)
	unenrolled := func(x *fixture) { x.putFence() }
	settled := func(x *fixture) { x.seed() }
	broken := func(x *fixture) { x.own(); x.seed(x.ownerOperation("deploy")) }
	unreadable := func(x *fixture) { x.putFence(`"delivery": 7`) }
	for _, tc := range []struct {
		name, replace string
		code          protocol.ErrorCode
		prepare       func(*fixture)
		host          func(*fakeHost)
	}{
		{"already enrolled", "", protocol.CodePrecondition, settled, nil},
		{"unreadable delivery without replacement", "", protocol.CodeUnsafeState, unreadable, nil},
		{"unreadable delivery named by epoch", epoch, protocol.CodeUnsafeState, unreadable, nil},
		{"readable delivery called unreadable", admission.Unreadable, protocol.CodePrecondition, settled, nil},
		{"nothing to call unreadable", admission.Unreadable, protocol.CodePrecondition, unenrolled, nil},
		{"nothing to replace", epoch, protocol.CodeNotEnrolled, unenrolled, nil},
		{"another epoch", "00000009-0000-4000-8000-000000000009", protocol.CodeStale, settled, nil},
		{"another epoch, broken journal", "00000009-0000-4000-8000-000000000009", protocol.CodeStale, broken, nil},
		{"host operation", "", protocol.CodeOwned, func(x *fixture) { x.putFence(operationFields) }, nil},
		{"replacement during a host operation", epoch, protocol.CodeOwned, func(x *fixture) { x.seed(operationFields) }, nil},
		{"open configuration change", epoch, protocol.CodeConfigOpen, func(x *fixture) { x.state.ConfigChange = openChange(); x.seed() }, nil},
		{"owner with a usable journal", epoch, protocol.CodeOwned, func(x *fixture) { x.putJournal(x.own()); x.seed(x.ownerOperation("deploy")) }, nil},
		{"marker", "", protocol.CodePrecondition, unenrolled, func(h *fakeHost) { h.marker = true }},
		{"marker on replacement", epoch, protocol.CodePrecondition, settled, func(h *fakeHost) { h.marker = true }},
		{"active deploy unit", "", protocol.CodeBusy, unenrolled, func(h *fakeHost) { h.active[deploy] = true }},
		{"active converge unit, broken journal", epoch, protocol.CodeBusy, broken, func(h *fakeHost) { h.active[converge] = true }},
		{"active deploy unit, unreadable delivery", admission.Unreadable, protocol.CodeBusy, unreadable, func(h *fakeHost) { h.active[deploy] = true }},
		{"migrator session", "", protocol.CodeBusy, unenrolled, func(h *fakeHost) { h.measured.Quiet = false }},
		{"migrator session, broken journal", epoch, protocol.CodeBusy, broken, func(h *fakeHost) { h.measured.Quiet = false }},
		{"serving differs from its record", "", protocol.CodeDrift, unenrolled, func(h *fakeHost) { h.measured.Consistent = false }},
		{"serving differs, unreadable delivery", admission.Unreadable, protocol.CodeDrift, unreadable, func(h *fakeHost) { h.measured.Consistent = false }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			tc.prepare(x)
			if tc.host != nil {
				tc.host(x.host)
			}
			_, err := x.enroll(candidate(x), tc.replace)
			wantCode(t, err, tc.code)
			x.wantUntouched()
		})
	}
	t.Run("unmounted data", func(t *testing.T) {
		x := newFixture(t)
		x.putFence()
		x.disk.Unmount(paths().Data)
		_, err := x.enroll(candidate(x), "")
		wantCode(t, err, protocol.CodeUnsafeState)
		x.disk.Mount(paths().Data)
		x.wantUntouched()
	})
}

func TestEnroll_ReplacesAnIdleEnrollment(t *testing.T) {
	x := newFixture(t).seed()
	old := x.state.Expectation.Epoch
	e, err := x.enroll(candidate(x), string(old))
	must(t, err)
	if e.Epoch == old || !e.Paused || e.Generation != 0 {
		t.Errorf("expectation = %+v", e)
	}
	if enabled, ok := x.host.enabled[timer]; !ok || enabled {
		t.Error("the replacement left the timer enabled")
	}
	x.wantLocks("bundle", "delivery", "fence")
}

func TestEnroll_ReplacesABrokenStateAndKeepsHostOperations(t *testing.T) {
	epoch := string(example[protocol.DeliveryState](t, "DeliveryState").Expectation.Epoch)
	deployment := strings.Replace(operationFields, "account_delete", "rollback", 1)
	for _, tc := range []struct {
		name, replace string
		prepare       func(*fixture)
		kept          string
	}{
		{"missing journal", epoch, func(x *fixture) { x.own(); x.seed(x.ownerOperation("deploy")) }, ""},
		{"corrupt journal", epoch, func(x *fixture) {
			j := x.own()
			x.disk.Put(journalPath(j.Binding.DeploymentID, "journal.json"), []byte("{"), 0o600)
			x.seed(x.ownerOperation("deploy"))
		}, ""},
		{"linked journal", epoch, func(x *fixture) {
			j := x.own()
			x.disk.Put(journalPath(j.Binding.DeploymentID, "note"), nil, 0o600)
			x.disk.Symlink(journalPath(j.Binding.DeploymentID, "journal.json"))
			x.seed(x.ownerOperation("deploy"))
		}, ""},
		{"journal of another request", epoch, func(x *fixture) {
			j := x.own()
			j.Request.Nonce = digest("7")
			j.Binding.RequestHash = hashOf(x.t, j.Request)
			x.putJournal(j)
			x.seed(x.ownerOperation("deploy"))
		}, ""},
		{"missing journal during a repair change", epoch, func(x *fixture) {
			x.own()
			x.state.ConfigChange = openChange()
			x.state.ConfigChange.RecoveryBinding = x.state.Owner
			x.seed(x.ownerOperation("deploy"))
		}, ""},
		{"missing journal, fence held by a host operation", epoch, func(x *fixture) { x.own(); x.seed(operationFields) }, operationFields},
		{"unreadable delivery, deployment", admission.Unreadable, func(x *fixture) { x.putFence(deployment, `"delivery": {"schema":2}`) }, ""},
		{"unreadable delivery, host operation", admission.Unreadable, func(x *fixture) { x.putFence(operationFields, `"delivery": null`) }, operationFields},
		{"unreadable delivery, marker", admission.Unreadable, func(x *fixture) {
			x.host.marker = true
			x.putFence(operationFields, `"delivery": []`)
		}, operationFields},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			tc.prepare(x)
			e, err := x.enroll(candidate(x), tc.replace)
			must(t, err)
			f := x.fence()
			if f.Delivery.Expectation.Epoch != e.Epoch || string(e.Epoch) == epoch || f.Delivery.Owner != nil || f.Delivery.ConfigChange != nil {
				t.Errorf("delivery = %+v", f.Delivery)
			}
			raw := x.fenceBytes()
			if tc.kept == "" {
				if f.Operation != nil || bytes.Contains(raw, []byte("operation_id")) {
					t.Errorf("operation survived: %+v", f.Operation)
				}
				return
			}
			before, after := operationMembers(x.seeded), operationMembers(raw)
			if len(before) != 5 || strings.Join(before, "|") != strings.Join(after, "|") {
				t.Errorf("operation fields = %v, want %v", after, before)
			}
		})
	}
}

func operationMembers(fence []byte) []string {
	var out []string
	for _, part := range strings.FieldsFunc(string(fence), func(r rune) bool { return r == ',' || r == '\n' }) {
		if part = strings.TrimSpace(part); strings.HasPrefix(part, `"operation_`) {
			out = append(out, part)
		}
	}
	return out
}

func TestEnroll_RefusesAFenceThatChangedMeanwhile(t *testing.T) {
	x := newFixture(t)
	x.putFence()
	x.host.onMeasure = func() { x.putFence(operationFields) }
	_, err := x.enroll(candidate(x), "")
	wantCode(t, err, protocol.CodeStale)
	if !bytes.Equal(x.fenceBytes(), x.seeded) {
		t.Error("the fence changed")
	}
}

func TestEnroll_RefusesAnotherClaim(t *testing.T) {
	for name, change := range map[string]func(*fixture){
		"raised floor": func(x *fixture) {
			x.disk.Put(paths().Fence, bytes.Replace(bytes.Replace(x.seeded,
				[]byte(`"minimum_release": 9008`), []byte(`"minimum_release": 9009`), 1),
				[]byte(`"minimum_tag": "v0.9.8"`), []byte(`"minimum_tag": "v0.9.9"`), 1), 0o644)
		},
		"another epoch": func(x *fixture) {
			x.state.Expectation.Epoch = "00000009-0000-4000-8000-000000000009"
			x.seed(x.ownerOperation("deploy"))
		},
		"another owner": func(x *fixture) {
			x.state.Owner = put(*x.state.Owner)
			x.state.Owner.DeploymentID = "0000000a-0000-4000-8000-00000000000a"
			x.seed(operationOf(x))
		},
		"no owner": func(x *fixture) {
			operation := operationOf(x)
			x.state.Owner = nil
			x.seed(operation)
		},
	} {
		t.Run(name, func(t *testing.T) {
			x := newFixture(t)
			x.own()
			x.seed(x.ownerOperation("deploy"))
			epoch := x.state.Expectation.Epoch
			x.first = x.ownerOperation("deploy")
			var changed []byte
			x.host.onMeasure = func() { change(x); changed = x.fenceBytes() }
			_, err := x.enroll(candidate(x), string(epoch))
			if code := admission.Code(err); err == nil || code != protocol.CodeStale && code != protocol.CodeUnsafeState {
				t.Fatalf("error = %v", err)
			}
			if !bytes.Equal(x.fenceBytes(), changed) {
				t.Error("the fence changed")
			}
		})
	}
}

func operationOf(x *fixture) string { return x.first }

func TestEnroll_KeepsTheOldStateWhenAUnitCannotChange(t *testing.T) {
	x := newFixture(t).seed()
	x.host.failEnable[timer] = true
	_, err := x.enroll(candidate(x), string(x.state.Expectation.Epoch))
	wantCode(t, err, protocol.CodeInternal)
	if !bytes.Equal(x.fenceBytes(), x.seeded) {
		t.Error("the fence changed")
	}
}

func TestUnenroll_RemovesDeliveryThenDisablesItsUnits(t *testing.T) {
	x := newFixture(t).seed()
	must(t, admission.Unenroll(t.Context(), x.deps(), x.state.Expectation.Epoch))
	if f := x.fence(); f.Delivery != nil || f.DeliveryErr != nil || bytes.Contains(x.fenceBytes(), []byte("delivery")) {
		t.Errorf("fence = %s", x.fenceBytes())
	}
	if !bytes.Contains(x.fenceBytes(), []byte(`{"version":1,  "state":"adopted"}`)) {
		t.Error("another fence field changed")
	}
	x.wantLocks("bundle", "delivery", "fence")
	x.wantOrder("write fence.json", "enable aboutme-pull.timer false", "enable aboutme-deploy-reconcile.service false", "unlock bundle")
}

func TestUnenroll_FinishesAnInterruptedRemoval(t *testing.T) {
	x := newFixture(t).seed()
	x.host.failEnable[reconcile] = true
	epoch := x.state.Expectation.Epoch
	wantCode(t, admission.Unenroll(t.Context(), x.deps(), epoch), protocol.CodeInternal)
	x.host.failEnable[reconcile] = false
	must(t, admission.Unenroll(t.Context(), x.deps(), epoch))
	if enabled, ok := x.host.enabled[reconcile]; !ok || enabled {
		t.Error("the reconcile unit stayed enabled")
	}
}

func TestUnenroll_ChecksItsPreconditions(t *testing.T) {
	for _, tc := range []struct {
		name    string
		code    protocol.ErrorCode
		prepare func(*fixture)
	}{
		{"polling", protocol.CodeNotPaused, func(x *fixture) { x.state.Expectation.Paused = false; x.seed() }},
		{"another epoch", protocol.CodeStale, func(x *fixture) {
			x.state.Expectation.Epoch = "00000009-0000-4000-8000-000000000009"
			x.seed()
		}},
		{"unreadable delivery", protocol.CodeUnsafeState, func(x *fixture) { x.putFence(`"delivery": 1`) }},
		{"delivery owner", protocol.CodeOwned, func(x *fixture) { x.putJournal(x.own()); x.seed(x.ownerOperation("deploy")) }},
		{"open configuration change", protocol.CodeConfigOpen, func(x *fixture) { x.state.ConfigChange = openChange(); x.seed() }},
		{"host operation", protocol.CodeOwned, func(x *fixture) { x.seed(operationFields) }},
		{"marker", protocol.CodePrecondition, func(x *fixture) { x.host.marker = true; x.seed() }},
		{"active reconcile unit", protocol.CodeBusy, func(x *fixture) { x.host.active[reconcile] = true; x.seed() }},
		{"active deploy unit", protocol.CodeBusy, func(x *fixture) { x.host.active[deploy] = true; x.seed() }},
		{"active converge unit", protocol.CodeBusy, func(x *fixture) { x.host.active[converge] = true; x.seed() }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x := newFixture(t)
			epoch := x.state.Expectation.Epoch
			tc.prepare(x)
			wantCode(t, admission.Unenroll(t.Context(), x.deps(), epoch), tc.code)
			x.wantUntouched()
		})
	}
	x := newFixture(t).seed()
	wantCode(t, admission.Unenroll(t.Context(), x.deps(), "now"), protocol.CodeInvalidRequest)
}
