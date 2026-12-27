package main

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
	"danny.vn/aboutme/deploy/vn/pull/internal/state/statetest"
)

type stillHost struct {
	candidate protocol.Candidate
	inputs    protocol.Baseline
}

func (h stillHost) Measure(context.Context) (admission.Measured, error) {
	return admission.Measured{Candidate: h.candidate, Applied: true, ClockSynced: true, Quiet: true, Consistent: true}, nil
}
func (h stillHost) Inputs(context.Context) (protocol.Baseline, error) { return h.inputs, nil }
func (h stillHost) Marker(context.Context) (bool, error)              { return false, nil }
func (h stillHost) SetEnabled(context.Context, string, bool) error    { return nil }
func (stillHost) Versions(context.Context) (protocol.Versions, error) {
	return protocol.Versions{}, errors.ErrUnsupported
}

func (h stillHost) Unit(_ context.Context, name string) (protocol.QuiescenceUnit, error) {
	return protocol.QuiescenceUnit{Unit: name, ActiveState: "inactive"}, nil
}

func example[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "protocol", "testdata", "examples.json"))
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]jsontext.Value
	if err = json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	value, err := protocol.DecodeEmbedded[T](all[name])
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func encoded(t *testing.T, v any) string {
	t.Helper()
	raw, err := protocol.Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func hostDeps(t *testing.T, delivery string) admission.Deps {
	t.Helper()
	disk := statetest.New(state.DefaultPaths())
	disk.Put(state.DefaultPaths().Fence, []byte(`{"minimum_release":9008,"minimum_tag":"v0.9.8"`+delivery+`}`), 0o644)
	now := func() time.Time { return time.Date(2026, 12, 25, 2, 0, 0, 0, time.UTC) }
	return admission.Deps{
		Store: state.Open(disk, state.DefaultPaths(), now), Evidence: admission.RefusingSource{},
		Sessions: admission.NoSessions{},
		Host:     stillHost{example[protocol.Candidate](t, "Candidate"), example[protocol.Baseline](t, "Baseline")},
		Now:      now, Random: strings.NewReader("0123456789abcdeffedcba9876543210"),
	}
}

func call(t *testing.T, run hostCommand, d admission.Deps, stdin string, args ...string) (protocol.Reply, int) {
	t.Helper()
	line, exit := run(t.Context(), d, root(stdin), args)
	reply, err := protocol.Decode[protocol.Reply](line)
	if err != nil {
		t.Fatalf("reply %q: %v", line, err)
	}
	return reply, exit
}

func TestCommands_FollowOneEnrollment(t *testing.T) {
	d := hostDeps(t, "")
	c := example[protocol.Candidate](t, "Candidate")
	hash, err := protocol.HashOf(c)
	if err != nil {
		t.Fatal(err)
	}
	reply, exit := call(t, runEnroll, d, encoded(t, c), "--confirm", string(hash))
	if exit != 0 || !reply.OK {
		t.Fatalf("enroll: exit %d, reply %+v", exit, reply)
	}
	result, err := protocol.Decode[protocol.ConfigResult](reply.Result)
	if err != nil || !result.Expectation.Paused || result.ConfigChange != nil {
		t.Fatalf("enroll result = %+v, %v", result, err)
	}
	first := result.Expectation.Epoch
	reply, exit = call(t, runEnroll, d, encoded(t, c), "--confirm", string(hash), "--replace", string(first))
	if exit != 0 {
		t.Fatalf("replace: exit %d, reply %+v", exit, reply)
	}
	if result, err = protocol.Decode[protocol.ConfigResult](reply.Result); err != nil || result.Expectation.Epoch == first {
		t.Fatalf("replace result = %+v, %v", result, err)
	}
	status := encoded(t, protocol.AdminCommand{Verb: protocol.VerbStatus})
	if reply, exit = call(t, runAdmin, d, status); exit != 0 || !reply.OK {
		t.Errorf("status: exit %d, reply %+v", exit, reply)
	}
	for _, step := range []struct {
		name string
		run  hostCommand
		args []string
		want string
	}{
		{"hold", runHold, nil, `{"enrolled":true}`},
		{"refresh-status", runRefreshStatus, nil, `{"enrolled":true}`},
		{"unenroll", runUnenroll, []string{string(result.Expectation.Epoch)}, `{"enrolled":false}`},
		{"hold after unenroll", runHold, nil, `{"enrolled":false}`},
		{"refresh-status after unenroll", runRefreshStatus, nil, `{"enrolled":false}`},
	} {
		if reply, exit = call(t, step.run, d, "", step.args...); exit != 0 || string(reply.Result) != step.want {
			t.Errorf("%s: exit %d, result %s, want %s", step.name, exit, reply.Result, step.want)
		}
	}
	if reply, exit = call(t, runAdmin, d, status); exit != 1 || reply.Error != protocol.CodeNotEnrolled {
		t.Errorf("status after unenroll: exit %d, reply %+v", exit, reply)
	}
}

func TestCommands_RefuseTheirArguments(t *testing.T) {
	c := encoded(t, example[protocol.Candidate](t, "Candidate"))
	hash := string(protocol.HashBytes([]byte(c)))
	for _, tc := range []struct {
		name  string
		run   hostCommand
		stdin string
		args  []string
	}{
		{"enroll without a hash", runEnroll, c, nil},
		{"enroll with an empty epoch", runEnroll, c, []string{"--confirm", hash, "--replace", ""}},
		{"enroll with reordered options", runEnroll, c, []string{"--replace", hash, "--confirm", hash}},
		{"enroll with a missing epoch", runEnroll, c, []string{"--confirm", hash, "--replace"}},
		{"enroll with another hash", runEnroll, c, []string{"--confirm", hash[:len(hash)-1] + "x"}},
		{"enroll with a newline after the candidate", runEnroll, c + "\n", []string{"--confirm", hash}},
		{"enroll with too much input", runEnroll, strings.Repeat(" ", 70<<10), []string{"--confirm", hash}},
		{"unenroll without an epoch", runUnenroll, "", nil},
		{"unenroll with a malformed epoch", runUnenroll, "", []string{"x"}},
		{"hold with an argument", runHold, "", []string{"x"}},
		{"refresh-status with an argument", runRefreshStatus, "", []string{"x"}},
		{"admin with an argument", runAdmin, `{"verb":"status"}`, []string{"status"}},
		{"admin without input", runAdmin, "", nil},
		{"admin with too much input", runAdmin, strings.Repeat(" ", 20<<10), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if reply, exit := call(t, tc.run, hostDeps(t, ""), tc.stdin, tc.args...); exit != 2 || reply.Error != protocol.CodeInvalidRequest {
				t.Errorf("exit %d, reply %+v", exit, reply)
			}
		})
	}
}

