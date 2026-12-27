package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/control"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func root(stdin string) environment { return environment{uid: 0, stdin: strings.NewReader(stdin)} }

func TestDispatch_PrintsVersion(t *testing.T) {
	var out bytes.Buffer
	if exit := dispatch(t.Context(), commands(), root(""), []string{"version"}, &out); exit != 0 {
		t.Fatalf("exit = %d, output %s", exit, out.String())
	}
	line, ok := strings.CutSuffix(out.String(), "\n")
	if !ok || strings.Contains(line, "\n") {
		t.Fatalf("output is not one line: %q", out.String())
	}
	reply, err := protocol.Decode[protocol.Reply]([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	got, err := protocol.Decode[protocol.VersionResult](reply.Result)
	if err != nil {
		t.Fatal(err)
	}
	version, err := control.Version()
	if err != nil {
		t.Fatal(err)
	}
	hash, err := control.PolicyHash()
	if err != nil {
		t.Fatal(err)
	}
	if want := (protocol.VersionResult{ControlVersion: version, PolicyHash: hash}); got != want {
		t.Errorf("version = %+v, want %+v", got, want)
	}
}

func TestDispatch_Refuses(t *testing.T) {
	for _, tc := range []struct {
		name string
		uid  int
		args []string
		code protocol.ErrorCode
		exit int
	}{
		{"another user", 1000, []string{"version"}, protocol.CodePrecondition, 1},
		{"no command", 0, nil, protocol.CodeInvalidRequest, 2},
		{"unknown command", 0, []string{"deploy"}, protocol.CodeInvalidRequest, 2},
		{"extra argument", 0, []string{"version", "x"}, protocol.CodeInvalidRequest, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			exit := dispatch(t.Context(), commands(), environment{uid: tc.uid}, tc.args, &out)
			reply, err := protocol.Decode[protocol.Reply](bytes.TrimSuffix(out.Bytes(), []byte("\n")))
			if err != nil {
				t.Fatal(err)
			}
			if exit != tc.exit || reply.OK || reply.Error != tc.code {
				t.Errorf("exit %d, reply %+v, want exit %d, code %s", exit, reply, tc.exit, tc.code)
			}
		})
	}
}

func TestDispatch_PassesArgumentsAndInput(t *testing.T) {
	table := []command{{"echo", func(_ context.Context, env environment, args []string) ([]byte, int) {
		in, err := io.ReadAll(env.stdin)
		if err != nil {
			t.Error(err)
		}
		return append(in, strings.Join(args, ",")...), 3
	}}}
	var out bytes.Buffer
	exit := dispatch(t.Context(), table, root("in:"), []string{"echo", "a", "b"}, &out)
	if exit != 3 || out.String() != "in:a,b\n" {
		t.Errorf("exit %d, output %q", exit, out.String())
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestDispatch_FailsWhenOutputIsLost(t *testing.T) {
	if exit := dispatch(t.Context(), commands(), root(""), []string{"version"}, brokenWriter{}); exit != 1 {
		t.Errorf("exit = %d, want 1", exit)
	}
}
