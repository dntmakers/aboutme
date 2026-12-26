package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func TestRun_PassesTheTagAndRun(t *testing.T) {
	do := func(_ context.Context, tag protocol.Tag, run protocol.ID) (string, error) {
		if tag != "v1.2.3" || run != 7 {
			t.Errorf("tag %s, run %d", tag, run)
		}
		return "report\n", nil
	}
	var out, errOut bytes.Buffer
	if exit := run(t.Context(), do, []string{"inspect", "--tag", "v1.2.3", "--run", "7", "--attempt", "1"}, &out, &errOut); exit != 0 || out.String() != "report\n" || errOut.Len() != 0 {
		t.Errorf("exit %d, output %q, errors %q", exit, out.String(), errOut.String())
	}
}

func TestRun_PrintsNoReportWhenItRefuses(t *testing.T) {
	refuse := func(context.Context, protocol.Tag, protocol.ID) (string, error) { return "comment", errors.New("no") }
	good := []string{"inspect", "--tag", "v1.2.3", "--run", "7", "--attempt", "1"}
	for _, tc := range []struct {
		args []string
		exit int
		want string
	}{
		{good, 1, "refused: no"},
		{nil, 2, "usage:"},
		{[]string{"submit"}, 2, "usage:"},
		{good[:5], 2, "usage:"},
		{append(good[:6:6], "2"), 2, "usage:"},
		{append(good[:7:7], "extra"), 2, "usage:"},
		{append(good[:7:7], "--force"), 2, "usage:"},
	} {
		var out, errOut bytes.Buffer
		if exit := run(t.Context(), refuse, tc.args, &out, &errOut); exit != tc.exit || out.Len() != 0 || !strings.HasPrefix(errOut.String(), tc.want) {
			t.Errorf("%v: exit %d, output %q, errors %q", tc.args, exit, out.String(), errOut.String())
		}
	}
}
