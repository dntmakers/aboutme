//go:build unix

package state_test

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

func TestFenceKeepsUnknownFields(t *testing.T) {
	disk := newDisk(t, nil)
	unknown := `{
    "version": 1,
    "n": 1.50e2,
    "s": "\u0041 <&>"
  }`
	disk.Put(paths().Fence, []byte(`{"z": 9007199254740993, `+floorFields+`, "notice_authority": `+unknown+
		`, "operation_id": "abc", "operation_kind": "cutover", "operation_tag": null}`), 0o644)
	s := open(disk, paths())
	fence, err := s.Fence(t.Context())
	must(t, err)
	if fence.MinimumTag != "v0.9.8" || fence.Operation == nil || fence.Operation.ID != "abc" || fence.Delivery != nil {
		t.Fatalf("fence = %+v", fence)
	}
	d := deliveryState(t)
	must(t, s.UpdateFence(t.Context(), func(f *state.Fence) error {
		*f = state.Fence{MinimumTag: f.MinimumTag, Delivery: &d, Operation: &state.Operation{ID: "new", Kind: "deploy"}}
		return nil
	}))
	raw, _ := disk.Get(paths().Fence)
	for _, want := range []string{`"z": 9007199254740993`, `"notice_authority": ` + unknown, `"operation_id": "new"`, `"delivery": {`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("fence lost %s:\n%s", want, raw)
		}
	}
	if strings.Contains(string(raw), "operation_tag") {
		t.Errorf("empty operation field kept:\n%s", raw)
	}
}

func TestFenceDecodesDeliveryReformattedByShell(t *testing.T) {
	d := deliveryState(t)
	spaced := strings.ReplaceAll(string(encode(t, d)), ",\"", ",\n      \"")
	disk := newDisk(t, nil)
	disk.Put(paths().Fence, []byte("{"+floorFields+`, "delivery": `+spaced+"}"), 0o644)
	fence, err := open(disk, paths()).Fence(t.Context())
	must(t, err)
	if fence.DeliveryErr != nil || fence.Delivery == nil || fence.Delivery.Expectation.Epoch != epoch {
		t.Fatalf("fence = %+v", fence)
	}
}

func TestFenceBrokenDelivery(t *testing.T) {
	for name, broken := range map[string]string{"null": "null", "text": `"x"`, "shape": `{"schema": 2}`} {
		t.Run(name, func(t *testing.T) {
			disk := newDisk(t, nil)
			disk.Put(paths().Fence, []byte("{"+floorFields+`, "delivery": `+broken+"}"), 0o644)
			s := open(disk, paths())
			fence, err := s.Fence(t.Context())
			must(t, err)
			if fence.DeliveryErr == nil || fence.Delivery != nil {
				t.Fatalf("fence = %+v", fence)
			}
			must(t, s.UpdateFence(t.Context(), func(f *state.Fence) error {
				f.Operation = &state.Operation{ID: "x"}
				return nil
			}))
			raw, _ := disk.Get(paths().Fence)
			if !strings.Contains(string(raw), `"delivery": `+broken) {
				t.Fatalf("broken delivery not kept:\n%s", raw)
			}
			must(t, s.UpdateFence(t.Context(), func(f *state.Fence) error {
				f.DeliveryErr = nil
				return nil
			}))
			raw, _ = disk.Get(paths().Fence)
			if strings.Contains(string(raw), "delivery") {
				t.Fatalf("delivery not removed:\n%s", raw)
			}
		})
	}
}

