package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/internal/store"
)

type nativeCodeAttempt struct {
	ClientID     string
	Code         string
	CodeVerifier string
	RedirectURI  string
}

type nativeTokens struct {
	AccessToken      string    `json:"accessToken"`
	AccessExpiresAt  time.Time `json:"accessExpiresAt"`
	RefreshToken     string    `json:"refreshToken"`
	SessionID        uuid.UUID `json:"sessionId"`
	UserID           uuid.UUID `json:"userId"`
	SessionExpiresAt time.Time `json:"sessionExpiresAt"`
}

func (s *Service) approveNative(ctx context.Context, sess store.Session, a nativeAuthorization) (string, error) {
	raw, digest, err := newNativeSecret(nativeCodePrefix)
	if err != nil {
		return "", err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)
		user, lockErr := lockAccountUser(ctx, qtx, sess.UserID)
		if lockErr != nil {
			return lockErr
		}
		current, now, gateErr := lockSensitiveSessionAt(ctx, qtx, user, sess.ID, s.sessionMgr.now)
		if gateErr != nil {
			return gateErr
		}
		if createErr := qtx.CreateNativeAuthorizationCode(ctx, store.CreateNativeAuthorizationCodeParams{
			CodeDigest: digest, UserID: user.ID, ApprovedBy: current.ID, Purpose: a.Purpose, Platform: a.Platform,
			CodeChallenge: a.CodeChallenge, RedirectURI: a.RedirectURI, AuthEpoch: user.AuthEpoch,
			ReauthenticatedAt: current.ReauthenticatedAt, SecondFactorVerifiedAt: current.SecondFactorVerifiedAt, CreatedAt: now,
		}); createErr != nil {
			return fmt.Errorf("create native code: %w", createErr)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return raw, nil
}

type nativeCodeUse struct {
	user store.User
	code store.NativeAuthorizationCode
	now  time.Time
}

func (s *Service) useNativeCode(ctx context.Context, attempt nativeCodeAttempt, purpose string,
	apply func(qtx *store.Queries, use nativeCodeUse) (refusal, err error),
) error {
	digest, ok := parseNativeSecret(nativeCodePrefix, attempt.Code)
	if !ok {
		return errNativeCodeInvalid
	}
	seen, err := s.q.GetNativeAuthorizationCode(ctx, digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNativeCodeInvalid
	}
	if err != nil {
		return fmt.Errorf("read native code: %w", err)
	}
	if subtle.ConstantTimeCompare(seen.CodeDigest, digest) != 1 {
		return errNativeCodeInvalid
	}

	var refusal error
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)
		user, approver, code, lockErr := lockNativeCode(ctx, qtx, seen)
		if errors.Is(lockErr, pgx.ErrNoRows) {
			refusal = errNativeCodeInvalid
			return nil
		}
		if lockErr != nil {
			return lockErr
		}
		if code.ConsumedAt != nil {
			refusal = errNativeCodeInvalid
			return s.endReplayedNativeSession(ctx, qtx, user, code)
		}
		now := s.sessionMgr.now()
		if consumeErr := qtx.ConsumeNativeAuthorizationCode(ctx, store.ConsumeNativeAuthorizationCodeParams{
			CodeDigest: digest, ConsumedAt: now,
		}); consumeErr != nil {
			return fmt.Errorf("consume native code: %w", consumeErr)
		}
		if !nativeCodeUsable(attempt, purpose, user, approver, code, now) {
			refusal = errNativeCodeInvalid
			return nil
		}
		var applyErr error
		refusal, applyErr = apply(qtx, nativeCodeUse{user: user, code: code, now: now})
		return applyErr
	})
	if err != nil {
		return err
	}
	return refusal
}

func lockNativeCode(ctx context.Context, qtx *store.Queries, seen store.NativeAuthorizationCode) (store.User, store.Session, store.NativeAuthorizationCode, error) {
	user, err := qtx.GetUserForUpdate(ctx, seen.UserID)
	if err != nil {
		return store.User{}, store.Session{}, store.NativeAuthorizationCode{}, fmt.Errorf("lock native code user: %w", err)
	}
	approver, err := qtx.GetSessionByIDForUpdate(ctx, seen.ApprovedBy)
	if err != nil {
		return store.User{}, store.Session{}, store.NativeAuthorizationCode{}, fmt.Errorf("lock native code session: %w", err)
	}
	code, err := qtx.GetNativeAuthorizationCodeForUpdate(ctx, seen.CodeDigest)
	if err != nil {
		return store.User{}, store.Session{}, store.NativeAuthorizationCode{}, fmt.Errorf("lock native code: %w", err)
	}
	return user, approver, code, nil
}

func nativeCodeUsable(attempt nativeCodeAttempt, purpose string, user store.User, approver store.Session,
	code store.NativeAuthorizationCode, now time.Time,
) bool {
	verified := nativeVerifierMatches(code.CodeChallenge, attempt.CodeVerifier)
	return verified && now.Before(code.ExpiresAt) && attempt.ClientID == NativeClientID &&
		attempt.RedirectURI == code.RedirectURI && code.Purpose == purpose &&
		code.AuthEpoch == user.AuthEpoch && approver.UserID == user.ID && approver.RevokedAt == nil
}

