-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE resumes ADD COLUMN review_enabled boolean NOT NULL DEFAULT true;

CREATE TABLE resume_proposals (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    resume_id uuid NOT NULL REFERENCES resumes (id) ON DELETE CASCADE,
    grant_id uuid REFERENCES oauth_grants (id) ON DELETE SET NULL,
    client_name text NOT NULL,
    state text NOT NULL DEFAULT 'pending',
    next_sequence bigint NOT NULL DEFAULT 1,
    byte_size integer NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    closed_at timestamptz,
    CONSTRAINT resume_proposals_client_name_check CHECK (char_length(client_name) <= 64),
    CONSTRAINT resume_proposals_state_check CHECK (state IN ('pending', 'decided', 'expired', 'withdrawn')),
    CONSTRAINT resume_proposals_next_sequence_check CHECK (next_sequence >= 1),
    CONSTRAINT resume_proposals_byte_size_check CHECK (byte_size >= 0),
    CONSTRAINT resume_proposals_closed_size_check CHECK (state = 'pending' OR byte_size = 0),
    CONSTRAINT resume_proposals_expires_at_check CHECK (expires_at > created_at),
    CONSTRAINT resume_proposals_closed_at_check CHECK ((state = 'pending') = (closed_at IS NULL))
);

CREATE UNIQUE INDEX resume_proposals_pending_grant_resume_idx
    ON resume_proposals (grant_id, resume_id) WHERE state = 'pending';
CREATE INDEX resume_proposals_resume_created_idx ON resume_proposals (resume_id, created_at);
CREATE INDEX resume_proposals_grant_idx ON resume_proposals (grant_id);
CREATE INDEX resume_proposals_pending_expires_idx ON resume_proposals (expires_at) WHERE state = 'pending';
CREATE INDEX resume_proposals_closed_idx ON resume_proposals (closed_at) WHERE closed_at IS NOT NULL;

CREATE TABLE resume_proposal_changes (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    proposal_id uuid NOT NULL REFERENCES resume_proposals (id) ON DELETE CASCADE,
    sequence bigint NOT NULL,
    state text NOT NULL DEFAULT 'pending',
    part_keys text[] NOT NULL,
    parts jsonb,
    projects jsonb,
    schema_version integer NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    decided_at timestamptz,
    CONSTRAINT resume_proposal_changes_sequence_check CHECK (sequence >= 1),
    CONSTRAINT resume_proposal_changes_state_check CHECK (
        state IN ('pending', 'accepted', 'rejected', 'dismissed', 'expired', 'withdrawn')
    ),
    CONSTRAINT resume_proposal_changes_part_keys_check CHECK (cardinality(part_keys) >= 1),
    CONSTRAINT resume_proposal_changes_schema_version_check CHECK (schema_version >= 1),
    CONSTRAINT resume_proposal_changes_decided_check CHECK (
        num_nonnulls(decided_at) = CASE WHEN state = 'pending' THEN 0 ELSE 1 END
        AND num_nonnulls(parts, projects) = CASE WHEN state = 'pending' THEN 2 ELSE 0 END
    ),
    CONSTRAINT resume_proposal_changes_proposal_sequence_key UNIQUE (proposal_id, sequence)
);

CREATE INDEX resume_proposal_changes_decided_idx
    ON resume_proposal_changes (decided_at) WHERE decided_at IS NOT NULL;

GRANT SELECT, INSERT, UPDATE, DELETE ON resume_proposals, resume_proposal_changes TO aboutme_app;

-- +goose StatementBegin
CREATE FUNCTION notify_resume_proposal() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    changed resume_proposals%ROWTYPE;
    owner_id uuid;
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.state <> 'pending' THEN
            RETURN NULL;
        END IF;
        changed := OLD;
    ELSE
        changed := NEW;
    END IF;
    SELECT user_id INTO owner_id FROM resumes WHERE id = changed.resume_id;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;
    PERFORM pg_notify('aboutme_proposal', json_build_object(
        'account_id', owner_id,
        'resume_id', changed.resume_id
    )::text);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER resume_proposal_notification
AFTER INSERT OR UPDATE OF state, updated_at OR DELETE ON resume_proposals
FOR EACH ROW EXECUTE FUNCTION notify_resume_proposal();

-- +goose Down
SET LOCAL lock_timeout = '5s';

DROP TABLE resume_proposal_changes;
DROP TABLE resume_proposals;
DROP FUNCTION notify_resume_proposal();

ALTER TABLE resumes DROP COLUMN review_enabled;
