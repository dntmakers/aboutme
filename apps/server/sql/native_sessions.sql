-- name: CreateNativeAuthorizationCode :exec
INSERT INTO native_authorization_codes (
    code_digest, user_id, approved_by, purpose, platform, code_challenge, redirect_uri,
    auth_epoch, reauthenticated_at, second_factor_verified_at, created_at, expires_at
) VALUES (
    sqlc.arg(code_digest), sqlc.arg(user_id), sqlc.arg(approved_by), sqlc.arg(purpose), sqlc.arg(platform),
    sqlc.arg(code_challenge), sqlc.arg(redirect_uri), sqlc.arg(auth_epoch), sqlc.arg(reauthenticated_at),
    sqlc.arg(second_factor_verified_at), sqlc.arg(created_at)::timestamptz,
    sqlc.arg(created_at)::timestamptz + interval '60 seconds'
);

-- name: DeleteExpiredNativeAuthorizationCodes :execrows
DELETE FROM native_authorization_codes
WHERE code_digest IN (
    SELECT expired.code_digest FROM native_authorization_codes AS expired
    WHERE expired.expires_at < sqlc.arg(cutoff)::timestamptz
    ORDER BY expired.expires_at
    LIMIT sqlc.arg(max_rows)
    FOR UPDATE SKIP LOCKED
);

-- name: GetNativeAuthorizationCode :one
SELECT * FROM native_authorization_codes WHERE code_digest = sqlc.arg(code_digest);

-- name: GetNativeAuthorizationCodeForUpdate :one
SELECT * FROM native_authorization_codes WHERE code_digest = sqlc.arg(code_digest) FOR UPDATE;

-- name: ConsumeNativeAuthorizationCode :exec
UPDATE native_authorization_codes
SET consumed_at = sqlc.arg(consumed_at)::timestamptz
WHERE code_digest = sqlc.arg(code_digest) AND consumed_at IS NULL;

-- name: SetNativeAuthorizationCodeSession :exec
UPDATE native_authorization_codes
SET issued_session_id = sqlc.arg(issued_session_id)::uuid
WHERE code_digest = sqlc.arg(code_digest);

-- name: CreateNativeSession :one
INSERT INTO sessions (
    user_id, client, csrf_secret, created_at, last_seen_at, reauthenticated_at,
    absolute_expires_at, ua, ip, auth_epoch, second_factor_verified_at
) VALUES (
    sqlc.arg(user_id), 'native', sqlc.arg(csrf_secret), sqlc.arg(created_at), sqlc.arg(created_at),
    sqlc.arg(reauthenticated_at), sqlc.arg(absolute_expires_at), sqlc.arg(ua), sqlc.arg(ip),
    sqlc.arg(auth_epoch), sqlc.arg(second_factor_verified_at)
) RETURNING *;

-- name: RevokeLeastRecentNativeSessions :execrows
UPDATE sessions
SET revoked_at = sqlc.arg(now)::timestamptz
WHERE id IN (
    SELECT live.id FROM sessions AS live
    WHERE live.user_id = sqlc.arg(user_id)
      AND live.client = 'native'
      AND live.revoked_at IS NULL
      AND live.last_seen_at >= sqlc.arg(idle_cutoff)::timestamptz
      AND live.absolute_expires_at >= sqlc.arg(now)::timestamptz
    ORDER BY live.last_seen_at DESC, live.id DESC
    OFFSET sqlc.arg(keep)::integer
)
  AND revoked_at IS NULL;

-- name: RevokeNativeSessionsPage :execrows
UPDATE sessions
SET revoked_at = sqlc.arg(now)::timestamptz
WHERE id = ANY (ARRAY(
    SELECT live.id FROM sessions AS live
    WHERE live.client = 'native'
      AND live.revoked_at IS NULL
      AND live.absolute_expires_at > sqlc.arg(now)::timestamptz
    ORDER BY live.absolute_expires_at, live.id
    LIMIT sqlc.arg(limit_rows)
    FOR UPDATE SKIP LOCKED
));

-- name: HasUnrevokedNativeSession :one
SELECT count(*) > 0 FROM (
    SELECT id FROM sessions
    WHERE client = 'native' AND revoked_at IS NULL AND absolute_expires_at > sqlc.arg(now)::timestamptz
    ORDER BY absolute_expires_at, id
    LIMIT 1
) AS unrevoked;

-- name: SetNativeSessionProofs :one
UPDATE sessions
SET reauthenticated_at = sqlc.arg(reauthenticated_at),
    second_factor_verified_at = sqlc.arg(second_factor_verified_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND client = 'native' AND revoked_at IS NULL
RETURNING *;

-- name: GetNativeSessionByAccessDigest :one
SELECT sqlc.embed(tokens), sqlc.embed(sessions)
FROM native_session_tokens AS tokens
JOIN sessions ON sessions.id = tokens.session_id
JOIN users ON users.id = sessions.user_id AND users.auth_epoch = sessions.auth_epoch
WHERE tokens.access_digest = sqlc.arg(access_digest) AND sessions.client = 'native';

-- name: MarkNativeSessionTokensUsed :one
UPDATE native_session_tokens
SET used_at = COALESCE(used_at, sqlc.arg(used_at)::timestamptz)
WHERE id = sqlc.arg(id) AND access_digest IS NOT NULL
RETURNING id;

-- name: GetNativeRefreshOwner :one
SELECT sessions.id AS session_id, sessions.user_id
FROM native_session_tokens AS tokens
JOIN sessions ON sessions.id = tokens.session_id
WHERE tokens.refresh_digest = sqlc.arg(refresh_digest);

-- name: GetNativeSessionTokensForUpdate :one
SELECT * FROM native_session_tokens
WHERE refresh_digest = sqlc.arg(refresh_digest) AND session_id = sqlc.arg(session_id)
FOR UPDATE;

-- name: GetNativeSessionTokensSuccessorForUpdate :one
SELECT * FROM native_session_tokens WHERE replaces = sqlc.arg(id)::uuid FOR UPDATE;

-- name: CreateNativeSessionTokens :exec
INSERT INTO native_session_tokens (
    session_id, generation, access_digest, refresh_digest, created_at, access_expires_at, replaces
) VALUES (
    sqlc.arg(session_id), sqlc.arg(generation), sqlc.arg(access_digest), sqlc.arg(refresh_digest),
    sqlc.arg(created_at), sqlc.arg(access_expires_at), sqlc.arg(replaces)
);

-- name: SupersedeNativeSessionTokens :exec
UPDATE native_session_tokens
SET used_at = COALESCE(used_at, sqlc.arg(now)::timestamptz),
    superseded_at = sqlc.arg(now)::timestamptz
WHERE id = sqlc.arg(id) AND superseded_at IS NULL;

-- name: RetireNativeSessionTokens :exec
UPDATE native_session_tokens
SET used_at = sqlc.arg(now)::timestamptz,
    superseded_at = sqlc.arg(now)::timestamptz,
    access_digest = NULL,
    replaces = NULL
WHERE id = sqlc.arg(id) AND superseded_at IS NULL AND used_at IS NULL;

-- name: ClearExpiredNativeAccessDigests :exec
UPDATE native_session_tokens
SET access_digest = NULL
WHERE session_id = sqlc.arg(session_id)
  AND superseded_at IS NOT NULL
  AND access_digest IS NOT NULL
  AND access_expires_at <= sqlc.arg(now)::timestamptz;
