package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/control"
	"danny.vn/aboutme/deploy/vn/pull/internal/evidence"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

const timeout = time.Minute

var errUsage = errors.New("usage: aboutme-deploy-check inspect --tag <tag> --run <run-id> --attempt 1")

type inspect func(ctx context.Context, tag protocol.Tag, run protocol.ID) (string, error)

func main() {
	policy, err := control.Policy()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	inspector := evidence.NewInspector(evidence.InspectorOptions{Policy: policy, Now: time.Now})
	os.Exit(run(context.Background(), inspector.Inspect, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, do inspect, args []string, out, errOut io.Writer) int {
	report, err := route(ctx, do, args)
	exit := 0
	if err != nil {
		report, out, exit = "refused: "+err.Error()+"\n", errOut, 1
		if errors.Is(err, errUsage) {
			report, exit = errUsage.Error()+"\n", 2
		}
	}
	if _, err := io.WriteString(out, report); err != nil {
		return 1
	}
	return exit
}

func route(ctx context.Context, do inspect, args []string) (string, error) {
	if len(args) == 0 || args[0] != "inspect" {
		return "", errUsage
	}
	flags := flag.NewFlagSet("inspect", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	tag := flags.String("tag", "", "")
	id := flags.Uint64("run", 0, "")
	attempt := flags.Uint64("attempt", 0, "")
	if flags.Parse(args[1:]) != nil || flags.NArg() != 0 || *tag == "" || *id == 0 || *attempt != 1 {
		return "", errUsage
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	return do(ctx, protocol.Tag(*tag), protocol.ID(*id))
}
