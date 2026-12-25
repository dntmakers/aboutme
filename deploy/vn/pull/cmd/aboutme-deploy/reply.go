package main

import "danny.vn/aboutme/deploy/vn/pull/internal/protocol"

func succeed(result any) ([]byte, int) {
	reply, err := protocol.NewResult(result)
	if err != nil {
		return refuse(protocol.CodeInternal)
	}
	line, err := protocol.Encode(reply)
	if err != nil {
		return refuse(protocol.CodeInternal)
	}
	return line, 0
}

func refuse(code protocol.ErrorCode) ([]byte, int) {
	line, err := protocol.Encode(protocol.NewRefusal(code))
	if err != nil {
		return nil, protocol.CodeInternal.Exit()
	}
	return line, code.Exit()
}
