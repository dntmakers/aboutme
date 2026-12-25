package privacyretention

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/store"
)

func (w *Worker) Retain(ctx context.Context) (result Result, returnErr error) {
	started := time.Now()
	defer func() {
		result.DurationMilliseconds = time.Since(started).Milliseconds()
		w.logResult(ctx, "privacy-retention-sweep", result)
	}()

	runCtx, cancel := context.WithTimeout(ctx, maxRunDuration)
	defer cancel()
	conn, err := w.pool.Acquire(runCtx)
	if err != nil {
		result.Failures = 1
		return result, ErrSweepFailed
	}
	defer conn.Release()
	q := store.New(conn)
	locked, err := q.TryLockPrivacyRetentionSweep(runCtx)
	if err != nil {
		result.Failures = 1
		return result, ErrSweepFailed
	}
	if !locked {
		result.Skipped = 1
		return result, nil
	}
	defer func() {
		if unlockErr := w.unlockRetention(ctx, conn, q); unlockErr != nil {
			result.Successes = 0
			result.Failures = max(result.Failures, 1)
			if returnErr == nil {
				returnErr = ErrSweepFailed
			}
		}
	}()
	if w.hooks.afterRetentionLock != nil {
		w.hooks.afterRetentionLock()
	}

	for _, step := range w.retentionSteps(conn, q, w.now(), &result) {
		stepErr := step.run(runCtx)
		if stepErr == nil {
			continue
		}
		result.Failures++
		w.logFailedStep(ctx, step.name, stepErr)
		if runCtx.Err() != nil || conn.Conn().IsClosed() {
			break
		}
	}
	if result.Failures > 0 {
		return result, ErrSweepFailed
	}
	result.Successes = 1
	return result, nil
}

func runPages(ctx context.Context, pages int64, run func(context.Context, int32) (int64, error)) (total, updatedPages int64, err error) {
	return runPagesOf(ctx, pages, pageSize, maxRowsPerRun, run)
}

func runPagesOf(ctx context.Context, pages int64, size int32, maxRows int64, run func(context.Context, int32) (int64, error)) (total, updatedPages int64, err error) {
	updatedPages = pages
	for total < maxRows {
		count, runErr := run(ctx, size)
		if runErr != nil {
			return total, updatedPages, runErr
		}
		if count == 0 {
			return total, updatedPages, nil
		}
		total += count
		updatedPages++
		if count < int64(size) {
			return total, updatedPages, nil
		}
	}
	return total, updatedPages, nil
}

func runPagesUntilEmpty(ctx context.Context, pages int64, run func(context.Context, int32) (int64, error)) (total, updatedPages int64, err error) {
	updatedPages = pages
	for total < maxRowsPerRun {
		limit := pageSize
		if remaining := maxRowsPerRun - total; remaining < int64(pageSize) {
			limit = int32(remaining)
		}
		count, runErr := run(ctx, limit)
		if runErr != nil {
			return total, updatedPages, runErr
		}
		if count == 0 {
			return total, updatedPages, nil
		}
		total += count
		updatedPages++
	}
	return total, updatedPages, nil
}

