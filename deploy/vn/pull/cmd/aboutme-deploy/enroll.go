package main

import (
	"context"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func runEnroll(ctx context.Context, d admission.Deps, env environment, args []string) ([]byte, int) {
	confirm, replace, ok := enrollArguments(args)
	if !ok {
		return refuse(protocol.CodeInvalidRequest)
	}
	raw, err := input(env)
	if err != nil {
		return refuse(protocol.CodeInternal)
	}
	candidate, err := protocol.Decode[protocol.Candidate](raw)
	if err != nil {
		return refuse(protocol.CodeInvalidRequest)
	}
	expectation, err := admission.Enroll(ctx, d, candidate, confirm, replace)
	if err != nil {
		return refuse(admission.Code(err))
	}
	return succeed(protocol.ConfigResult{Expectation: expectation})
}

func enrollArguments(args []string) (confirm protocol.Hash, replace string, ok bool) {
	switch {
	case len(args) == 2 && args[0] == "--confirm":
		return protocol.Hash(args[1]), "", true
	case len(args) == 4 && args[0] == "--confirm" && args[2] == "--replace" && args[3] != "":
		return protocol.Hash(args[1]), args[3], true
	default:
		return "", "", false
	}
}
