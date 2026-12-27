package resume

import (
	"context"

	"github.com/google/uuid"

	schema "danny.vn/aboutme/packages/schema/gen/go"

	"danny.vn/aboutme/apps/server/internal/resume/docmigrate"
	"danny.vn/aboutme/apps/server/internal/store"
)

func CheckWriteTx(ctx context.Context, qtx *store.Queries, userID uuid.UUID, title string, lng *string, doc schema.Resume) (schema.Resume, error) {
	if err := validateTitle(title); err != nil {
		return schema.Resume{}, err
	}
	if err := validateLng(lng); err != nil {
		return schema.Resume{}, err
	}
	doc.SchemaVersion = int64(docmigrate.CurrentVersion)
	if err := ValidateForStore(doc); err != nil {
		return schema.Resume{}, err
	}
	if err := checkProjectLinksTx(ctx, qtx, userID, doc); err != nil {
		return schema.Resume{}, err
	}
	return doc, nil
}
