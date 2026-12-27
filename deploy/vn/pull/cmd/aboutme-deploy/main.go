package main

import (
	"context"
	"io"
	"os"
	"slices"

	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

type environment struct {
	uid   int
	stdin io.Reader
}

type command struct {
	name string
	run  func(ctx context.Context, env environment, args []string) (reply []byte, exit int)
}

func commands() []command {
	return []command{
		{"version", runVersion},
		{"enroll", onHost(runEnroll)},
		{"unenroll", onHost(runUnenroll)},
		{"hold", onHost(runHold)},
		{"refresh-status", onHost(runRefreshStatus)},
		{"admin", onHost(runAdmin)},
	}
}

func main() {
	env := environment{uid: os.Geteuid(), stdin: os.Stdin}
	os.Exit(dispatch(context.Background(), commands(), env, os.Args[1:], os.Stdout))
}

func dispatch(ctx context.Context, table []command, env environment, args []string, out io.Writer) int {
	reply, exit := route(ctx, table, env, args)
	if _, err := out.Write(append(reply, '\n')); err != nil {
		return protocol.CodeInternal.Exit()
	}
	return exit
}

func route(ctx context.Context, table []command, env environment, args []string) ([]byte, int) {
	if env.uid != 0 {
		return refuse(protocol.CodePrecondition)
	}
	if len(args) == 0 {
		return refuse(protocol.CodeInvalidRequest)
	}
	i := slices.IndexFunc(table, func(c command) bool { return c.name == args[0] })
	if i < 0 {
		return refuse(protocol.CodeInvalidRequest)
	}
	return table[i].run(ctx, env, args[1:])
}
