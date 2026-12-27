package privacyretention

import (
	"context"
	"time"

	"danny.vn/aboutme/apps/server/internal/proposal"
	"danny.vn/aboutme/apps/server/internal/store"
)

func retainResumeProposals(ctx context.Context, q *store.Queries, now time.Time, result *Result) error {
	var err error
	result.ResumeProposalsExpired, result.Pages, err = runPages(ctx, result.Pages, func(ctx context.Context, limit int32) (int64, error) {
		row, pageErr := q.ExpireResumeProposalsPage(ctx, store.ExpireResumeProposalsPageParams{Now: now, PageLimit: limit})
		return row.Proposals, pageErr
	})
	if err != nil {
		return err
	}
	cutoff := now.Add(-proposal.OutcomeRetention)
	result.ResumeProposalChangesDeleted, result.Pages, err = runPages(ctx, result.Pages, func(ctx context.Context, limit int32) (int64, error) {
		return q.DeleteDecidedResumeProposalChangesPage(ctx, store.DeleteDecidedResumeProposalChangesPageParams{Cutoff: cutoff, LimitRows: limit})
	})
	if err != nil {
		return err
	}
	result.ResumeProposalsDeleted, result.Pages, err = runPages(ctx, result.Pages, func(ctx context.Context, limit int32) (int64, error) {
		return q.DeleteClosedResumeProposalsPage(ctx, store.DeleteClosedResumeProposalsPageParams{Cutoff: cutoff, LimitRows: limit})
	})
	return err
}

func loadResumeProposalsBacklog(ctx context.Context, q *store.Queries, now time.Time, result *Result) error {
	backlog, err := q.GetResumeProposalsBacklog(ctx, store.GetResumeProposalsBacklogParams{Now: now, Cutoff: now.Add(-proposal.OutcomeRetention)})
	if err != nil {
		return err
	}
	result.ResumeProposalsBacklog = backlog.Backlog
	result.ResumeProposalsOldestSeconds = backlog.OldestAgeSeconds
	return nil
}

func retainProjectProposals(ctx context.Context, q *store.Queries, now time.Time, result *Result) error {
	var err error
	result.ProjectProposalsExpired, result.Pages, err = runPages(ctx, result.Pages, func(ctx context.Context, limit int32) (int64, error) {
		return q.ExpireProjectProposalsPage(ctx, store.ExpireProjectProposalsPageParams{Now: now, PageLimit: limit})
	})
	if err != nil {
		return err
	}
	cutoff := now.Add(-proposal.OutcomeRetention)
	result.ProjectProposalsDeleted, result.Pages, err = runPages(ctx, result.Pages, func(ctx context.Context, limit int32) (int64, error) {
		return q.DeleteClosedProjectProposalsPage(ctx, store.DeleteClosedProjectProposalsPageParams{Cutoff: cutoff, LimitRows: limit})
	})
	return err
}

func loadProjectProposalsBacklog(ctx context.Context, q *store.Queries, now time.Time, result *Result) error {
	backlog, err := q.GetProjectProposalsBacklog(ctx, store.GetProjectProposalsBacklogParams{Now: now, Cutoff: now.Add(-proposal.OutcomeRetention)})
	if err != nil {
		return err
	}
	result.ProjectProposalsBacklog = backlog.Backlog
	result.ProjectProposalsOldestSeconds = backlog.OldestAgeSeconds
	return nil
}
