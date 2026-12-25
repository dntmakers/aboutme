-- +goose Up
SET LOCAL lock_timeout = '5s';

ALTER TABLE resume_proposals
    ADD COLUMN claims jsonb,
    ADD CONSTRAINT resume_proposals_claims_check CHECK (
        claims IS NULL OR (jsonb_typeof(claims) = 'object' AND octet_length(claims::text) <= 1048576)
    );

ALTER TABLE project_proposals
    ADD COLUMN claims jsonb,
    ADD CONSTRAINT project_proposals_claims_check CHECK (
        claims IS NULL OR (jsonb_typeof(claims) = 'object' AND octet_length(claims::text) <= 1048576)
    );

-- +goose Down
SET LOCAL lock_timeout = '5s';

ALTER TABLE resume_proposals DROP COLUMN claims;
ALTER TABLE project_proposals DROP COLUMN claims;
