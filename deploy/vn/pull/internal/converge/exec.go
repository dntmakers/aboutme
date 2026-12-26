package converge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode"
)

const (
	outputLimit = 1 << 20
	reportLimit = 8 << 10
)

type Command struct {
	Path      string
	Args, Env []string
}

type Runner func(context.Context, Command) ([]byte, error)

type tail struct {
	limit int
	data  []byte
	over  bool
}

func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	if extra := len(t.data) - t.limit; extra > 0 {
		t.over = true
		t.data = append(t.data[:0], t.data[extra:]...)
	}
	return len(p), nil
}

func report(output []byte) string {
	if extra := len(output) - reportLimit; extra > 0 {
		output = output[extra:]
	}
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && !unicode.IsPrint(r) {
			return '?'
		}
		return r
	}, strings.ToValidUTF8(string(output), "?"))
}

func ExecRunner(stderr io.Writer) Runner {
	return func(ctx context.Context, c Command) ([]byte, error) {
		cmd := exec.CommandContext(ctx, c.Path, c.Args...) //nolint:gosec // fixed programs with checked arguments
		cmd.Env = c.Env
		cmd.Dir = "/"
		cmd.WaitDelay = 10 * time.Second
		out, said := &tail{limit: outputLimit}, &tail{limit: reportLimit}
		cmd.Stdout, cmd.Stderr = out, io.MultiWriter(stderr, said)
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("converge: run %s: %w\nstdout:\n%s\nstderr:\n%s", c.Path, err, report(out.data), report(said.data))
		}
		if out.over {
			return nil, errors.New("converge: output is too large")
		}
		return out.data, nil
	}
}

func OnHost(controlDir string) Converger {
	return Converger{
		Paths: DefaultPaths(controlDir), Exec: ExecRunner(os.Stderr),
		Interfaces: net.Interfaces, Owner: OwnerNames,
	}
}
