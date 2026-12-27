package main

import (
	"context"

	"danny.vn/aboutme/deploy/vn/pull/control"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
)

func runVersion(_ context.Context, _ environment, args []string) ([]byte, int) {
	if len(args) != 0 {
		return refuse(protocol.CodeInvalidRequest)
	}
	version, err := control.Version()
	if err != nil {
		return refuse(protocol.CodeInternal)
	}
	hash, err := control.PolicyHash()
	if err != nil {
		return refuse(protocol.CodeInternal)
	}
	return succeed(protocol.VersionResult{ControlVersion: version, PolicyHash: hash})
}
