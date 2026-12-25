package migrations_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"danny.vn/aboutme/apps/server/migrations"
)

const nativeAppSessionsVersion = 26

func nativeDigest() []byte { return []byte(strings.ReplaceAll(uuid.NewString(), "-", "")) }

func insertBrowserSession(ctx context.Context, t *testing.T, db sqlExecer, userID uuid.UUID) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := db.QueryRow(ctx, `INSERT INTO sessions (user_id, token_hash, csrf_secret, absolute_expires_at)
		VALUES ($1, $2, $3, now() + interval '90 days') RETURNING id`, userID, nativeDigest(), nativeDigest()).Scan(&id); err != nil {
		t.Fatalf("insert browser session: %v", err)
	}
	return id
}

func insertNativeSession(ctx context.Context, t *testing.T, db sqlExecer, userID uuid.UUID) uuid.UUID {
	t.Helper()
	var id uuid.UUID
	if err := db.QueryRow(ctx, `INSERT INTO sessions (user_id, client, csrf_secret, absolute_expires_at)
		VALUES ($1, 'native', $2, now() + interval '90 days') RETURNING id`, userID, nativeDigest()).Scan(&id); err != nil {
		t.Fatalf("insert native session: %v", err)
	}
	return id
}

type nativePairRow struct {
	sessionID    uuid.UUID
	generation   int
	access       []byte
	refresh      []byte
	lifetime     time.Duration
	usedAt       *time.Time
	supersededAt *time.Time
	replaces     *uuid.UUID
}

func defaultNativePair(sessionID uuid.UUID) nativePairRow {
	return nativePairRow{sessionID: sessionID, generation: 1, access: nativeDigest(), refresh: nativeDigest(), lifetime: 15 * time.Minute}
}

