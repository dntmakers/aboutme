package secondfactor

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

type TOTPKeyStatus struct {
	ActiveKeyID          string
	PreviousKeyID        *string
	CredentialsOffActive int64
	EnrollmentsOffActive int64
}

func ReadTOTPKeyStatus(ctx context.Context, tx pgx.Tx, ring *TOTPKeyRing) (TOTPKeyStatus, error) {
	if tx == nil || ring == nil {
		return TOTPKeyStatus{}, errors.New("secondfactor: totp key status missing dependency")
	}
	status := TOTPKeyStatus{ActiveKeyID: ring.ActiveKeyID(), PreviousKeyID: ring.previousKeyID()}
	q := store.New(tx)
	var err error
	status.CredentialsOffActive, err = q.CountTOTPCredentialsOffActiveKey(ctx, status.ActiveKeyID)
	if err != nil {
		return TOTPKeyStatus{}, fmt.Errorf("secondfactor: count credentials off active key: %w", err)
	}
	status.EnrollmentsOffActive, err = q.CountTOTPEnrollmentsOffActiveKey(ctx, status.ActiveKeyID)
	if err != nil {
		return TOTPKeyStatus{}, fmt.Errorf("secondfactor: count enrollments off active key: %w", err)
	}
	return status, nil
}

func (k *TOTPKeyRing) previousKeyID() *string {
	for id := range k.keys {
		if id != k.activeID {
			return &id
		}
	}
	return nil
}
