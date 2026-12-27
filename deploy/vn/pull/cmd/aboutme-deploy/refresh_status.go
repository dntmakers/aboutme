package main

import (
	"context"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func runRefreshStatus(ctx context.Context, d admission.Deps, _ environment, args []string) ([]byte, int) {
	if len(args) != 0 {
		return refuse(protocol.CodeInvalidRequest)
	}
	return enrollment(admission.RefreshStatus(ctx, d))
}