func (s *Service) endReplayedNativeSession(ctx context.Context, qtx *store.Queries, user store.User, code store.NativeAuthorizationCode) error {
	if code.IssuedSessionID == nil {
		return nil
	}
	issued, err := lockCallerSessionRow(ctx, qtx, user, *code.IssuedSessionID)
	if errors.Is(err, ErrSessionInvalid) {
		return nil
	}
	if err != nil {
		return err
	}
	now := s.sessionMgr.now()
	if nativeSessionDead(issued, now) {
		return nil
	}
	return s.endNativeSession(ctx, qtx, user.ID, issued.ID, now)
}

func nativeSessionDead(sess store.Session, now time.Time) bool {
	return sessionDead(sess, now) || !now.Before(sess.AbsoluteExpiresAt)
}

func (s *Service) endNativeSession(ctx context.Context, qtx *store.Queries, userID, sessionID uuid.UUID, now time.Time) error {
	if err := qtx.RevokeSession(ctx, store.RevokeSessionParams{ID: sessionID, RevokedAt: &now}); err != nil {
		return fmt.Errorf("revoke native session: %w", err)
	}
	s.sessionMgr.AccountSessionsEndedLocked(userID)
	return nil
}

func (s *Service) exchangeNative(ctx context.Context, attempt nativeCodeAttempt, ua, ip string) (nativeTokens, error) {
	var issued nativeTokens
	err := s.useNativeCode(ctx, attempt, nativePurposeSignIn, func(qtx *store.Queries, use nativeCodeUse) (error, error) {
		var issueErr error
		issued, issueErr = s.issueNativeSession(ctx, qtx, use, ua, ip)
		return nil, issueErr
	})
	if err != nil {
		return nativeTokens{}, err
	}
	return issued, nil
}

func (s *Service) issueNativeSession(ctx context.Context, qtx *store.Queries, use nativeCodeUse, ua, ip string) (nativeTokens, error) {
	csrfSecret, err := randomCSRFSecret()
	if err != nil {
		return nativeTokens{}, err
	}
	address, err := parseSessionIP(ip)
	if err != nil {
		return nativeTokens{}, err
	}
	ended, err := qtx.RevokeLeastRecentNativeSessions(ctx, store.RevokeLeastRecentNativeSessionsParams{
		Now: use.now, UserID: use.user.ID, IdleCutoff: use.now.Add(-idleTimeout), Keep: nativeSessionLimit - 1,
	})
	if err != nil {
		return nativeTokens{}, fmt.Errorf("bound native sessions: %w", err)
	}
	sess, err := qtx.CreateNativeSession(ctx, store.CreateNativeSessionParams{
		UserID: use.user.ID, CSRFSecret: csrfSecret, CreatedAt: use.now, ReauthenticatedAt: use.code.ReauthenticatedAt,
		AbsoluteExpiresAt: use.now.Add(absoluteTimeout), UA: stringParam(ua), IP: address,
		AuthEpoch: use.user.AuthEpoch, SecondFactorVerifiedAt: use.code.SecondFactorVerifiedAt,
	})
	if err != nil {
		return nativeTokens{}, fmt.Errorf("create native session: %w", err)
	}
	if err = qtx.SetNativeAuthorizationCodeSession(ctx, store.SetNativeAuthorizationCodeSessionParams{
		CodeDigest: use.code.CodeDigest, IssuedSessionID: sess.ID,
	}); err != nil {
		return nativeTokens{}, fmt.Errorf("record native code session: %w", err)
	}
	issued, err := issueNativePair(ctx, qtx, sess, nativePairOrigin{generation: 1}, use.now)
	if err != nil {
		return nativeTokens{}, err
	}
	if ended > 0 {
		s.sessionMgr.AccountSessionsEndedLocked(use.user.ID)
	}
	return issued, nil
}

func (s *Service) reauthNative(ctx context.Context, caller store.Session, attempt nativeCodeAttempt) error {
	return s.useNativeCode(ctx, attempt, nativePurposeReauth, func(qtx *store.Queries, use nativeCodeUse) (error, error) {
		if use.user.ID != caller.UserID {
			return errNativeCodeInvalid, nil
		}
		if _, err := lockCallerSession(ctx, qtx, use.user, caller.ID, use.now); err != nil {
			if errors.Is(err, ErrSessionInvalid) {
				return err, nil
			}
			return nil, err
		}
		if _, err := qtx.SetNativeSessionProofs(ctx, store.SetNativeSessionProofsParams{
			ID: caller.ID, UserID: use.user.ID, ReauthenticatedAt: use.code.ReauthenticatedAt,
			SecondFactorVerifiedAt: use.code.SecondFactorVerifiedAt,
		}); err != nil {
			return nil, fmt.Errorf("renew native session proofs: %w", err)
		}
		return nil, nil
	})
}