func deleteIdleOAuthClients(ctx context.Context, conn *pgxpool.Conn, now time.Time, result *Result) (returnErr error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		rollbackErr := rollbackBounded(ctx, tx)
		if rollbackErr != nil && !errors.Is(rollbackErr, pgx.ErrTxClosed) && returnErr == nil {
			returnErr = rollbackErr
		}
	}()
	txq := store.New(tx)
	ids, err := txq.ListIdleOAuthClientCandidates(ctx, store.ListIdleOAuthClientCandidatesParams{
		IdleBefore: now.Add(-oauthClientIdle), Now: now, LimitRows: oauthCleanupBatch,
	})
	if err != nil {
		return err
	}
	if len(ids) > oauthCleanupBatch {
		return ErrSweepFailed
	}
	if len(ids) > 0 {
		result.OAuthClientsDeleted, err = txq.DeleteOAuthClients(ctx, ids)
		if err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (w *Worker) loadRetentionBacklog(ctx context.Context, q *store.Queries, now time.Time, result *Result) error {
	sessions, err := q.GetSessionMetadataBacklog(ctx, store.GetSessionMetadataBacklogParams{
		Now: now, Cutoff: now.Add(sessionRedactionLead),
	})
	if err != nil {
		return err
	}
	expired, err := q.GetExpiredSessionsBacklog(ctx, store.GetExpiredSessionsBacklogParams{
		Now: now, Cutoff: now.Add(-sessionRetention),
	})
	if err != nil {
		return err
	}
	audits, err := q.GetLifecycleAuditBacklog(ctx, store.GetLifecycleAuditBacklogParams{
		Now: now, Cutoff: now.Add(-auditRetention),
	})
	if err != nil {
		return err
	}
	media, err := q.GetCompletedMediaJobsBacklog(ctx, store.GetCompletedMediaJobsBacklogParams{
		Now: now, Cutoff: now.Add(-auditRetention),
	})
	if err != nil {
		return err
	}
	events, err := q.GetAuthenticationSecurityEventsBacklog(ctx, store.GetAuthenticationSecurityEventsBacklogParams{
		Now: now, Cutoff: now.Add(-auditRetention),
	})
	if err != nil {
		return err
	}
	tombstones, err := q.GetExpiredSlugTombstonesBacklog(ctx, store.GetExpiredSlugTombstonesBacklogParams{
		Now: now, Cutoff: now.Add(-slugReservation),
	})
	if err != nil {
		return err
	}
	checkpoints, err := q.GetResumeCheckpointsBacklog(ctx, store.GetResumeCheckpointsBacklogParams{
		Cutoff: now.Add(-checkpointSweepAge), AcceptedVersions: docmigrate.AcceptedVersions(),
	})
	if err != nil {
		return err
	}
	if err = loadResumeProposalsBacklog(ctx, q, now, result); err != nil {
		return err
	}
	if err = loadProjectProposalsBacklog(ctx, q, now, result); err != nil {
		return err
	}
	reviews, err := q.GetResumeReviewsBacklog(ctx, now.Add(-sharedreview.SweepAge))
	if err != nil {
		return err
	}
	removals, err := q.GetReviewRemovalsBacklog(ctx, sharedreview.RemovedAfter(now))
	if err != nil {
		return err
	}
	result.ReviewRemovalsBacklog = removals.Backlog
	result.ReviewRemovalsOldestSeconds = removals.OldestAgeSeconds
	result.ResumeReviewsBacklog = reviews.Backlog
	result.ResumeReviewsOldestSeconds = reviews.OldestAgeSeconds
	result.ResumeCheckpointsBacklog = checkpoints.Backlog
	result.ResumeCheckpointsOldestSeconds = checkpoints.OldestAgeSeconds
	result.SessionMetadataBacklog = sessions.Backlog
	result.SessionOldestAgeSeconds = sessions.OldestAgeSeconds
	result.ExpiredSessionsBacklog = expired.Backlog
	result.ExpiredSessionsOldestAgeSeconds = expired.OldestAgeSeconds
	result.LifecycleAuditBacklog = audits.Backlog
	result.LifecycleAuditOldestSeconds = audits.OldestAgeSeconds
	result.CompletedMediaJobsBacklog = media.Backlog
	result.CompletedMediaOldestSeconds = media.OldestAgeSeconds
	result.AuthenticationSecurityEventsBacklog = events.Backlog
	result.AuthenticationSecurityEventsOldestSeconds = events.OldestAgeSeconds
	result.SlugTombstonesBacklog = tombstones.Backlog
	result.SlugTombstonesOldestSeconds = tombstones.OldestAgeSeconds
	return nil
}