func TestUpdateFenceRefuses(t *testing.T) {
	d := deliveryState(t)
	errStop := errors.New("stop")
	for name, tc := range map[string]struct {
		update func(*state.Fence) error
		want   error
	}{
		"function error": {func(f *state.Fence) error {
			f.Delivery.Expectation.Revision++
			return errStop
		}, errStop},
		"minimum tag": {func(f *state.Fence) error {
			f.MinimumTag = "v0.9.9"
			return nil
		}, state.ErrUnsafe},
		"installed floor": {func(f *state.Fence) error {
			f.Delivery.Expectation.Installed.MinimumTag = "v0.9.7"
			return nil
		}, state.ErrUnsafe},
		"invalid delivery": {func(f *state.Fence) error {
			f.Delivery.Schema = 2
			return nil
		}, protocol.ErrInvalid},
		"invalid text": {func(f *state.Fence) error {
			f.Operation = &state.Operation{ID: "\xff"}
			return nil
		}, state.ErrUnsafe},
	} {
		t.Run(name, func(t *testing.T) {
			disk := newDisk(t, &d)
			before, _ := disk.Get(paths().Fence)
			err := open(disk, paths()).UpdateFence(t.Context(), tc.update)
			wantIs(t, err, tc.want)
			after, _ := disk.Get(paths().Fence)
			if string(before) != string(after) {
				t.Fatalf("fence changed:\n%s", after)
			}
		})
	}
}

func TestFenceRefusesMalformedFiles(t *testing.T) {
	for name, content := range map[string]string{
		"not json":       "{",
		"array":          "[]",
		"trailing":       "{" + floorFields + "}{}",
		"duplicate":      "{" + floorFields + `, "a": 1, "a": 2}`,
		"no floor":       `{}`,
		"floor mismatch": `{"minimum_release": 9009, "minimum_tag": "v0.9.8"}`,
		"operation type": "{" + floorFields + `, "operation_id": 5}`,
	} {
		t.Run(name, func(t *testing.T) {
			disk := newDisk(t, nil)
			disk.Put(paths().Fence, []byte(content), 0o644)
			_, err := open(disk, paths()).Fence(t.Context())
			wantIs(t, err, state.ErrUnsafe)
		})
	}
}

func TestStoreRefusals(t *testing.T) {
	d := deliveryState(t)
	journal := filepath.Join(paths().Data, "deployments", "00000002-0000-4000-8000-000000000002", "journal.json")
	for name, tc := range map[string]struct {
		damage func(*statetest.Disk)
		want   error
	}{
		"link":              {func(disk *statetest.Disk) { disk.Symlink(journal) }, state.ErrUnsafe},
		"hard link":         {func(disk *statetest.Disk) { disk.Link(journal, journal+".2") }, state.ErrUnsafe},
		"owner":             {func(disk *statetest.Disk) { disk.Chown(journal, 1000) }, state.ErrUnsafe},
		"mode":              {func(disk *statetest.Disk) { disk.Chmod(journal, 0o644) }, state.ErrUnsafe},
		"directory":         {func(disk *statetest.Disk) { disk.Chmod(filepath.Dir(journal), 0o777) }, state.ErrUnsafe},
		"size":              {func(disk *statetest.Disk) { disk.Put(journal, make([]byte, 64<<10+1), 0o600) }, protocol.ErrSize},
		"unmounted":         {func(disk *statetest.Disk) { disk.Unmount(paths().Data) }, state.ErrUnsafe},
		"bind gone":         {func(disk *statetest.Disk) { disk.Unmount(filepath.Dir(paths().Fence)) }, state.ErrUnsafe},
		"another directory": {func(disk *statetest.Disk) { disk.Unbind(filepath.Join(paths().Data, "aboutme")) }, state.ErrUnsafe},
		"a directory": {func(disk *statetest.Disk) {
			must(t, disk.Remove(journal))
			must(t, disk.Mkdir(journal, 0o600))
		}, state.ErrUnsafe},
		"over mount": {func(disk *statetest.Disk) { disk.Mount(filepath.Dir(journal)) }, state.ErrUnsafe},
		"missing":    {func(disk *statetest.Disk) { must(t, disk.Remove(journal)) }, fs.ErrNotExist},
	} {
		t.Run(name, func(t *testing.T) {
			disk := newDisk(t, &d)
			s := open(disk, paths())
			j := example[protocol.Journal](t, "Journal")
			must(t, inDelivery(s, func(ctx context.Context) error { return s.PutJournal(ctx, j) }))
			tc.damage(disk)
			_, err := s.Journal(t.Context(), j.Binding.DeploymentID)
			wantIs(t, err, tc.want)
		})
	}
}

