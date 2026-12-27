package privacyretention

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"danny.vn/aboutme/apps/server/internal/auth"
	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/viewcount"
)

type retentionStep struct {
	name string
	run  func(context.Context) error
}

func (w *Worker) logFailedStep(ctx context.Context, name string, err error) {
	attrs := []any{"step", name}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		attrs = append(attrs, "sqlstate", pgErr.Code)
	}
	w.logger.ErrorContext(ctx, "privacy retention step failed", attrs...)
}

func (w *Worker) retentionSteps(conn *pgxpool.Conn, q *store.Queries, now time.Time, result *Result) []retentionStep {
	paged := func(name string, deleted *int64, page func(context.Context, int32) (int64, error)) retentionStep {
		return retentionStep{name: name, run: func(ctx context.Context) (err error) {
			*deleted, result.Pages, err = runPages(ctx, result.Pages, page)
			return err
		}}
	}
	viewCutoff := viewcount.Date(viewcount.Day(now).AddDate(0, 0, -viewCountDays))
	return []retentionStep{
		paged("session_metadata", &result.SessionMetadataRedacted, func(ctx context.Context, limit int32) (int64, error) {
			return q.RedactSessionMetadataPage(ctx, store.RedactSessionMetadataPageParams{Cutoff: now.Add(sessionRedactionLead), LimitRows: limit})
		}),
		{name: "native_session_tokens", run: func(ctx context.Context) (err error) {
			result.NativeSessionTokensDeleted, result.Pages, err = deleteEndedNativeTokens(ctx, q, now, result.Pages, nativeTokenLimits{pairs: nativeTokenPageSize, sessions: nativeSessionBatch, run: maxNativeTokens})
			return err
		}},
		paged("native_authorization_codes", &result.NativeAuthorizationCodesDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteExpiredNativeAuthorizationCodes(ctx, store.DeleteExpiredNativeAuthorizationCodesParams{Cutoff: now.Add(-auth.NativeCodeRetention), MaxRows: limit})
		}),
		paged("webauthn_ceremonies", &result.WebAuthnCeremoniesDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteExpiredWebAuthnCeremoniesPage(ctx, store.DeleteExpiredWebAuthnCeremoniesPageParams{Cutoff: now, LimitRows: limit})
		}),
		paged("pending_authentications", &result.PendingAuthenticationsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteExpiredPendingAuthenticationsPage(ctx, store.DeleteExpiredPendingAuthenticationsPageParams{Cutoff: now, LimitRows: limit})
		}),
		paged("totp_enrollments", &result.TOTPEnrollmentsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteExpiredTOTPEnrollmentsPage(ctx, store.DeleteExpiredTOTPEnrollmentsPageParams{Cutoff: now, LimitRows: limit})
		}),
		{name: "expired_sessions", run: func(ctx context.Context) (err error) {
			result.ExpiredSessionsDeleted, result.Pages, err = runPagesUntilEmpty(ctx, result.Pages, func(ctx context.Context, limit int32) (int64, error) {
				return q.DeleteExpiredSessionsPage(ctx, store.DeleteExpiredSessionsPageParams{Cutoff: now.Add(-sessionRetention), Now: now, LimitRows: limit})
			})
			return err
		}},
		paged("lifecycle_audit", &result.LifecycleAuditDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteLifecycleAuditPage(ctx, store.DeleteLifecycleAuditPageParams{Cutoff: now.Add(-auditRetention), LimitRows: limit})
		}),
		paged("completed_media_jobs", &result.CompletedMediaJobsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteCompletedMediaJobsPage(ctx, store.DeleteCompletedMediaJobsPageParams{Cutoff: now.Add(-auditRetention), LimitRows: limit})
		}),
		paged("authentication_security_events", &result.AuthenticationSecurityEventsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteAuthenticationSecurityEventsPage(ctx, store.DeleteAuthenticationSecurityEventsPageParams{Cutoff: now.Add(-auditRetention), LimitRows: limit})
		}),
		paged("slug_tombstones", &result.SlugTombstonesDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteExpiredSlugTombstonesPage(ctx, store.DeleteExpiredSlugTombstonesPageParams{Cutoff: now.Add(-slugReservation), LimitRows: limit})
		}),
		paged("project_slug_holds", &result.ProjectSlugHoldsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteExpiredProjectSlugHoldsPage(ctx, store.DeleteExpiredProjectSlugHoldsPageParams{Cutoff: now.Add(-slugReservation), LimitRows: limit})
		}),
		paged("view_count_days", &result.ViewCountDaysDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteOldResumeViewDaysPage(ctx, store.DeleteOldResumeViewDaysPageParams{Cutoff: viewCutoff, LimitRows: limit})
		}),
		paged("share_signal_days", &result.ShareSignalDaysDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteOldResumeShareSignalDaysPage(ctx, store.DeleteOldResumeShareSignalDaysPageParams{Cutoff: viewCutoff, LimitRows: limit})
		}),
		paged("resume_checkpoints", &result.ResumeCheckpointsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteResumeCheckpointsPage(ctx, store.DeleteResumeCheckpointsPageParams{
				Cutoff: now.Add(-checkpointSweepAge), AcceptedVersions: docmigrate.AcceptedVersions(), LimitRows: limit,
			})
		}),
		{name: "resume_proposals", run: func(ctx context.Context) error { return retainResumeProposals(ctx, q, now, result) }},
		{name: "project_proposals", run: func(ctx context.Context) error { return retainProjectProposals(ctx, q, now, result) }},
		paged("resume_reviews", &result.ResumeReviewsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteResumeReviewsPage(ctx, store.DeleteResumeReviewsPageParams{Cutoff: now.Add(-sharedreview.SweepAge), LimitRows: limit})
		}),
		paged("review_removals", &result.ReviewRemovalsDeleted, func(ctx context.Context, limit int32) (int64, error) {
			return q.DeleteReviewRemovalsPage(ctx, store.DeleteReviewRemovalsPageParams{Cutoff: sharedreview.RemovedAfter(now), LimitRows: limit})
		}),
		{name: "oauth_transactions", run: func(ctx context.Context) (err error) {
			result.OAuthTransactionsDeleted, err = q.DeleteExpiredOAuthTransactions(ctx, store.DeleteExpiredOAuthTransactionsParams{Cutoff: now, MaxRows: oauthCleanupBatch})
			return err
		}},
		{name: "oauth_authorization_codes", run: func(ctx context.Context) (err error) {
			result.OAuthAuthorizationCodesDeleted, err = q.DeleteExpiredOAuthAuthorizationCodes(ctx, store.DeleteExpiredOAuthAuthorizationCodesParams{Cutoff: now, LimitRows: oauthCleanupBatch})
			return err
		}},
		{name: "oauth_tokens", run: func(ctx context.Context) (err error) {
			result.OAuthTokensDeleted, err = q.DeleteTerminalOAuthTokens(ctx, store.DeleteTerminalOAuthTokensParams{Cutoff: now, LimitRows: oauthCleanupBatch})
			return err
		}},
		{name: "oauth_clients", run: func(ctx context.Context) error { return deleteIdleOAuthClients(ctx, conn, now, result) }},
		{name: "backlog", run: func(ctx context.Context) error { return w.loadRetentionBacklog(ctx, q, now, result) }},
	}
}
