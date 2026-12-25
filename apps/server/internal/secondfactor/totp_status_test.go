package secondfactor

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

func installTOTPStatusCredential(ctx context.Context, t *testing.T, q *store.Queries, keyID string, now time.Time) uuid.UUID {
	t.Helper()
	userID := newTOTPRotationUser(ctx, t, q)
	if _, err := q.InstallTOTPCredential(ctx, store.InstallTOTPCredentialParams{
		ID: uuid.Must(uuid.NewV7()), UserID: userID, KeyID: keyID,
		Nonce: totpRotationRandomBytes(t, 12), Ciphertext: totpRotationRandomBytes(t, 36), CreatedAt: now,
	}); err != nil {
		t.Fatalf("InstallTOTPCredential: %v", err)
	}
	return userID
}

func readTOTPStatus(ctx context.Context, t *testing.T, pool *store.Pool, ring *TOTPKeyRing) TOTPKeyStatus {
	t.Helper()
	var status TOTPKeyStatus
	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var readErr error
		status, readErr = ReadTOTPKeyStatus(ctx, tx, ring)
		return readErr
	})
	if err != nil {
		t.Fatalf("ReadTOTPKeyStatus() error = %v", err)
	}
	return status
}

func TestReadTOTPKeyStatus_CountsEveryRowOffTheActiveKey(t *testing.T) {
	pool := newTOTPRotationPool(t)
	ctx := totpRotationContext(t)
	q := store.New(pool)
	now := totpRotationNow()
	_, ring := newTOTPRotationRings(t)
	before := readTOTPStatus(ctx, t, pool, ring)

	installTOTPStatusCredential(ctx, t, q, ring.ActiveKeyID(), now)
	lockedUser := installTOTPStatusCredential(ctx, t, q, testTOTPKeySeqID, now)
	installTOTPStatusCredential(ctx, t, q, totpRotationBogusKeyID, now)
	for _, age := range []time.Duration{0, 11 * time.Minute} {
		created := now.Add(-age)
		userID := newTOTPRotationUser(ctx, t, q)
		if _, err := q.CreateTOTPEnrollment(ctx, store.CreateTOTPEnrollmentParams{
			ID: uuid.Must(uuid.NewV7()), TokenDigest: totpRotationRandomBytes(t, 32), UserID: userID,
			SessionID: newTOTPRotationSession(ctx, t, q, userID, created), Issuer: "aboutme.vn", KeyID: testTOTPKeySeqID,
			Nonce: totpRotationRandomBytes(t, 12), Ciphertext: totpRotationRandomBytes(t, 36),
			CreatedAt: created, ExpiresAt: created.Add(10 * time.Minute),
		}); err != nil {
			t.Fatalf("CreateTOTPEnrollment: %v", err)
		}
	}
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, lockErr := store.New(tx).GetTOTPCredentialForUpdate(ctx, lockedUser); lockErr != nil {
			return lockErr
		}
		got := readTOTPStatus(ctx, t, pool, ring)
		if got.CredentialsOffActive != before.CredentialsOffActive+2 {
			t.Errorf("CredentialsOffActive = %d, want %d with a locked previous row and an unknown key", got.CredentialsOffActive, before.CredentialsOffActive+2)
		}
		if got.EnrollmentsOffActive != before.EnrollmentsOffActive+2 {
			t.Errorf("EnrollmentsOffActive = %d, want %d with an expired row", got.EnrollmentsOffActive, before.EnrollmentsOffActive+2)
		}
		if got.ActiveKeyID != testTOTPKeyZeroID || got.PreviousKeyID == nil || *got.PreviousKeyID != testTOTPKeySeqID {
			t.Errorf("ring IDs = %q, %v", got.ActiveKeyID, got.PreviousKeyID)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("hold credential lock: %v", err)
	}
}

func TestReadTOTPKeyStatus_ReadsOneSnapshot(t *testing.T) {
	pool := newTOTPRotationPool(t)
	ctx := totpRotationContext(t)
	q := store.New(pool)
	now := totpRotationNow()
	oldRing, _ := newTOTPRotationRings(t)
	userID := installTOTPStatusCredential(ctx, t, q, totpRotationBogusKeyID, now)

	err := pgx.BeginTxFunc(ctx, pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		first, err := ReadTOTPKeyStatus(ctx, tx, oldRing)
		if err != nil {
			return err
		}
		if first.PreviousKeyID != nil {
			t.Errorf("PreviousKeyID = %q, want nil for a one-key ring", *first.PreviousKeyID)
		}
		installTOTPStatusCredential(ctx, t, q, totpRotationBogusKeyID, now)
		installTOTPStatusCredential(ctx, t, q, totpRotationBogusKeyID, now)
		if _, err = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, userID); err != nil {
			return err
		}
		second, err := ReadTOTPKeyStatus(ctx, tx, oldRing)
		if err != nil {
			return err
		}
		if second.CredentialsOffActive != first.CredentialsOffActive || second.EnrollmentsOffActive != first.EnrollmentsOffActive {
			t.Errorf("counts moved inside one snapshot: %+v then %+v", first, second)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
}

func TestReadTOTPKeyStatus_FailureReturnsNoCounts(t *testing.T) {
	pool := newTOTPRotationPool(t)
	ctx := totpRotationContext(t)
	oldRing, _ := newTOTPRotationRings(t)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("Begin: %v", err)
	}
	if err = tx.Rollback(ctx); err != nil {
		t.Fatalf("Rollback: %v", err)
	}
	status, err := ReadTOTPKeyStatus(ctx, tx, oldRing)
	if err == nil || status != (TOTPKeyStatus{}) {
		t.Fatalf("ReadTOTPKeyStatus() = %+v, %v, want an error and no counts", status, err)
	}
}