func TestCommands_AnswerPreconditionWithoutAHost(t *testing.T) {
	c := encoded(t, example[protocol.Candidate](t, "Candidate"))
	epoch := string(example[protocol.Expectation](t, "Expectation").Epoch)
	for _, tc := range []struct {
		name  string
		run   hostCommand
		stdin string
		args  []string
	}{
		{"enroll", runEnroll, c, []string{"--confirm", string(protocol.HashBytes([]byte(c)))}},
		{"unenroll", runUnenroll, "", []string{epoch}},
		{"pause", runAdmin, encoded(t, example[protocol.AdminCommand](t, "AdminCommand/pause")), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := hostDeps(t, "")
			d.Host = nil
			if reply, exit := call(t, tc.run, d, tc.stdin, tc.args...); exit != 1 || reply.Error != protocol.CodePrecondition {
				t.Errorf("exit %d, reply %+v", exit, reply)
			}
		})
	}
}

func TestCommands_ReportAnUnreadableEnrollment(t *testing.T) {
	d := hostDeps(t, `,"delivery":1`)
	for name, run := range map[string]hostCommand{"hold": runHold, "refresh-status": runRefreshStatus} {
		if reply, exit := call(t, run, d, ""); exit != 1 || reply.Error != protocol.CodeUnsafeState {
			t.Errorf("%s: exit %d, reply %+v", name, exit, reply)
		}
	}
}

type brokenReader struct{}

func (brokenReader) Read([]byte) (int, error) { return 0, errors.New("closed") }

func TestCommands_FailWhenInputIsLost(t *testing.T) {
	for name, tc := range map[string]struct {
		run  hostCommand
		args []string
	}{"enroll": {runEnroll, []string{"--confirm", "x"}}, "admin": {runAdmin, nil}} {
		line, exit := tc.run(t.Context(), hostDeps(t, ""), environment{stdin: io.Reader(brokenReader{})}, tc.args)
		if exit != 1 || !bytes.Contains(line, []byte(`"internal"`)) {
			t.Errorf("%s: exit %d, reply %s", name, exit, line)
		}
	}
}

func TestCommands_ListEveryHostCommand(t *testing.T) {
	var names []string
	for _, c := range commands() {
		names = append(names, c.name)
	}
	if want := []string{"version", "enroll", "unenroll", "hold", "refresh-status", "admin"}; !slices.Equal(names, want) {
		t.Errorf("commands = %v, want %v", names, want)
	}
}