func TestUnmountedVolumeStopsEveryCall(t *testing.T) {
	disk := newDisk(t, nil)
	disk.Unmount(paths().Data)
	s := open(disk, paths())
	ctx := t.Context()
	run := func(context.Context) error { t.Fatal("ran without the volume"); return nil }
	_, fenceErr := s.Fence(ctx)
	_, listErr := s.Journals(ctx)
	for name, err := range map[string]error{
		"fence":    fenceErr,
		"journals": listErr,
		"update":   s.UpdateFence(ctx, func(*state.Fence) error { return nil }),
		"status":   s.WriteStatus(ctx),
		"bundle":   s.WithBundle(ctx, run),
		"delivery": s.WithDelivery(ctx, run),
	} {
		if !errors.Is(err, state.ErrUnsafe) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

type vanishingVolume struct {
	*statetest.Disk
}

func (v vanishingVolume) Lock(ctx context.Context, path string, wait time.Duration) (io.Closer, error) {
	lock, err := v.Disk.Lock(ctx, path, wait)
	v.Unmount(paths().Data)
	return lock, err
}

func TestVolumeLostWhileWaitingForALock(t *testing.T) {
	nothing := func(context.Context) error { t.Error("ran without the volume"); return nil }
	for name, call := range map[string]func(*state.Store) error{
		"bundle":   func(s *state.Store) error { return s.WithBundle(t.Context(), nothing) },
		"delivery": func(s *state.Store) error { return s.WithDelivery(t.Context(), nothing) },
		"status":   func(s *state.Store) error { return s.WriteStatus(t.Context()) },
		"update": func(s *state.Store) error {
			return s.UpdateFence(t.Context(), func(*state.Fence) error { return nothing(t.Context()) })
		},
	} {
		t.Run(name, func(t *testing.T) {
			wantIs(t, call(open(vanishingVolume{newDisk(t, nil)}, paths())), state.ErrUnsafe)
		})
	}
}

func TestLocks(t *testing.T) {
	nothing := func(context.Context) error { return nil }
	t.Run("busy", func(t *testing.T) {
		disk := newDisk(t, nil)
		s := open(disk, paths())
		for path, call := range map[string]func() error{
			bundlePath():   func() error { return s.WithBundle(t.Context(), nothing) },
			deliveryPath(): func() error { return s.WithDelivery(t.Context(), nothing) },
			lockPath():     func() error { return s.UpdateFence(t.Context(), func(*state.Fence) error { return nil }) },
		} {
			release := disk.Hold(path)
			wantCode(t, call(), protocol.CodeBusy)
			release()
			must(t, call())
		}
	})
	t.Run("order", func(t *testing.T) {
		s := open(newDisk(t, nil), paths())
		must(t, s.WithBundle(t.Context(), func(ctx context.Context) error {
			if s.WithBundle(ctx, nothing) == nil {
				t.Error("bundle taken twice")
			}
			return s.WithDelivery(ctx, func(ctx context.Context) error {
				if s.WithDelivery(ctx, nothing) == nil || s.WithBundle(ctx, nothing) == nil {
					t.Error("lock order not enforced")
				}
				return nil
			})
		}))
	})
	t.Run("writes need the delivery lock", func(t *testing.T) {
		s := open(newDisk(t, nil), paths())
		j := example[protocol.Journal](t, "Journal")
		id := j.Binding.DeploymentID
		var stale context.Context
		must(t, inDelivery(s, func(ctx context.Context) error {
			stale = ctx
			return nil
		}))
		for _, ctx := range []context.Context{t.Context(), stale} {
			for name, err := range map[string]error{
				"journal":  s.PutJournal(ctx, j),
				"private":  s.PutPrivate(ctx, id, "a.json", nil),
				"remove":   s.RemoveJournal(ctx, id),
				"baseline": s.PutBaseline(ctx, epoch, 1, example[protocol.Baseline](t, "Baseline")),
			} {
				if err == nil {
					t.Errorf("%s written without the lock", name)
				}
			}
		}
	})
}
