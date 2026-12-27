package accountapi

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
	"danny.vn/aboutme/apps/server/internal/track"
)

func exportTracks(ctx context.Context, q *store.Queries, owner uuid.UUID) ([]track.Entry, error) {
	rows, err := q.ListAccountExportTracks(ctx, owner)
	if err != nil {
		return nil, fmt.Errorf("read export tracks: %w", err)
	}
	if len(rows) > track.MaxEntries {
		return nil, errors.New("account export track count exceeds limit")
	}
	entries := make([]track.Entry, len(rows))
	for i, row := range rows {
		if entries[i], err = track.FromRow(row); err != nil {
			return nil, err
		}
	}
	return entries, nil
}
