package accountapi

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/sharedreview"
	"danny.vn/aboutme/apps/server/internal/sharedreviewapi"
	"danny.vn/aboutme/apps/server/internal/store"
)

type exportReviews struct {
	received        map[uuid.UUID][]sharedreviewapi.ReceivedJSON
	receivedRemoved map[uuid.UUID][]sharedreviewapi.RemovedJSON
	written         []sharedreviewapi.WrittenJSON
	writtenRemoved  []sharedreviewapi.RemovedJSON
	blocks          []sharedreviewapi.BlockJSON
}

func exportReviewsOf(ctx context.Context, q *store.Queries, userID uuid.UUID, resumes []store.ListAccountExportResumesRow, now time.Time) (exportReviews, error) {
	out := exportReviews{
		received:        make(map[uuid.UUID][]sharedreviewapi.ReceivedJSON, len(resumes)),
		receivedRemoved: make(map[uuid.UUID][]sharedreviewapi.RemovedJSON, len(resumes)),
	}
	for _, resume := range resumes {
		received, err := sharedreview.ReceivedTx(ctx, q, userID, resume.ID, now)
		if err != nil {
			return exportReviews{}, fmt.Errorf("read received reviews: %w", err)
		}
		out.received[resume.ID] = sharedreviewapi.Map(received, sharedreviewapi.ReceivedOf)
		removed, err := sharedreview.ReceivedRemovalsTx(ctx, q, userID, resume.ID, now)
		if err != nil {
			return exportReviews{}, fmt.Errorf("read received removals: %w", err)
		}
		out.receivedRemoved[resume.ID] = sharedreviewapi.Map(removed, sharedreviewapi.RemovedOf)
	}
	written, err := sharedreview.WrittenTx(ctx, q, userID, now)
	if err != nil {
		return exportReviews{}, fmt.Errorf("read written reviews: %w", err)
	}
	removed, err := sharedreview.WrittenRemovalsTx(ctx, q, userID, now)
	if err != nil {
		return exportReviews{}, fmt.Errorf("read written removals: %w", err)
	}
	blocks, err := sharedreview.BlocksTx(ctx, q, userID)
	if err != nil {
		return exportReviews{}, fmt.Errorf("read review blocks: %w", err)
	}
	out.written = sharedreviewapi.Map(written, sharedreviewapi.WrittenOf)
	out.writtenRemoved = sharedreviewapi.Map(removed, sharedreviewapi.RemovedOf)
	out.blocks = sharedreviewapi.Map(blocks, sharedreviewapi.BlockOf)
	return out, nil
}
