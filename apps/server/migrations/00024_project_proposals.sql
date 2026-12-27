-- +goose Up
SET LOCAL lock_timeout = '5s';

CREATE TABLE project_proposals (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    project_id uuid NOT NULL,
    grant_id uuid REFERENCES oauth_grants (id) ON DELETE SET NULL,
    client_name text NOT NULL,
    kind text NOT NULL,
    state text NOT NULL DEFAULT 'pending',
    sequence bigint NOT NULL DEFAULT 1,
    base_revision bigint NOT NULL,
    result jsonb,
    byte_size integer NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    closed_at timestamptz,
    CONSTRAINT project_proposals_client_name_check CHECK (char_length(client_name) <= 64),
    CONSTRAINT project_proposals_kind_check CHECK (kind IN ('update', 'delete')),
    CONSTRAINT project_proposals_state_check CHECK (
        state IN ('pending', 'accepted', 'rejected', 'dismissed', 'expired', 'withdrawn')
    ),
    CONSTRAINT project_proposals_sequence_check CHECK (sequence >= 1),
    CONSTRAINT project_proposals_base_revision_check CHECK (base_revision >= 1),
    CONSTRAINT project_proposals_byte_size_check CHECK (byte_size >= 0),
    CONSTRAINT project_proposals_result_check CHECK (
        (result IS NOT NULL) = (state = 'pending' AND kind = 'update')
        AND (result IS NOT NULL OR byte_size = 0)
    ),
    CONSTRAINT project_proposals_expires_at_check CHECK (expires_at > created_at),
    CONSTRAINT project_proposals_closed_at_check CHECK ((state = 'pending') = (closed_at IS NULL))
);

CREATE UNIQUE INDEX project_proposals_pending_grant_project_idx
    ON project_proposals (grant_id, project_id) WHERE state = 'pending';
CREATE INDEX project_proposals_user_project_idx ON project_proposals (user_id, project_id);
CREATE INDEX project_proposals_grant_idx ON project_proposals (grant_id);
CREATE INDEX project_proposals_pending_expires_idx ON project_proposals (expires_at) WHERE state = 'pending';
CREATE INDEX project_proposals_closed_idx ON project_proposals (closed_at) WHERE closed_at IS NOT NULL;

GRANT SELECT, INSERT, UPDATE, DELETE ON project_proposals TO aboutme_app;

-- +goose StatementBegin
CREATE FUNCTION notify_project_proposal() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    changed project_proposals%ROWTYPE;
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.state <> 'pending' THEN
            RETURN NULL;
        END IF;
        changed := OLD;
    ELSE
        changed := NEW;
    END IF;
    PERFORM 1 FROM users WHERE id = changed.user_id;
    IF NOT FOUND THEN
        RETURN NULL;
    END IF;
    PERFORM pg_notify('aboutme_proposal', json_build_object(
        'account_id', changed.user_id,
        'project_id', changed.project_id
    )::text);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER project_proposal_notification
AFTER INSERT OR UPDATE OF state, updated_at OR DELETE ON project_proposals
FOR EACH ROW EXECUTE FUNCTION notify_project_proposal();

-- +goose Down
SET LOCAL lock_timeout = '5s';

DROP TABLE project_proposals;
DROP FUNCTION notify_project_proposal();
