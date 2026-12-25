package testutil

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
)

const NativeAccessLifetime = 15 * time.Minute

type NativeSession struct {
	ID           uuid.UUID
	AccessToken  string
	RefreshToken string
}

func IssueNativeSession(t *testing.T, q *store.Queries, userID uuid.UUID, pairCreatedAt time.Time) NativeSession {
	t.Helper()
	now := time.Now()
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	sess, err := q.CreateNativeSession(t.Context(), store.CreateNativeSessionParams{
		UserID: userID, CSRFSecret: secret, CreatedAt: now, ReauthenticatedAt: now, AbsoluteExpiresAt: now.Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("create native session: %v", err)
	}
	access, accessDigest := nativeTestToken(t, "amna_")
	refresh, refreshDigest := nativeTestToken(t, "amnr_")
	if err = q.CreateNativeSessionTokens(t.Context(), store.CreateNativeSessionTokensParams{
		SessionID: sess.ID, Generation: 1, AccessDigest: accessDigest, RefreshDigest: refreshDigest,
		CreatedAt: pairCreatedAt, AccessExpiresAt: pairCreatedAt.Add(NativeAccessLifetime),
	}); err != nil {
		t.Fatalf("create native tokens: %v", err)
	}
	return NativeSession{ID: sess.ID, AccessToken: access, RefreshToken: refresh}
}

func nativeTestToken(t *testing.T, prefix string) (raw string, digest []byte) {
	t.Helper()
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		t.Fatal(err)
	}
	raw = prefix + base64.RawURLEncoding.EncodeToString(secret)
	sum := sha256.Sum256([]byte(raw))
	return raw, sum[:]
}
