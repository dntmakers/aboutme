//go:build unix

package state_test

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

const epoch = protocol.UUID("00000001-0000-4000-8000-000000000001")

func paths() state.Paths { return state.DefaultPaths() }

func lockPath() string   { return filepath.Join(filepath.Dir(paths().Fence), "fence.lock") }
func bundlePath() string { return filepath.Join(paths().Data, "host-operations", ".bundle.lock") }
func deliveryPath() string {
	return filepath.Join(paths().Data, "deployments", ".lock")
}

func example[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "protocol", "testdata", "examples.json"))
	must(t, err)
	var all map[string]jsontext.Value
	must(t, json.Unmarshal(raw, &all))
	value, err := protocol.DecodeEmbedded[T](all[name])
	must(t, err)
	return value
}

func deliveryState(t *testing.T) protocol.DeliveryState {
	t.Helper()
	d := example[protocol.DeliveryState](t, "DeliveryState")
	d.Owner, d.Completion, d.ConfigChange = nil, nil, nil
	return d
}

func encode(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := protocol.Encode(v)
	must(t, err)
	return raw
}

const floorFields = `"minimum_release": 9008,
  "minimum_tag": "v0.9.8"`

func fenceBytes(t *testing.T, d *protocol.DeliveryState) []byte {
	t.Helper()
	doc := "{\n  " + floorFields
	if d != nil {
		doc += ",\n  \"delivery\": " + string(encode(t, *d))
	}
	return []byte(doc + "\n}\n")
}

func fakeView(d protocol.DeliveryState, j *protocol.Journal, now protocol.Time) (protocol.Status, error) {
	hash, err := protocol.HashOf(d.Expectation)
	status := protocol.Status{
		Schema: protocol.SchemaVersion, ObservedAt: now, ExpectedState: hash,
		Expectation: d.Expectation, Operation: d.Owner,
	}
	if j != nil {
		status.Phase = &j.Phase
	}
	return status, err
}

func open(files state.Files, p state.Paths) *state.Store {
	s := state.Open(files, p, func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) })
	state.SetView(s, fakeView)
	return s
}

func newDisk(t *testing.T, d *protocol.DeliveryState) *statetest.Disk {
	t.Helper()
	disk := statetest.New(paths())
	disk.Put(paths().Fence, fenceBytes(t, d), 0o644)
	return disk
}

func inDelivery(s *state.Store, fn func(context.Context) error) error {
	return s.WithDelivery(context.Background(), fn)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantIs(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want %v", err, target)
	}
}

func wantCode(t *testing.T, err error, code protocol.ErrorCode) {
	t.Helper()
	var refusal delivery.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code {
		t.Fatalf("error = %v, want refusal %s", err, code)
	}
}
