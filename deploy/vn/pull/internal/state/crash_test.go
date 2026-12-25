//go:build unix

package state_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

type scenario struct {
	setup   func(t *testing.T) *statetest.Disk
	run     func(s *state.Store) error
	observe func(s *state.Store) string
	file    string
	confirm func(s *state.Store) error
	status  bool
}

func TestEveryCallFailsOrCutsPower(t *testing.T) {
	for name, sc := range scenarios(t) {
		observe := func(disk *statetest.Disk) string {
			if name == "remove journal" {
				return journalWithRecords(disk)
			}
			if sc.file == "" {
				return sc.observe(open(disk, paths()))
			}
			raw, ok := disk.Get(sc.file)
			return fmt.Sprintf("%v %q", ok, raw)
		}
		t.Run(name, func(t *testing.T) {
			clean := sc.setup(t)
			old := observe(clean)
			clean.FailAt(0)
			must(t, sc.run(open(clean, paths())))
			calls := clean.Calls()
			updated := observe(clean)
			if old == updated {
				t.Fatalf("scenario changes nothing: %s", old)
			}
			check := func(t *testing.T, disk *statetest.Disk, done bool, what string) {
				t.Helper()
				for i, survivor := range disk.Crashes() {
					got := observe(survivor)
					if got != updated && (done || got != old) {
						t.Fatalf("%s, survivor %d (reported done: %v):\n got %s\n old %s\n new %s", what, i, done, got, old, updated)
					}
				}
			}
			check(t, clean, true, "after success")
			seen := map[string]bool{}
			var recoveries []*statetest.Disk
			for n := 1; n <= calls; n++ {
				for _, cut := range []bool{false, true} {
					what := fmt.Sprintf("call %d of %d, cut %v", n, calls, cut)
					disk := sc.setup(t)
					if cut {
						disk.CutAt(n)
					} else {
						disk.FailAt(n)
					}
					err := sc.run(open(disk, paths()))
					check(t, disk, err == nil || sc.status && errors.Is(err, state.ErrStatus), what)
					if cut {
						for _, survivor := range disk.Crashes() {
							if key := survivor.Snapshot(); !seen[key] {
								seen[key] = true
								recoveries = append(recoveries, survivor)
							}
						}
						disk.FailAt(0)
						if observe(disk) == updated {
							confirm := sc.confirm
							if confirm == nil {
								confirm = sc.run
							}
							must(t, confirm(open(disk, paths())))
							check(t, disk, true, what+", next process")
						}
						continue
					}
					disk.FailAt(0)
					got := observe(disk)
					if got != old && got != updated {
						t.Fatalf("%s: live state %s", what, got)
					}
					if err := sc.run(open(disk, paths())); err != nil {
						t.Fatalf("%s: repeat: %v", what, err)
					}
					check(t, disk, true, what+", repeated")
				}
			}
			again := map[string]bool{}
			for i, survivor := range recoveries {
				for m := 1; ; m++ {
					disk := survivor.Crashes()[0]
					disk.CutAt(m)
					err := sc.run(open(disk, paths()))
					check(t, disk, err == nil, fmt.Sprintf("recovery %d cut at call %d", i, m))
					for _, second := range disk.Crashes() {
						if key := second.Snapshot(); !again[key] {
							again[key] = true
							must(t, sc.run(open(second, paths())))
							check(t, second, true, fmt.Sprintf("after two cuts, recovery %d at %d", i, m))
						}
					}
					if disk.Calls() < m {
						break
					}
				}
			}
		})
	}
}

