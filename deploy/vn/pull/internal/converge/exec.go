package converge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"time"
)

const outputLimit = 1 << 20

type Command struct {
	Path      string
	Args, Env []string
}

type Runner func(context.Context, Command) ([]byte, error)

type capped struct {
	buffer bytes.Buffer
	over   bool
}

func (c *capped) Write(p []byte) (int, error) {
	if c.buffer.Len()+len(p) > outputLimit {
		c.over = true
		return len(p), nil
	}
	return c.buffer.Write(p)
}

func ExecRunner(stderr io.Writer) Runner {
	return func(ctx context.Context, c Command) ([]byte, error) {
		cmd := exec.CommandContext(ctx, c.Path, c.Args...) //nolint:gosec // fixed programs with checked arguments
		cmd.Env = c.Env
		cmd.Dir = "/"
		cmd.WaitDelay = 10 * time.Second
		out := &capped{}
		cmd.Stdout, cmd.Stderr = out, stderr
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("converge: run %s: %w", c.Path, err)
		}
		if out.over {
			return nil, errors.New("converge: output is too large")
		}
		return out.buffer.Bytes(), nil
	}
}

func OnHost(controlDir string) Converger {
	return Converger{
		Paths: DefaultPaths(controlDir), Exec: ExecRunner(os.Stderr),
		Interfaces: net.Interfaces, Owner: OwnerNames,
	}
}
