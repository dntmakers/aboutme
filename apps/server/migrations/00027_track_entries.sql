-- +goose Up
SET LOCAL lock_timeout = '5s';

CREATE TABLE track_entries (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    entry_date date NOT NULL CHECK (entry_date >= DATE '1970-01-01'),
    kind text NOT NULL CHECK (
        kind IN ('learning', 'work', 'project', 'achievement', 'note')
    ),
    title text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 120),
    body text NOT NULL DEFAULT '' CHECK (octet_length(body) <= 8192),
    technologies text[] NOT NULL DEFAULT '{}' CHECK (
        cardinality(technologies) <= 10
    ),
    links jsonb NOT NULL DEFAULT '[]' CHECK (
        jsonb_typeof(links) = 'array' AND jsonb_array_length(links) <= 5
    ),
    project_id uuid REFERENCES projects(id) ON DELETE SET NULL,
    created_by text NOT NULL CHECK (created_by IN ('owner', 'agent')),
    updated_by text NOT NULL CHECK (updated_by IN ('owner', 'agent')),
    byte_size integer NOT NULL CHECK (byte_size BETWEEN 1 AND 16992),
    revision bigint NOT NULL DEFAULT 1 CHECK (revision > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX track_entries_owner_date_idx
    ON track_entries (user_id, entry_date DESC, id DESC);
CREATE INDEX track_entries_project_idx
    ON track_entries (project_id) WHERE project_id IS NOT NULL;
GRANT SELECT, INSERT, UPDATE, DELETE ON track_entries TO aboutme_app;

ALTER TABLE oauth_grants DROP CONSTRAINT oauth_grants_scopes_check;
ALTER TABLE oauth_grants ADD CONSTRAINT oauth_grants_scopes_check CHECK (
    scopes <> '' AND scopes !~ ' $' AND scopes ~ (
        '^(resumes:read( |$))?(resumes:write( |$))?'
        || '(projects:read( |$))?(projects:write( |$))?'
        || '(tracks:read( |$))?(tracks:write( |$))?$'
    )
);

ALTER TABLE oauth_authorization_codes DROP CONSTRAINT oauth_authorization_codes_scopes_check;
ALTER TABLE oauth_authorization_codes ADD CONSTRAINT oauth_authorization_codes_scopes_check CHECK (
    scopes <> '' AND scopes !~ ' $' AND scopes ~ (
        '^(resumes:read( |$))?(resumes:write( |$))?'
        || '(projects:read( |$))?(projects:write( |$))?'
        || '(tracks:read( |$))?(tracks:write( |$))?$'
    )
);

-- +goose Down
SET LOCAL lock_timeout = '5s';

-- +goose StatementBegin
DO $$
BEGIN
    LOCK TABLE oauth_grants, oauth_authorization_codes IN ACCESS EXCLUSIVE MODE;
    IF EXISTS (SELECT 1 FROM oauth_grants WHERE scopes LIKE '%tracks:%')
        OR EXISTS (SELECT 1 FROM oauth_authorization_codes WHERE scopes LIKE '%tracks:%') THEN
        RAISE EXCEPTION 'cannot remove tracks scopes while an OAuth grant or authorization code holds one';
    END IF;
END
$$;
-- +goose StatementEnd

ALTER TABLE oauth_grants DROP CONSTRAINT oauth_grants_scopes_check;
ALTER TABLE oauth_grants ADD CONSTRAINT oauth_grants_scopes_check CHECK (
    scopes = ANY (ARRAY[
        'resumes:read'::text,
        'resumes:write'::text,
        'resumes:read resumes:write'::text,
        'projects:read'::text,
        'resumes:read projects:read'::text,
        'resumes:write projects:read'::text,
        'resumes:read resumes:write projects:read'::text,
        'projects:write'::text,
        'resumes:read projects:write'::text,
        'resumes:write projects:write'::text,
        'resumes:read resumes:write projects:write'::text,
        'projects:read projects:write'::text,
        'resumes:read projects:read projects:write'::text,
        'resumes:write projects:read projects:write'::text,
        'resumes:read resumes:write projects:read projects:write'::text
    ])
);

ALTER TABLE oauth_authorization_codes DROP CONSTRAINT oauth_authorization_codes_scopes_check;
ALTER TABLE oauth_authorization_codes ADD CONSTRAINT oauth_authorization_codes_scopes_check CHECK (
    scopes = ANY (ARRAY[
        'resumes:read'::text,
        'resumes:write'::text,
        'resumes:read resumes:write'::text,
        'projects:read'::text,
        'resumes:read projects:read'::text,
        'resumes:write projects:read'::text,
        'resumes:read resumes:write projects:read'::text,
        'projects:write'::text,
        'resumes:read projects:write'::text,
        'resumes:write projects:write'::text,
        'resumes:read resumes:write projects:write'::text,
        'projects:read projects:write'::text,
        'resumes:read projects:read projects:write'::text,
        'resumes:write projects:read projects:write'::text,
        'resumes:read resumes:write projects:read projects:write'::text
    ])
);

DROP TABLE track_entries;
