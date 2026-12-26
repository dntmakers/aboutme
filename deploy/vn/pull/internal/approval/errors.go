package approval

import (
	"fmt"

	"danny.vn/aboutme/deploy/vn/pull/internal/admission"
)

func refused(reason string) error {
	return fmt.Errorf("approval: %s: %w", reason, admission.ErrRefused)
}

func unavailable(reason string) error {
	return fmt.Errorf("approval: %s: %w", reason, admission.ErrUnavailable)
}
