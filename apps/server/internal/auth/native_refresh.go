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
	if allowed, retryAfter := s.native.refreshes.Admit(s.sessionMgr.now(), owner.SessionID.String()); !allowed {
		return nativeTokens{}, &nativeRateLimitedError{retryAfterSeconds: retryAfter}
	}

	var issued nativeTokens
	ended := false
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)
		user, lockErr := lockAccountUser(ctx, qtx, owner.UserID)
		if lockErr != nil {
			return lockErr
		}
		sess, now, lockErr := lockCallerSessionAt(ctx, qtx, user, owner.SessionID, s.sessionMgr.now)
		if lockErr != nil {
			return lockErr
		}
		if !now.Before(sess.AbsoluteExpiresAt) {
			return ErrSessionInvalid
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
		reused, readErr := makeNativePairReplaceable(ctx, qtx, presented, now)
		if readErr != nil {
			return readErr
		}
		if reused {
			ended = true
			return s.endNativeSession(ctx, qtx, user.ID, sess.ID, now)
		}
		var issueErr error
		issued, issueErr = issueNativePair(ctx, qtx, sess, &presented.ID, now)
		if issueErr != nil {
			return issueErr
		}
		return finishNativeRefresh(ctx, qtx, sess.ID, presented.ID, now)
	})
	if errors.Is(err, ErrSessionInvalid) || (err == nil && ended) {
		return nativeTokens{}, errNativeSessionEnded
	}
	if err != nil {
		return nativeTokens{}, err
	}
	return issued, nil
}

func makeNativePairReplaceable(ctx context.Context, qtx *store.Queries, presented store.NativeSessionToken, now time.Time) (reused bool, err error) {
	if presented.SupersededAt == nil {
		if err = qtx.SupersedeNativeSessionTokens(ctx, store.SupersedeNativeSessionTokensParams{ID: presented.ID, Now: now}); err != nil {
			return false, fmt.Errorf("supersede native tokens: %w", err)
		}
		return false, nil
	}
	successor, err := qtx.GetNativeSessionTokensSuccessorForUpdate(ctx, presented.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock native successor: %w", err)
	}
	if successor.UsedAt != nil {
		return true, nil
	}
	if err = qtx.DeleteNativeSessionTokens(ctx, successor.ID); err != nil {
		return false, fmt.Errorf("delete unused native successor: %w", err)
	}
	return false, nil
}

func issueNativePair(ctx context.Context, qtx *store.Queries, sess store.Session, replaces *uuid.UUID, now time.Time) (nativeTokens, error) {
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
		SessionID: sess.ID, AccessDigest: accessDigest, RefreshDigest: refreshDigest,
		CreatedAt: now, AccessExpiresAt: accessExpiresAt, Replaces: replaces,
	}); err != nil {
		return nativeTokens{}, fmt.Errorf("create native tokens: %w", err)
	}
	return nativeTokens{
		AccessToken: access, AccessExpiresAt: accessExpiresAt.UTC(), RefreshToken: refresh,
		SessionID: sess.ID, UserID: sess.UserID, SessionExpiresAt: sess.AbsoluteExpiresAt.UTC(),
	}, nil
}

func finishNativeRefresh(ctx context.Context, qtx *store.Queries, sessionID, presentedID uuid.UUID, now time.Time) error {
	if err := qtx.TouchLastSeenAt(ctx, store.TouchLastSeenAtParams{ID: sessionID, LastSeenAt: now}); err != nil {
		return fmt.Errorf("touch native session: %w", err)
	}
	if _, err := qtx.DeleteSupersededNativeSessionTokens(ctx, store.DeleteSupersededNativeSessionTokensParams{
		SessionID: sessionID, PresentedID: presentedID, Cutoff: now.Add(-nativeSupersededRetention), MaxRows: nativeCleanupBatch,
	}); err != nil {
		return fmt.Errorf("delete superseded native tokens: %w", err)
	}
	return nil
}
