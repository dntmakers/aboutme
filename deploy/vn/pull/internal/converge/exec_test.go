package converge

import (
	"errors"
	"io"
	"os/exec"
	"strings"
	"testing"
)

func TestExecRunner_ReportsWhatAFailedProgramSaid(t *testing.T) {
	var streamed strings.Builder
	out, err := ExecRunner(&streamed)(t.Context(), Command{Path: "/bin/sh", Args: []string{
		"-c", `head -c 100000 /dev/zero | tr "\0" x; printf '\033[0mon stdout\n'; echo on stderr >&2; exit 7`,
	}, Env: []string{"PATH=" + searchPath}})
	var exit *exec.ExitError
	if out != nil || !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("out = %q, error = %v", out, err)
	}
	message := err.Error()
	for _, want := range []string{"/bin/sh", "exit status 7", "on stdout", "on stderr"} {
		if !strings.Contains(message, want) {
			t.Errorf("message lacks %q", want)
		}
	}
	if len(message) > 2*reportLimit+256 || strings.Contains(message, "\033") {
		t.Errorf("message has %d bytes or a control byte", len(message))
	}
	if streamed.String() != "on stderr\n" {
		t.Errorf("streamed = %q", streamed.String())
	}
}

func TestExecRunner_RefusesTooMuchOutput(t *testing.T) {
	out, err := ExecRunner(io.Discard)(t.Context(), Command{Path: "/bin/sh", Args: []string{
		"-c", `head -c 2000000 /dev/zero | tr "\0" x`,
	}, Env: []string{"PATH=" + searchPath}})
	if out != nil || err == nil {
		t.Fatalf("out has %d bytes, error = %v", len(out), err)
	}
}
