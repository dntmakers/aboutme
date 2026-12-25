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

func (s *Service) refreshNative(ctx context.Context, rawToken string) (nativeTokens, error) {
	digest, ok := parseNativeSecret(nativeRefreshPrefix, rawToken)
	if !ok {
		return nativeTokens{}, errNativeSessionEnded
	}
	owner, err := s.q.GetNativeRefreshOwner(ctx, digest)
	if errors.Is(err, pgx.ErrNoRows) {
		return nativeTokens{}, errNativeSessionEnded
	}
	if err != nil {
		return nativeTokens{}, fmt.Errorf("read native refresh owner: %w", err)
	}

	var issued nativeTokens
	ended := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)
		user, lockErr := lockAccountUser(ctx, qtx, owner.UserID)
		if lockErr != nil {
			return lockErr
		}
		sess, lockErr := lockCallerSessionRow(ctx, qtx, user, owner.SessionID)
		if lockErr != nil {
			return lockErr
		}
		presented, readErr := qtx.GetNativeSessionTokensForUpdate(ctx, store.GetNativeSessionTokensForUpdateParams{
			RefreshDigest: digest, SessionID: sess.ID,
		})
		if errors.Is(readErr, pgx.ErrNoRows) {
			return ErrSessionInvalid
		}
		if readErr != nil {
			return fmt.Errorf("lock native tokens: %w", readErr)
		}
		if subtle.ConstantTimeCompare(presented.RefreshDigest, digest) != 1 {
			return ErrSessionInvalid
		}
		latest, reused, readErr := lockLatestNativePair(ctx, qtx, presented)
		if readErr != nil {
			return readErr
		}
		now := s.sessionMgr.now()
		if liveErr := RequireLiveSession(sess, now); liveErr != nil {
			return liveErr
		}
		if !now.Before(sess.AbsoluteExpiresAt) {
			return ErrSessionInvalid
		}
		if reused || latest.Generation >= nativeSessionPairLimit {
			ended = true
			return s.endNativeSession(ctx, qtx, user.ID, sess.ID, now)
		}
		if allowed, retryAfter := s.native.refreshes.Admit(now, sess.ID.String()); !allowed {
			return &nativeRateLimitedError{retryAfterSeconds: retryAfter}
		}
		if replaceErr := replaceNativePair(ctx, qtx, presented, latest, now); replaceErr != nil {
			return replaceErr
		}
		var issueErr error
		issued, issueErr = issueNativePair(ctx, qtx, sess, nativePairOrigin{generation: latest.Generation + 1, replaces: &presented.ID}, now)
		if issueErr != nil {
			return issueErr
		}
		return finishNativeRefresh(ctx, qtx, sess.ID, now)
	})
	if errors.Is(err, ErrSessionInvalid) || (err == nil && ended) {
		return nativeTokens{}, errNativeSessionEnded
	}
	if err != nil {
		return nativeTokens{}, err
	}
	return issued, nil
}

func lockLatestNativePair(ctx context.Context, qtx *store.Queries, presented store.NativeSessionToken) (latest store.NativeSessionToken, reused bool, err error) {
	if presented.SupersededAt == nil {
		return presented, false, nil
	}
	successor, err := qtx.GetNativeSessionTokensSuccessorForUpdate(ctx, presented.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.NativeSessionToken{}, true, nil
	}
	if err != nil {
		return store.NativeSessionToken{}, false, fmt.Errorf("lock native successor: %w", err)
	}
	return successor, successor.UsedAt != nil, nil
}

func replaceNativePair(ctx context.Context, qtx *store.Queries, presented, latest store.NativeSessionToken, now time.Time) error {
	if latest.ID == presented.ID {
		if err := qtx.SupersedeNativeSessionTokens(ctx, store.SupersedeNativeSessionTokensParams{ID: presented.ID, Now: now}); err != nil {
			return fmt.Errorf("supersede native tokens: %w", err)
		}
		return nil
	}
	if err := qtx.RetireNativeSessionTokens(ctx, store.RetireNativeSessionTokensParams{ID: latest.ID, Now: now}); err != nil {
		return fmt.Errorf("retire unused native successor: %w", err)
	}
	return nil
}

type nativePairOrigin struct {
	generation int32
	replaces   *uuid.UUID
}

func issueNativePair(ctx context.Context, qtx *store.Queries, sess store.Session, origin nativePairOrigin, now time.Time) (nativeTokens, error) {
	access, accessDigest, err := newNativeSecret(nativeAccessPrefix)
	if err != nil {
		return nativeTokens{}, err
	}
	refresh, refreshDigest, err := newNativeSecret(nativeRefreshPrefix)
	if err != nil {
		return nativeTokens{}, err
	}
	accessExpiresAt := now.Add(nativeAccessLifetime)
	if accessExpiresAt.After(sess.AbsoluteExpiresAt) {
		accessExpiresAt = sess.AbsoluteExpiresAt
	}
	if err = qtx.CreateNativeSessionTokens(ctx, store.CreateNativeSessionTokensParams{
		SessionID: sess.ID, Generation: origin.generation, AccessDigest: accessDigest, RefreshDigest: refreshDigest,
		CreatedAt: now, AccessExpiresAt: accessExpiresAt, Replaces: origin.replaces,
	}); err != nil {
		return nativeTokens{}, fmt.Errorf("create native tokens: %w", err)
	}
	return nativeTokens{
		AccessToken: access, AccessExpiresAt: accessExpiresAt.UTC(), RefreshToken: refresh,
		SessionID: sess.ID, UserID: sess.UserID, SessionExpiresAt: sess.AbsoluteExpiresAt.UTC(),
	}, nil
}

func finishNativeRefresh(ctx context.Context, qtx *store.Queries, sessionID uuid.UUID, now time.Time) error {
	if err := qtx.TouchLastSeenAt(ctx, store.TouchLastSeenAtParams{ID: sessionID, LastSeenAt: now}); err != nil {
		return fmt.Errorf("touch native session: %w", err)
	}
	if err := qtx.ClearExpiredNativeAccessDigests(ctx, store.ClearExpiredNativeAccessDigestsParams{SessionID: sessionID, Now: now}); err != nil {
		return fmt.Errorf("clear expired native access digests: %w", err)
	}
	return nil
}
