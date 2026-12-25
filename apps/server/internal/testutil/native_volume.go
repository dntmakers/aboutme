package testutil

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func InsertNativeSession(ctx context.Context, t *testing.T, db Execer, userID uuid.UUID, signedInAt time.Time, pairs int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	if _, err := db.Exec(ctx, `INSERT INTO sessions
		(id, user_id, client, csrf_secret, created_at, last_seen_at, reauthenticated_at, absolute_expires_at)
		VALUES ($1, $2, 'native', sha256(uuid_send($1::uuid)), $3, $3, $3, $3::timestamptz + interval '90 days')`, id, userID, signedInAt); err != nil {
		t.Fatalf("insert native session: %v", err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO native_session_tokens
		(id, session_id, generation, access_digest, refresh_digest, created_at, access_expires_at, used_at, superseded_at, replaces)
		SELECT pair.id, $1::uuid, pair.n, CASE WHEN pair.n = $3::int THEN sha256(uuid_send(gen_random_uuid())) END, sha256(uuid_send(gen_random_uuid())),
			$2::timestamptz, $2::timestamptz + interval '15 minutes',
			CASE WHEN pair.n < $3::int THEN $2::timestamptz END, CASE WHEN pair.n < $3::int THEN $2::timestamptz END,
			lag(pair.id) OVER (ORDER BY pair.n)
		FROM (SELECT n, uuidv7() AS id FROM generate_series(1, $3::int) AS n) AS pair`, id, signedInAt, pairs); err != nil {
		t.Fatalf("insert %d native token pairs: %v", pairs, err)
	}
	return id
}
