package main

import (
	"context"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func runAdmin(ctx context.Context, d admission.Deps, env environment, args []string) ([]byte, int) {
	if len(args) != 0 {
		return refuse(protocol.CodeInvalidRequest)
	}
	raw, err := input(env)
	if err != nil {
		return refuse(protocol.CodeInternal)
	}
	return admission.Handle(ctx, d, raw)
}
