package proposal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"danny.vn/aboutme/apps/server/internal/store"
)

const (
	MaxProposalBytes  = 1_048_576
	MaxAccountBytes   = 4_194_304
	MaxPendingChanges = 200
	PendingLifetime   = 14 * 24 * time.Hour
	OutcomeRetention  = 7 * 24 * time.Hour
)

var ErrLimit = errors.New("proposal limit reached")

func Size(changes []Change) (int, error) {
	total := 0
	for _, change := range changes {
		raw, err := encode(struct {
			Parts    []Part `json:"parts"`
			Projects []Pin  `json:"projects"`
		}{Parts: nonNil(change.Parts), Projects: nonNil(change.Projects)})
		if err != nil {
			return 0, err
		}
		total += len(raw)
	}
	return total, nil
}

func nonNil[T any](values []T) []T {
	if values == nil {
		return []T{}
	}
	return values
}

func CheckLimits(changes, size int, others int64) error {
	if changes > MaxPendingChanges || size > MaxProposalBytes || others+int64(size) > MaxAccountBytes {
		return ErrLimit
	}
	return nil
}

func AccountBytesTx(ctx context.Context, q *store.Queries, userID uuid.UUID, now time.Time) (int64, error) {
	total, err := q.SumPendingProposalBytes(ctx, store.SumPendingProposalBytesParams{UserID: userID, Now: now})
	if err != nil {
		return 0, fmt.Errorf("proposal: sum pending bytes: %w", err)
	}
	return total, nil
}

func storedBytes(size int) (int32, error) {
	if size < 0 || size > MaxProposalBytes {
		return 0, ErrLimit
	}
	return int32(size), nil
}
