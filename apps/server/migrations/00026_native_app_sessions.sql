-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE sessions
    ADD COLUMN client text NOT NULL DEFAULT 'browser',
    ALTER COLUMN token_hash DROP NOT NULL,
    ADD CONSTRAINT sessions_client_check CHECK (client IN ('browser', 'native')),
    ADD CONSTRAINT sessions_client_token_check CHECK (
        CASE client
            WHEN 'browser' THEN token_hash IS NOT NULL
            ELSE num_nonnulls(token_hash, rotated_from, rotation_grace_until) = 0
        END
    );

CREATE INDEX sessions_native_unrevoked_idx ON sessions (absolute_expires_at, id)
    WHERE client = 'native' AND revoked_at IS NULL;
CREATE INDEX sessions_native_revoked_idx ON sessions (absolute_expires_at, id)
    WHERE client = 'native' AND revoked_at IS NOT NULL;

CREATE TABLE native_session_tokens (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    session_id uuid NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    generation integer NOT NULL,
    access_digest bytea,
    refresh_digest bytea NOT NULL,
    created_at timestamptz NOT NULL,
    access_expires_at timestamptz NOT NULL,
    used_at timestamptz,
    superseded_at timestamptz,
    replaces uuid,
    CONSTRAINT native_session_tokens_generation_key UNIQUE (session_id, generation),
    CONSTRAINT native_session_tokens_generation_check CHECK (generation BETWEEN 1 AND 10000),
    CONSTRAINT native_session_tokens_current_access_check CHECK (superseded_at IS NOT NULL OR access_digest IS NOT NULL),
    CONSTRAINT native_session_tokens_access_digest_key UNIQUE (access_digest),
    CONSTRAINT native_session_tokens_refresh_digest_key UNIQUE (refresh_digest),
    CONSTRAINT native_session_tokens_access_digest_length_check CHECK (octet_length(access_digest) = 32),
    CONSTRAINT native_session_tokens_refresh_digest_length_check CHECK (octet_length(refresh_digest) = 32),
    CONSTRAINT native_session_tokens_access_lifetime_check CHECK (
        access_expires_at > created_at AND access_expires_at <= created_at + interval '15 minutes'
    ),
    CONSTRAINT native_session_tokens_superseded_used_check CHECK (superseded_at IS NULL OR used_at IS NOT NULL),
    CONSTRAINT native_session_tokens_replaces_self_check CHECK (replaces <> id)
);

CREATE UNIQUE INDEX native_session_tokens_current_key ON native_session_tokens (session_id) WHERE superseded_at IS NULL;
CREATE UNIQUE INDEX native_session_tokens_replaces_key ON native_session_tokens (replaces) WHERE replaces IS NOT NULL;
CREATE INDEX native_session_tokens_superseded_access_idx ON native_session_tokens (session_id)
    WHERE superseded_at IS NOT NULL AND access_digest IS NOT NULL;

CREATE TABLE native_authorization_codes (
    code_digest bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    approved_by uuid NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    purpose text NOT NULL,
    platform text NOT NULL,
    code_challenge text NOT NULL,
    redirect_uri text NOT NULL,
    auth_epoch bigint NOT NULL,
    reauthenticated_at timestamptz NOT NULL,
    second_factor_verified_at timestamptz,
    created_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    consumed_at timestamptz,
    issued_session_id uuid REFERENCES sessions (id) ON DELETE CASCADE,
    CONSTRAINT native_authorization_codes_code_digest_length_check CHECK (octet_length(code_digest) = 32),
    CONSTRAINT native_authorization_codes_purpose_check CHECK (purpose IN ('sign_in', 'reauth')),
    CONSTRAINT native_authorization_codes_platform_check CHECK (platform IN ('ios', 'android')),
    CONSTRAINT native_authorization_codes_code_challenge_check CHECK (code_challenge ~ '^[A-Za-z0-9_-]{43}$'),
    CONSTRAINT native_authorization_codes_redirect_uri_check CHECK (char_length(redirect_uri) BETWEEN 1 AND 2048),
    CONSTRAINT native_authorization_codes_auth_epoch_check CHECK (auth_epoch >= 0),
    CONSTRAINT native_authorization_codes_expiry_check CHECK (expires_at = created_at + interval '60 seconds'),
    CONSTRAINT native_authorization_codes_issued_session_check CHECK (
        issued_session_id IS NULL OR (consumed_at IS NOT NULL AND purpose = 'sign_in')
    )
);

CREATE INDEX native_authorization_codes_user_id_idx ON native_authorization_codes (user_id);
CREATE INDEX native_authorization_codes_approved_by_idx ON native_authorization_codes (approved_by);
CREATE INDEX native_authorization_codes_issued_session_id_idx ON native_authorization_codes (issued_session_id);
CREATE INDEX native_authorization_codes_expires_at_idx ON native_authorization_codes (expires_at);

GRANT SELECT, INSERT, UPDATE, DELETE ON native_session_tokens, native_authorization_codes TO aboutme_app;

-- +goose Down
SET LOCAL lock_timeout = '5s';

DELETE FROM sessions WHERE client = 'native';

DROP TABLE native_authorization_codes;
DROP TABLE native_session_tokens;

DROP INDEX sessions_native_unrevoked_idx, sessions_native_revoked_idx;

ALTER TABLE sessions
    DROP CONSTRAINT sessions_client_token_check,
    DROP CONSTRAINT sessions_client_check,
    ALTER COLUMN token_hash SET NOT NULL,
    DROP COLUMN client;
