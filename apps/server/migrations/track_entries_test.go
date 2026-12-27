package migrations_test

import (
	"context"
	"maps"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/migrations"
)

const oauthScopesWithTracks = "resumes:read resumes:write projects:read projects:write tracks:read tracks:write"

func TestTrackEntriesMigrationUpDownUp(t *testing.T) {
	t.Parallel()
	const lastVersionWithoutTracks = 26
	dsn := newTestDatabase(t)
	db, err := migrations.Open(dsn)
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := db.Close(); closeErr != nil {
			t.Errorf("close database: %v", closeErr)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 2*harnessTimeout)
	defer cancel()
	provider, err := migrations.NewProvider(db, migrations.FS)
	if err != nil {
		t.Fatalf("NewProvider() error: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() {
		if closeErr := conn.Close(context.Background()); closeErr != nil {
			t.Errorf("close connection: %v", closeErr)
		}
	})

	if _, err = provider.UpTo(ctx, lastVersionWithoutTracks); err != nil {
		t.Fatalf("UpTo(%d) error: %v", lastVersionWithoutTracks, err)
	}
	original := oauthScopeConstraintDefinitions(ctx, t, conn)
	userID := createTestUser(ctx, t, conn)
	client := insertOAuthClient(ctx, t, conn)
	if _, err = provider.Up(ctx); err != nil {
		t.Fatalf("Up() error: %v", err)
	}

	grant, err := insertOAuthGrantWithScopes(ctx, conn, userID, client, oauthScopesWithTracks)
	if err != nil {
		t.Fatalf("grant holding %q: %v", oauthScopesWithTracks, err)
	}
	code, err := insertOAuthCodeWithScopes(ctx, conn, userID, client, grant, "tracks:write")
	if err != nil {
		t.Fatalf("code holding tracks:write: %v", err)
	}
	unused := insertOAuthClient(ctx, t, conn)
	for _, scopes := range []string{
		"", "tracks:admin", "tracks:write tracks:read", "tracks:read tracks:read", "tracks:read ", " tracks:read",
		"tracks:readtracks:write", "resumes:read  tracks:read", oauthScopesWithTracks + " tracks:write",
	} {
		_, grantErr := insertOAuthGrantWithScopes(ctx, conn, userID, unused, scopes)
		requirePGError(t, grantErr, "oauth_grants_scopes_check")
		_, codeErr := insertOAuthCodeWithScopes(ctx, conn, userID, client, grant, scopes)
		requirePGError(t, codeErr, "oauth_authorization_codes_scopes_check")
	}

	var projectID, entryID uuid.UUID
	if err = conn.QueryRow(ctx, `INSERT INTO projects (user_id, slug, document) VALUES ($1, 'atlas', '{}') RETURNING id`, userID).Scan(&projectID); err != nil {
		t.Fatalf("insert project: %v", err)
	}
	const insert = `INSERT INTO track_entries (user_id, entry_date, kind, title, project_id, created_by, updated_by, byte_size)
		VALUES ($1, $2, $3, $4, $5, 'owner', 'agent', $6) RETURNING id`
	if err = conn.QueryRow(ctx, insert, userID, "2026-01-01", "note", "t", projectID, 1).Scan(&entryID); err != nil {
		t.Fatalf("insert entry: %v", err)
	}
	for _, test := range []struct {
		date, kind, title, constraint string
		size                          int
	}{
		{"1969-12-31", "note", "t", "track_entries_entry_date_check", 1},
		{"2026-01-01", "diary", "t", "track_entries_kind_check", 1},
		{"2026-01-01", "note", "", "track_entries_title_check", 1},
		{"2026-01-01", "note", "t", "track_entries_byte_size_check", 0},
		{"2026-01-01", "note", "t", "track_entries_byte_size_check", 16993},
	} {
		_, insertErr := conn.Exec(ctx, insert, userID, test.date, test.kind, test.title, nil, test.size)
		requirePGError(t, insertErr, test.constraint)
	}
	if _, err = conn.Exec(ctx, `DELETE FROM projects WHERE id = $1`, projectID); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	var cleared bool
	var revision int64
	if err = conn.QueryRow(ctx, `SELECT project_id IS NULL, revision FROM track_entries WHERE id = $1`, entryID).Scan(&cleared, &revision); err != nil || !cleared || revision != 1 {
		t.Fatalf("entry after project deletion: cleared=%t revision=%d err=%v", cleared, revision, err)
	}

	requireRefusedDown := func(stage string) {
		t.Helper()
		if _, downErr := provider.DownTo(ctx, lastVersionWithoutTracks); downErr == nil {
			t.Fatalf("%s: down succeeded, want a refusal while a tracks scope is stored", stage)
		}
		if version, versionErr := provider.GetDBVersion(ctx); versionErr != nil || version <= lastVersionWithoutTracks {
			t.Fatalf("%s: version after refused down = %d, %v", stage, version, versionErr)
		}
	}
	requireRefusedDown("grant and code")
	if _, err = conn.Exec(ctx, `UPDATE oauth_grants SET scopes = 'resumes:read' WHERE id = $1`, grant); err != nil {
		t.Fatalf("narrow grant: %v", err)
	}
	requireRefusedDown("code only")
	if _, err = conn.Exec(ctx, `DELETE FROM oauth_authorization_codes WHERE id = $1`, code); err != nil {
		t.Fatalf("delete code: %v", err)
	}
	if _, err = provider.DownTo(ctx, lastVersionWithoutTracks); err != nil {
		t.Fatalf("DownTo(%d) error: %v", lastVersionWithoutTracks, err)
	}
	if restored := oauthScopeConstraintDefinitions(ctx, t, conn); !maps.Equal(restored, original) {
		t.Fatalf("scope constraints after down = %v, want %v", restored, original)
	}
	var table *string
	if err = conn.QueryRow(ctx, `SELECT to_regclass('public.track_entries')::text`).Scan(&table); err != nil || table != nil {
		t.Fatalf("track_entries after down = %v, %v", table, err)
	}
	if _, err = provider.Up(ctx); err != nil {
		t.Fatalf("Up() after down error: %v", err)
	}
	if _, err = insertOAuthGrantWithScopes(ctx, conn, userID, unused, "tracks:read"); err != nil {
		t.Fatalf("after up again: %v", err)
	}
}