func insertNativePair(ctx context.Context, db sqlExecer, row nativePairRow) (uuid.UUID, error) {
	var id uuid.UUID
	created := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	err := db.QueryRow(ctx, `INSERT INTO native_session_tokens
			(session_id, generation, access_digest, refresh_digest, created_at, access_expires_at, used_at, superseded_at, replaces)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		row.sessionID, row.generation, row.access, row.refresh, created, created.Add(row.lifetime), row.usedAt, row.supersededAt, row.replaces).Scan(&id)
	return id, err
}

type nativeCodeRow struct {
	digest     []byte
	userID     uuid.UUID
	approvedBy uuid.UUID
	purpose    string
	platform   string
	challenge  string
	redirect   string
	epoch      int64
	lifetime   time.Duration
	consumedAt *time.Time
	issuedID   *uuid.UUID
}

func defaultNativeCode(userID, approvedBy uuid.UUID) nativeCodeRow {
	return nativeCodeRow{
		digest: nativeDigest(), userID: userID, approvedBy: approvedBy, purpose: "sign_in", platform: "ios",
		challenge: strings.Repeat("A", 43), redirect: "https://aboutme.example/oauth/native/callback", lifetime: time.Minute,
	}
}

func insertNativeCode(ctx context.Context, db sqlExecer, row nativeCodeRow) error {
	created := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	_, err := db.Exec(ctx, `INSERT INTO native_authorization_codes
			(code_digest, user_id, approved_by, purpose, platform, code_challenge, redirect_uri, auth_epoch,
			 reauthenticated_at, created_at, expires_at, consumed_at, issued_session_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9, $10, $11, $12)`,
		row.digest, row.userID, row.approvedBy, row.purpose, row.platform, row.challenge, row.redirect, row.epoch,
		created, created.Add(row.lifetime), row.consumedAt, row.issuedID)
	return err
}

func TestNativeSessions_ClientAndCookieTokenConstraints(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, nativeAppSessionsVersion)
	userID := createTestUser(ctx, t, tx)
	browser := insertBrowserSession(ctx, t, tx, userID)
	var client string
	if err := tx.QueryRow(ctx, `SELECT client FROM sessions WHERE id = $1`, browser).Scan(&client); err != nil || client != "browser" {
		t.Fatalf("default client = %q (%v), want browser", client, err)
	}
	insertNativeSession(ctx, t, tx, userID)

	for name, tc := range map[string]struct {
		columns, values, constraint string
	}{
		"unknown client":               {"client, token_hash", "'desktop', sha256('a')", "sessions_client_check"},
		"browser without a token":      {"client", "'browser'", "sessions_client_token_check"},
		"native with a cookie token":   {"client, token_hash", "'native', sha256('b')", "sessions_client_token_check"},
		"native with a rotation":       {"client, rotated_from", "'native', (SELECT id FROM sessions WHERE client = 'browser' LIMIT 1)", "sessions_client_token_check"},
		"native with a rotation grace": {"client, rotation_grace_until", "'native', now()", "sessions_client_token_check"},
	} {
		err := withSavepoint(ctx, t, tx, func(sp pgx.Tx) error {
			_, insertErr := sp.Exec(ctx, `INSERT INTO sessions (user_id, csrf_secret, absolute_expires_at, `+tc.columns+`)
				VALUES ($1, sha256('c'), now() + interval '1 day', `+tc.values+`)`, userID)
			return insertErr
		})
		t.Run(name, func(t *testing.T) { requireConstraintViolation(t, err, tc.constraint) })
	}
}

func TestNativeSessionTokens_Constraints(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, nativeAppSessionsVersion)
	userID := createTestUser(ctx, t, tx)
	first, second := insertNativeSession(ctx, t, tx, userID), insertNativeSession(ctx, t, tx, userID)
	current := defaultNativePair(first)
	currentID, err := insertNativePair(ctx, tx, current)
	if err != nil {
		t.Fatalf("insert current pair: %v", err)
	}
	at := time.Date(2026, 12, 25, 12, 1, 0, 0, time.UTC)
	successor := defaultNativePair(first)
	successor.generation, successor.usedAt, successor.supersededAt, successor.replaces = 2, &at, &at, &currentID
	if _, err = insertNativePair(ctx, tx, successor); err != nil {
		t.Fatalf("insert superseded pair: %v", err)
	}
	for _, generation := range []int{3, 10000} {
		cleared := defaultNativePair(first)
		cleared.generation, cleared.access, cleared.usedAt, cleared.supersededAt = generation, nil, &at, &at
		if _, err = insertNativePair(ctx, tx, cleared); err != nil {
			t.Fatalf("insert a superseded pair without an access digest: %v", err)
		}
	}

	for name, tc := range map[string]struct {
		mutate     func(*nativePairRow)
		constraint string
	}{
		"second current pair":     {func(r *nativePairRow) { r.sessionID, r.generation = first, 4 }, "native_session_tokens_current_key"},
		"repeated access digest":  {func(r *nativePairRow) { r.access = current.access }, "native_session_tokens_access_digest_key"},
		"repeated refresh digest": {func(r *nativePairRow) { r.refresh = current.refresh }, "native_session_tokens_refresh_digest_key"},
		"short access digest":     {func(r *nativePairRow) { r.access = r.access[:31] }, "native_session_tokens_access_digest_length_check"},
		"long refresh digest":     {func(r *nativePairRow) { r.refresh = append(r.refresh, 0) }, "native_session_tokens_refresh_digest_length_check"},
		"repeated generation":     {func(r *nativePairRow) { r.sessionID = first }, "native_session_tokens_generation_key"},
		"no generation":           {func(r *nativePairRow) { r.generation = 0 }, "native_session_tokens_generation_check"},
		"past the pair limit":     {func(r *nativePairRow) { r.generation = 10001 }, "native_session_tokens_generation_check"},
		"current without access":  {func(r *nativePairRow) { r.access = nil }, "native_session_tokens_current_access_check"},
		"access too long":         {func(r *nativePairRow) { r.lifetime += time.Microsecond }, "native_session_tokens_access_lifetime_check"},
		"access without a life":   {func(r *nativePairRow) { r.lifetime = 0 }, "native_session_tokens_access_lifetime_check"},
		"superseded but not used": {func(r *nativePairRow) { r.supersededAt = &at }, "native_session_tokens_superseded_used_check"},
		"two direct successors":   {func(r *nativePairRow) { r.replaces = &currentID }, "native_session_tokens_replaces_key"},
	} {
		row := defaultNativePair(second)
		tc.mutate(&row)
		err := withSavepoint(ctx, t, tx, func(sp pgx.Tx) error {
			_, insertErr := insertNativePair(ctx, sp, row)
			return insertErr
		})
		t.Run(name, func(t *testing.T) { requireConstraintViolation(t, err, tc.constraint) })
	}
	err = withSavepoint(ctx, t, tx, func(sp pgx.Tx) error {
		_, updateErr := sp.Exec(ctx, `UPDATE native_session_tokens SET replaces = id WHERE id = $1`, currentID)
		return updateErr
	})
	t.Run("replaces itself", func(t *testing.T) { requireConstraintViolation(t, err, "native_session_tokens_replaces_self_check") })

	if _, err = tx.Exec(ctx, `DELETE FROM native_session_tokens WHERE id = $1`, currentID); err != nil {
		t.Fatalf("delete a replaced pair: %v", err)
	}
	var detached int
	if err = tx.QueryRow(ctx, `SELECT count(*) FROM native_session_tokens WHERE session_id = $1 AND access_digest IS NOT NULL AND replaces IS NULL`, first).Scan(&detached); err != nil || detached != 1 {
		t.Fatalf("detached successors = %d (%v), want 1", detached, err)
	}
}

func TestNativeAuthorizationCodes_Constraints(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, nativeAppSessionsVersion)
	userID := createTestUser(ctx, t, tx)
	browser, native := insertBrowserSession(ctx, t, tx, userID), insertNativeSession(ctx, t, tx, userID)
	at := time.Date(2026, 12, 25, 12, 0, 30, 0, time.UTC)
	valid := defaultNativeCode(userID, browser)
	valid.consumedAt, valid.issuedID = &at, &native
	if err := insertNativeCode(ctx, tx, valid); err != nil {
		t.Fatalf("insert consumed code: %v", err)
	}
	for name, tc := range map[string]struct {
		mutate     func(*nativeCodeRow)
		constraint string
	}{
		"repeated digest":           {func(r *nativeCodeRow) { r.digest = valid.digest }, "native_authorization_codes_pkey"},
		"short digest":              {func(r *nativeCodeRow) { r.digest = r.digest[:31] }, "native_authorization_codes_code_digest_length_check"},
		"unknown purpose":           {func(r *nativeCodeRow) { r.purpose = "link" }, "native_authorization_codes_purpose_check"},
		"unknown platform":          {func(r *nativeCodeRow) { r.platform = "web" }, "native_authorization_codes_platform_check"},
		"short challenge":           {func(r *nativeCodeRow) { r.challenge = r.challenge[:42] }, "native_authorization_codes_code_challenge_check"},
		"invalid challenge":         {func(r *nativeCodeRow) { r.challenge = r.challenge[:42] + "+" }, "native_authorization_codes_code_challenge_check"},
		"empty redirect":            {func(r *nativeCodeRow) { r.redirect = "" }, "native_authorization_codes_redirect_uri_check"},
		"long redirect":             {func(r *nativeCodeRow) { r.redirect = strings.Repeat("a", 2049) }, "native_authorization_codes_redirect_uri_check"},
		"negative epoch":            {func(r *nativeCodeRow) { r.epoch = -1 }, "native_authorization_codes_auth_epoch_check"},
		"longer life":               {func(r *nativeCodeRow) { r.lifetime += time.Second }, "native_authorization_codes_expiry_check"},
		"unconsumed with a session": {func(r *nativeCodeRow) { r.issuedID = &native }, "native_authorization_codes_issued_session_check"},
		"reauth with a session": {func(r *nativeCodeRow) {
			r.purpose, r.consumedAt, r.issuedID = "reauth", &at, &native
		}, "native_authorization_codes_issued_session_check"},
	} {
		row := defaultNativeCode(userID, browser)
		tc.mutate(&row)
		err := withSavepoint(ctx, t, tx, func(sp pgx.Tx) error { return insertNativeCode(ctx, sp, row) })
		t.Run(name, func(t *testing.T) { requireConstraintViolation(t, err, tc.constraint) })
	}
}

func nativeRowCounts(ctx context.Context, t *testing.T, db sqlExecer) (tokens, codes int) {
	t.Helper()
	if err := db.QueryRow(ctx, `SELECT (SELECT count(*) FROM native_session_tokens), (SELECT count(*) FROM native_authorization_codes)`).Scan(&tokens, &codes); err != nil {
		t.Fatalf("count native rows: %v", err)
	}
	return tokens, codes
}

func TestNativeRows_CascadeWithTheirSessionsAndAccount(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		statement     string
		tokens, codes int
	}{
		"native session":  {`DELETE FROM sessions WHERE user_id = $1 AND client = 'native'`, 0, 1},
		"browser session": {`DELETE FROM sessions WHERE user_id = $1 AND client = 'browser'`, 1, 0},
		"account":         {`DELETE FROM users WHERE id = $1`, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			tx, ctx := newResumeSchemaTxAt(t, nativeAppSessionsVersion)
			userID := createTestUser(ctx, t, tx)
			browser, native := insertBrowserSession(ctx, t, tx, userID), insertNativeSession(ctx, t, tx, userID)
			if _, err := insertNativePair(ctx, tx, defaultNativePair(native)); err != nil {
				t.Fatal(err)
			}
			at := time.Date(2026, 12, 25, 12, 0, 30, 0, time.UTC)
			issued := defaultNativeCode(userID, browser)
			issued.consumedAt, issued.issuedID = &at, &native
			for _, code := range []nativeCodeRow{defaultNativeCode(userID, browser), issued} {
				if err := insertNativeCode(ctx, tx, code); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := tx.Exec(ctx, tc.statement, userID); err != nil {
				t.Fatal(err)
			}
			if tokens, codes := nativeRowCounts(ctx, t, tx); tokens != tc.tokens || codes != tc.codes {
				t.Fatalf("tokens = %d, codes = %d, want %d and %d", tokens, codes, tc.tokens, tc.codes)
			}
		})
	}
}

func TestNativeAppSessionsMigrationUpDownUp(t *testing.T) {
	t.Parallel()
	dsn := newTestDatabase(t)
	db := openTestDB(t, dsn)
	ctx, cancel := context.WithTimeout(t.Context(), 2*harnessTimeout)
	defer cancel()
	provider, err := migrations.NewProvider(db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.UpTo(ctx, nativeAppSessionsVersion-1); err != nil {
		t.Fatalf("apply earlier migrations: %v", err)
	}
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if closeErr := conn.Close(context.Background()); closeErr != nil {
			t.Error(closeErr)
		}
	})
	userID := createTestUser(ctx, t, conn)
	browser := insertBrowserSession(ctx, t, conn, userID)

	for _, stage := range []string{"first up", "second up"} {
		if _, err = provider.UpTo(ctx, nativeAppSessionsVersion); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		var client string
		if err = conn.QueryRow(ctx, `SELECT client FROM sessions WHERE id = $1`, browser).Scan(&client); err != nil || client != "browser" {
			t.Fatalf("%s: existing session client = %q (%v)", stage, client, err)
		}
		native := insertNativeSession(ctx, t, conn, userID)
		if _, err = insertNativePair(ctx, conn, defaultNativePair(native)); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		if err = insertNativeCode(ctx, conn, defaultNativeCode(userID, browser)); err != nil {
			t.Fatalf("%s: %v", stage, err)
		}
		if stage == "second up" {
			break
		}
		if _, err = provider.DownTo(ctx, nativeAppSessionsVersion-1); err != nil {
			t.Fatalf("down with native rows: %v", err)
		}
		var clean bool
		if err = conn.QueryRow(ctx, `SELECT to_regclass('public.native_session_tokens') IS NULL
			AND to_regclass('public.native_authorization_codes') IS NULL
			AND (SELECT count(*) = 1 AND bool_and(id = $1) FROM sessions)
			AND (SELECT is_nullable = 'NO' FROM information_schema.columns
				WHERE table_schema = 'public' AND table_name = 'sessions' AND column_name = 'token_hash')
			AND NOT EXISTS (SELECT 1 FROM information_schema.columns
				WHERE table_schema = 'public' AND table_name = 'sessions' AND column_name = 'client')`, browser).Scan(&clean); err != nil || !clean {
			t.Fatalf("down left native storage or removed the browser session: %v", err)
		}
	}
}

func TestNativeTables_IndexEveryForeignKey(t *testing.T) {
	t.Parallel()
	tx, ctx := newResumeSchemaTxAt(t, nativeAppSessionsVersion)
	rows, err := tx.Query(ctx, `
		SELECT k.conrelid::regclass::text || '.' || a.attname
		FROM pg_constraint k
		JOIN pg_attribute a ON a.attrelid = k.conrelid AND a.attnum = k.conkey[1]
		WHERE k.contype = 'f' AND k.conrelid IN ('native_session_tokens'::regclass, 'native_authorization_codes'::regclass)
		  AND NOT EXISTS (SELECT 1 FROM pg_index i WHERE i.indrelid = k.conrelid AND i.indkey[0] = k.conkey[1])`)
	if err != nil {
		t.Fatal(err)
	}
	missing, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 0 {
		t.Fatalf("foreign keys without an index: %v", missing)
	}
}
