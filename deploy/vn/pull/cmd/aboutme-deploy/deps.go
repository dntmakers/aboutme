package main

import (
	"context"
	"crypto/rand"
	"io"
	"time"

	"danny.vn/aboutme/deploy/vn/pull/control"
	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/evidence"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

const inputLimit = 64 << 10

type hostCommand func(ctx context.Context, d admission.Deps, env environment, args []string) ([]byte, int)

func onHost(run hostCommand) func(context.Context, environment, []string) ([]byte, int) {
	return func(ctx context.Context, env environment, args []string) ([]byte, int) {
		policy, err := control.Policy()
		if err != nil {
			return refuse(protocol.CodeInternal)
		}
		source, err := evidence.New(evidence.Options{
			Policy: policy, Signers: control.AllowedSigners(), Files: state.OS(), Now: time.Now,
		})
		if err != nil {
			return refuse(protocol.CodeInternal)
		}
		return run(ctx, admission.Deps{
			Store:    state.Open(state.OS(), state.DefaultPaths(), time.Now),
			Evidence: source,
			Sessions: admission.NoSessions{},
			Policy:   policy,
			Now:      time.Now,
			Random:   rand.Reader,
		}, env, args)
	}
}

func input(env environment) ([]byte, error) {
	return io.ReadAll(io.LimitReader(env.stdin, inputLimit+1))
}

func enrollment(enrolled bool, err error) ([]byte, int) {
	if err != nil {
		return refuse(admission.Code(err))
	}
	return succeed(protocol.EnrollmentResult{Enrolled: enrolled})
}
