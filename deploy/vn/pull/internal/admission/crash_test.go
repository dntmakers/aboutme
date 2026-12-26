package admission_test

import (
	"bytes"
	"context"
	"fmt"
	"math/rand/v2"
	"sync/atomic"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

func (x *fixture) reboot(disk *statetest.Disk) *fixture {
	x.t.Helper()
	next := newFixture(x.t)
	next.disk, next.files.Files = disk, disk
	next.state, next.request, next.seeded = x.state, x.request, x.seeded
	return next
}

func countCalls(t *testing.T, prepare func(*fixture), run func(*fixture) error) int {
	t.Helper()
	x := newFixture(t)
	prepare(x)
	x.disk.CutAt(0)
	must(t, run(x))
	return x.disk.Calls()
}

func eachInterruption(t *testing.T, prepare func(*fixture), run func(*fixture) error, done func(*fixture) bool, check func(*testing.T, *fixture)) {
	t.Helper()
	calls := countCalls(t, prepare, run)
	t.Run("interrupted", func(t *testing.T) {
		for n := 1; n <= calls; n++ {
			t.Run(fmt.Sprintf("power cut at call %d", n), func(t *testing.T) {
				t.Parallel()
				x := newFixture(t)
				prepare(x)
				x.disk.CutAt(n)
				succeeded := run(x) == nil
				for _, disk := range sample(x.disk.Crashes(), uint64(n), 12) {
					after := x.reboot(disk)
					if succeeded && !done(after) {
						t.Fatal("a power cut lost a reported result")
					}
					check(t, after)
				}
			})
			t.Run(fmt.Sprintf("failure at call %d", n), func(t *testing.T) {
				t.Parallel()
				x := newFixture(t)
				prepare(x)
				x.disk.FailAt(n)
				if err := run(x); err != nil {
					x.disk.FailAt(0)
					check(t, x)
				}
			})
		}
	})
}

func sample(disks []*statetest.Disk, seed uint64, most int) []*statetest.Disk {
	if len(disks) <= most {
		return disks
	}
	picked := []*statetest.Disk{disks[0], disks[len(disks)-1]}
	for _, i := range rand.New(rand.NewPCG(seed, 1)).Perm(len(disks))[:most-2] {
		picked = append(picked, disks[i])
	}
	return picked
}

func admitted(x *fixture) bool { return x.fence().Delivery.Owner != nil }

func admitOnce(x *fixture) error {
	_, err := admission.Admit(x.t.Context(), x.deps(), x.request)
	return err
}

func TestAdmit_SurvivesAPowerCutAtEveryWrite(t *testing.T) {
	var unowned, owned atomic.Int64
	eachInterruption(t, func(x *fixture) { x.seed() }, admitOnce, admitted, func(t *testing.T, x *fixture) {
		t.Helper()
		f := x.fence()
		if f.Delivery.Owner == nil {
			unowned.Add(1)
			if !bytes.Equal(x.fenceBytes(), x.seeded) {
				t.Fatalf("no owner, but the fence changed:\n%s", x.fenceBytes())
			}
			must(t, admitOnce(x))
			f = x.fence()
		} else {
			owned.Add(1)
		}
		token, err := protocol.Token(*f.Delivery.Owner)
		must(t, err)
		if f.Operation == nil || f.Operation.ID != token || f.Delivery.Expectation.Generation != uint64(x.request.Generation) {
			t.Fatalf("partial admission: %+v, %+v", f.Operation, f.Delivery)
		}
		store := x.deps().Store
		j, err := store.Journal(t.Context(), f.Delivery.Owner.DeploymentID)
		must(t, err)
		if j.Binding != *f.Delivery.Owner || j.Phase != protocol.PhaseAdmitted {
			t.Fatalf("journal = %+v", j)
		}
		if raw, ok := x.disk.Get(journalPath(j.Binding.DeploymentID, "previous-release.json")); !ok || !bytes.Equal(raw, x.host.measured.ReleaseJSON) {
			t.Fatal("previous release is missing beside an owned journal")
		}
		ids, err := store.Journals(t.Context())
		must(t, err)
		if len(ids) != 1 {
			t.Fatalf("journals = %v, want only the owner's", ids)
		}
	})
	if unowned.Load() == 0 || owned.Load() == 0 {
		t.Errorf("saw %d unowned and %d owned states, want both", unowned.Load(), owned.Load())
	}
}

func TestAnswers_SurviveAPowerCut(t *testing.T) {
	for name, tc := range map[string]struct {
		run  func(*fixture) error
		done func(*fixture) bool
	}{
		"admit": {admitOnce, admitted},
		"unenroll": {
			func(x *fixture) error {
				return admission.Unenroll(x.t.Context(), x.deps(), x.state.Expectation.Epoch)
			},
			func(x *fixture) bool { return x.fence().Delivery == nil },
		},
	} {
		t.Run(name, func(t *testing.T) {
			prepare := func(x *fixture) { x.seed() }
			for n := 1; n <= countCalls(t, prepare, tc.run); n++ {
				x := newFixture(t).seed()
				x.disk.FailAt(n)
				if tc.run(x) != nil {
					x.disk.FailAt(0)
					must(t, tc.run(x))
				}
				for _, disk := range sample(x.disk.Crashes(), uint64(n), 12) {
					if !tc.done(x.reboot(disk)) {
						t.Fatalf("call %d: a power cut lost a reported result", n)
					}
				}
			}
		})
	}
}

func TestAnswers_ReportOnlyWhatAPowerCutKeeps(t *testing.T) {
	bit := func(run func(context.Context, admission.Deps) (bool, error)) func(*fixture) string {
		return func(x *fixture) string {
			enrolled, err := run(x.t.Context(), x.deps())
			return fmt.Sprint(enrolled, err)
		}
	}
	answers := map[string]func(*fixture) string{
		"hold":           bit(admission.Hold),
		"refresh status": bit(admission.RefreshStatus),
		"status": func(x *fixture) string {
			line, exit := admission.Handle(x.t.Context(), x.deps(), encode(x.t, protocol.AdminCommand{Verb: protocol.VerbStatus}))
			return fmt.Sprint(exit, string(line))
		},
	}
	journal := func(phase protocol.Phase, cleanup protocol.Cleanup) func(*fixture) protocol.Journal {
		return func(x *fixture) protocol.Journal {
			j := x.own()
			j.Phase, j.Outcome, j.Cleanup = phase, protocol.OutcomeFailed, cleanup
			return j
		}
	}
	for write, tc := range map[string]struct {
		prepare func(*fixture)
		run     func(*fixture) error
	}{
		"unenroll": {func(x *fixture) { x.seed() }, func(x *fixture) error {
			return admission.Unenroll(x.t.Context(), x.deps(), x.state.Expectation.Epoch)
		}},
		"admit": {func(x *fixture) { x.seed() }, admitOnce},
		"journal": {func(x *fixture) {
			x.putJournal(journal(protocol.PhaseFailed, protocol.CleanupRunning)(x))
			x.seed(x.ownerOperation("deploy"))
		}, func(x *fixture) error {
			store := x.deps().Store
			return store.WithDelivery(x.t.Context(), func(ctx context.Context) error {
				return store.PutJournal(ctx, journal(protocol.PhaseFailed, protocol.CleanupDone)(x))
			})
		}},
	} {
		for command, answer := range answers {
			t.Run(command+" after "+write, func(t *testing.T) {
				t.Parallel()
				for n := 1; n <= countCalls(t, tc.prepare, tc.run); n++ {
					x := newFixture(t)
					tc.prepare(x)
					x.disk.FailAt(n)
					if err := tc.run(x); err != nil {
						x.disk.FailAt(0)
					}
					told := answer(x)
					for _, disk := range sample(x.disk.Crashes(), uint64(n), 3) {
						if kept := answer(x.reboot(disk)); kept != told {
							t.Fatalf("call %d: answered %s, but after a power cut %s", n, told, kept)
						}
					}
				}
			})
		}
	}
}

func TestAdmit_StagedJournalHasNoAuthorityAfterAReload(t *testing.T) {
	x := newFixture(t).seed()
	x.files.written = func(path string) {
		if path != paths().Status {
			return
		}
		x.disk.CutAt(1)
	}
	if err := admitOnce(x); err == nil {
		t.Fatal("admitted without power")
	}
	for _, disk := range x.disk.Crashes() {
		after := x.reboot(disk)
		ids, err := after.deps().Store.Journals(t.Context())
		must(t, err)
		if f := after.fence(); len(ids) != 1 || f.Delivery.Owner != nil || f.Operation != nil {
			t.Fatalf("journals %v, fence %+v", ids, f)
		}
		orphan := ids[0]
		after.random = bytes.NewReader(bytes.Repeat([]byte{7}, 16))
		must(t, admitOnce(after))
		if _, err := after.deps().Store.Journal(t.Context(), orphan); err == nil {
			t.Error("the staged journal survived the next admission")
		}
	}
}

func TestEnroll_SurvivesAPowerCutAtEveryWrite(t *testing.T) {
	eachInterruption(t, func(x *fixture) { x.putFence() }, func(x *fixture) error {
		c := candidate(x)
		_, err := admission.Enroll(x.t.Context(), x.deps(), c, hashOf(x.t, c), "")
		return err
	}, func(x *fixture) bool { return x.fence().Delivery != nil }, func(t *testing.T, x *fixture) {
		t.Helper()
		if x.fence().Delivery == nil {
			c := candidate(x)
			_, err := admission.Enroll(t.Context(), x.deps(), c, hashOf(t, c), "")
			must(t, err)
		}
		e := x.fence().Delivery.Expectation
		if _, err := x.deps().Store.Baseline(t.Context(), e.Epoch, e.Installed.ConfigRevision); err != nil || !e.Paused {
			t.Fatalf("enrolled %+v with baseline error %v", e, err)
		}
	})
}

func TestConfigFinish_SurvivesAPowerCutAtEveryWrite(t *testing.T) {
	command := func(x *fixture) protocol.AdminCommand {
		return protocol.AdminCommand{
			Verb: protocol.VerbConfigFinish, Epoch: x.state.Expectation.Epoch, Revision: x.state.Expectation.Revision,
			ChangeID: openChange().ChangeID,
		}
	}
	finish := func(x *fixture) error {
		if reply, exit := x.admin(command(x)); exit != 0 {
			return admission.ErrRefused
		} else if !reply.OK {
			x.t.Fatal("refusal with exit 0")
		}
		return nil
	}
	eachInterruption(t, func(x *fixture) {
		x.state.ConfigChange = openChange()
		x.host.inputs.Files[0].Fingerprint = digest("7")
		x.seed()
	}, finish, func(x *fixture) bool { return x.fence().Delivery.ConfigChange == nil }, func(t *testing.T, x *fixture) {
		t.Helper()
		x.host.inputs.Files[0].Fingerprint = digest("7")
		if x.fence().Delivery.ConfigChange != nil {
			must(t, finish(x))
		}
		e := x.fence().Delivery.Expectation
		b, err := x.deps().Store.Baseline(t.Context(), e.Epoch, e.Installed.ConfigRevision)
		must(t, err)
		if e.Installed.ConfigRevision != 4 || b.Files[0].Fingerprint != digest("7") {
			t.Fatalf("revision %d selects %+v", e.Installed.ConfigRevision, b)
		}
	})
}
