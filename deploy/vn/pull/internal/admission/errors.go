package admission

import (
	"errors"
	"io/fs"

	"danny.vn/aboutme/deploy/vn/pull/internal/delivery"
	"danny.vn/aboutme/deploy/vn/pull/internal/protocol"
	"danny.vn/aboutme/deploy/vn/pull/internal/state"
)

func Code(err error) protocol.ErrorCode {
	var refusal delivery.Refusal
	switch {
	case errors.As(err, &refusal):
		return refusal.Code
	case errors.Is(err, ErrUnavailable):
		return protocol.CodeEvidenceUnavailable
	case errors.Is(err, ErrRefused):
		return protocol.CodeEvidenceRefused
	case errors.Is(err, ErrNoSession):
		return protocol.CodePrecondition
	case errors.Is(err, state.ErrUnsafe):
		return protocol.CodeUnsafeState
	default:
		return protocol.CodeInternal
	}
}

func refuse(code protocol.ErrorCode) error { return delivery.Refusal{Code: code} }

func damaged(err error) bool {
	for _, cause := range []error{
		fs.ErrNotExist, state.ErrUnsafe,
		protocol.ErrSize, protocol.ErrSyntax, protocol.ErrCanonical, protocol.ErrInvalid,
	} {
		if errors.Is(err, cause) {
			return true
		}
	}
	return false
}

func refuseUnless(ok bool, code protocol.ErrorCode) error {
	if ok {
		return nil
	}
	return refuse(code)
}
