package githubevidence

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/store"
)

const nativeRedirect = testOrigin + auth.NativeCallbackPath

type nativeCaller struct {
	code     string
	digest   []byte
	verifier string
	oldest   uuid.UUID
	issued   uuid.UUID
}

func nativeCodeDigest(c *callerRun) any { return c.native.digest }

func nativeCodeLock() lockStep {
	return lockStep{
		waits: "getnativeauthorizationcodeforupdate",
		sql:   `SELECT 1 FROM native_authorization_codes WHERE code_digest = $1 FOR UPDATE`, key: nativeCodeDigest,
	}
}

func nativeCases() []callerCase {
	return []callerCase{
		{name: "native sign-in past the session limit", site: invariantSite{"internal/auth/native_code.go", "Service.issueNativeSession"},
			setup: func(c *callerRun) error {
				if err := c.fillNativeSessions(); err != nil {
					return err
				}
				return c.approveNativeCode()
			},
			run: func(c *callerRun) error {
				if err := c.exchangeNativeCode(http.StatusOK); err != nil {
					return err
				}
				return c.requireRevoked(c.native.oldest)
			},
			invalidate: func(c *callerRun) error { return c.revokeSession() },
			lastLocks:  []lockStep{sessionLock("getsessionbyidforupdate", callerSessionID), nativeCodeLock()},
			lapse:      func(c *callerRun, holder pgx.Tx) error { return expireNativeCode(holder, c.native.digest) }},
		{name: "native code replay", site: invariantSite{"internal/auth/native_code.go", "Service.endNativeSession"},
			setup: func(c *callerRun) error {
				if err := c.approveNativeCode(); err != nil {
					return err
				}
				return c.exchangeNativeCode(http.StatusOK)
			},
			run: func(c *callerRun) error {
				if err := c.exchangeNativeCode(http.StatusBadRequest); err != nil {
					return err
				}
				return c.requireRevoked(c.native.issued)
			},
			invalidate: func(c *callerRun) error { return deleteNativeCode(c.ih.pool, c.native.digest) },
			lastLocks:  []lockStep{sessionLock("getsessionbyidforupdate", callerSessionID), nativeCodeLock()},
			lapse:      func(c *callerRun, holder pgx.Tx) error { return deleteNativeCode(holder, c.native.digest) }},
	}
}

func expireNativeCode(db execer, digest []byte) error {
	_, err := db.Exec(context.Background(), `UPDATE native_authorization_codes
		SET created_at = $2::timestamptz - interval '60 seconds', expires_at = $2::timestamptz WHERE code_digest = $1`, digest, time.Now())
	return err
}

func deleteNativeCode(db execer, digest []byte) error {
	_, err := db.Exec(context.Background(), `DELETE FROM native_authorization_codes WHERE code_digest = $1`, digest)
	return err
}

func randomNativeText() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func (c *callerRun) fillNativeSessions() error {
	for i := range 10 {
		seen := time.Now().Add(-time.Duration(20-i) * time.Minute).Truncate(time.Microsecond)
		secret := make([]byte, 32)
		if _, err := rand.Read(secret); err != nil {
			return err
		}
		created, err := c.ih.q.CreateNativeSession(context.Background(), store.CreateNativeSessionParams{
			UserID: c.ih.user.ID, CSRFSecret: secret, CreatedAt: seen, ReauthenticatedAt: seen, AbsoluteExpiresAt: seen.Add(24 * time.Hour),
		})
		if err != nil {
			return err
		}
		if i == 0 {
			c.native.oldest = created.ID
		}
	}
	return nil
}

func (c *callerRun) approveNativeCode() error {
	secret, err := randomNativeText()
	if err != nil {
		return err
	}
	if c.native.verifier, err = randomNativeText(); err != nil {
		return err
	}
	c.native.code = "amnc_" + secret
	digest := sha256.Sum256([]byte(c.native.code))
	challenge := sha256.Sum256([]byte(c.native.verifier))
	c.native.digest = digest[:]
	return c.ih.q.CreateNativeAuthorizationCode(context.Background(), store.CreateNativeAuthorizationCodeParams{
		CodeDigest: c.native.digest, UserID: c.ih.user.ID, ApprovedBy: c.session.ID, Purpose: "sign_in", Platform: "ios",
		CodeChallenge: base64.RawURLEncoding.EncodeToString(challenge[:]), RedirectURI: nativeRedirect,
		ReauthenticatedAt: c.session.ReauthenticatedAt, CreatedAt: time.Now().Truncate(time.Microsecond),
	})
}

func (c *callerRun) exchangeNativeCode(want int) error {
	raw := c.raw
	c.raw = ""
	defer func() { c.raw = raw }()
	body, err := json.Marshal(map[string]string{
		"clientId": auth.NativeClientID, "code": c.native.code, "codeVerifier": c.native.verifier, "redirectUri": nativeRedirect,
	})
	if err != nil {
		return err
	}
	rec := c.serve(http.MethodPost, auth.NativeTokenPath, string(body))
	if err = statusAccepted(rec, want); err != nil || want != http.StatusOK {
		return err
	}
	var issued struct {
		Data struct {
			SessionID uuid.UUID `json:"sessionId"`
		} `json:"data"`
	}
	if err = json.Unmarshal(rec.Body.Bytes(), &issued); err != nil {
		return err
	}
	c.native.issued = issued.Data.SessionID
	return nil
}

func (c *callerRun) requireRevoked(id uuid.UUID) error {
	row, err := c.ih.q.GetSessionByID(context.Background(), id)
	if err != nil {
		return fmt.Errorf("read native session: %w", err)
	}
	if row.RevokedAt == nil {
		return errors.New("the native session is still live")
	}
	return nil
}