func scenarios(t *testing.T) map[string]scenario {
	t.Helper()
	d := deliveryState(t)
	j := example[protocol.Journal](t, "Journal")
	id := j.Binding.DeploymentID
	moved := j
	moved.Phase = protocol.PhasePrepared
	baseline := example[protocol.Baseline](t, "Baseline")

	enrolled := func(t *testing.T) *statetest.Disk { return newDisk(t, &d) }
	journaled := func(t *testing.T) *statetest.Disk {
		disk := newDisk(t, &d)
		s := open(disk, paths())
		must(t, inDelivery(s, func(ctx context.Context) error {
			must(t, s.PutPrivate(ctx, id, "previous-release.json", []byte("old")))
			return s.PutJournal(ctx, j)
		}))
		return disk
	}
	journal := func(s *state.Store) string {
		got, err := s.Journal(context.Background(), id)
		if err != nil {
			return describe(err)
		}
		return string(got.Phase)
	}
	fence := func(s *state.Store) string {
		got, err := s.Fence(context.Background())
		if err != nil {
			return "error " + err.Error()
		}
		if got.Delivery == nil {
			return fmt.Sprintf("none %v", got.DeliveryErr)
		}
		return fmt.Sprintf("%d %+v", got.Delivery.Expectation.Revision, got.Operation)
	}
	write := func(fn func(ctx context.Context, s *state.Store) error) func(*state.Store) error {
		return func(s *state.Store) error {
			return inDelivery(s, func(ctx context.Context) error { return fn(ctx, s) })
		}
	}
	own := func(s *state.Store) error {
		return s.UpdateFence(context.Background(), func(f *state.Fence) error {
			f.Delivery.Expectation.Revision = d.Expectation.Revision + 1
			f.Operation = &state.Operation{ID: "token", Kind: "deploy"}
			return nil
		})
	}

	noChange := func(s *state.Store) error {
		return s.UpdateFence(context.Background(), func(*state.Fence) error { return nil })
	}
	rewriteJournal := write(func(ctx context.Context, s *state.Store) error {
		got, err := s.Journal(ctx, id)
		if err != nil {
			return err
		}
		return s.PutJournal(ctx, got)
	})
	putPrivate := write(func(ctx context.Context, s *state.Store) error {
		return s.PutPrivate(ctx, id, "previous-release.json", []byte("newer"))
	})
	putBaseline := write(func(ctx context.Context, s *state.Store) error {
		return s.PutBaseline(ctx, epoch, 9, baseline)
	})
	remove := write(func(ctx context.Context, s *state.Store) error { return s.RemoveJournal(ctx, id) })

	return map[string]scenario{
		"fence": {enrolled, own, fence, "", noChange, true},
		"new journal": {enrolled, write(func(ctx context.Context, s *state.Store) error {
			return s.PutJournal(ctx, j)
		}), journal, "", rewriteJournal, true},
		"next journal": {journaled, write(func(ctx context.Context, s *state.Store) error {
			return s.PutJournal(ctx, moved)
		}), journal, "", rewriteJournal, true},
		"private file": {journaled, write(func(ctx context.Context, s *state.Store) error {
			return s.PutPrivate(ctx, id, "previous-release.json", []byte("newer"))
		}), nil, filepath.Join(paths().Data, "deployments", string(id), "previous-release.json"), putPrivate, false},
		"baseline": {enrolled, write(func(ctx context.Context, s *state.Store) error {
			return s.PutBaseline(ctx, epoch, 9, baseline)
		}), func(s *state.Store) string {
			got, err := s.Baseline(context.Background(), epoch, 9)
			if err != nil {
				return describe(err)
			}
			return fmt.Sprint(len(got.Files))
		}, "", putBaseline, false},
		"remove journal": {journaled, write(func(ctx context.Context, s *state.Store) error {
			return s.RemoveJournal(ctx, id)
		}), nil, "", remove, false},
		"status": {journaled, func(s *state.Store) error {
			state.SetView(s, func(d protocol.DeliveryState, j *protocol.Journal, _ protocol.Time) (protocol.Status, error) {
				return fakeView(d, j, "2027-01-01T00:00:00Z")
			})
			return s.WriteStatus(context.Background())
		}, nil, paths().Status, nil, false},
	}
}

func describe(err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return "absent"
	}
	return "error " + err.Error()
}

func journalWithRecords(disk *statetest.Disk) string {
	dir := filepath.Join(paths().Data, "deployments", "00000002-0000-4000-8000-000000000002")
	if _, ok := disk.Get(filepath.Join(dir, "journal.json")); !ok {
		return "absent"
	}
	record, ok := disk.Get(filepath.Join(dir, "previous-release.json"))
	return fmt.Sprintf("journal with record %v %q", ok, record)
}
