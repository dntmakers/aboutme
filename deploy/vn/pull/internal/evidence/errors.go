package evidence

import (
	"fmt"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
)

func refused(format string, args ...any) error {
	return fmt.Errorf("evidence: %s: %w", fmt.Sprintf(format, args...), admission.ErrRefused)
}

func unavailable(what string, err error) error {
	if err == nil {
		return fmt.Errorf("evidence: %s: %w", what, admission.ErrUnavailable)
	}
	return fmt.Errorf("evidence: %s: %w: %w", what, admission.ErrUnavailable, err)
}
