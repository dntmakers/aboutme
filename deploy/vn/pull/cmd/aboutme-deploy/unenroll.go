package main

import (
	"context"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func runUnenroll(ctx context.Context, d admission.Deps, _ environment, args []string) ([]byte, int) {
	if len(args) != 1 {
		return refuse(protocol.CodeInvalidRequest)
	}
	return enrollment(false, admission.Unenroll(ctx, d, protocol.UUID(args[0])))
}
