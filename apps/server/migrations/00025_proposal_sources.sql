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

-- +goose StatementBegin
CREATE FUNCTION clear_closed_proposal_claims() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    NEW.claims := NULL;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER resume_proposal_closed_claims
BEFORE INSERT OR UPDATE ON resume_proposals
FOR EACH ROW WHEN (NEW.state <> 'pending') EXECUTE FUNCTION clear_closed_proposal_claims();

CREATE TRIGGER project_proposal_closed_claims
BEFORE INSERT OR UPDATE ON project_proposals
FOR EACH ROW WHEN (NEW.state <> 'pending') EXECUTE FUNCTION clear_closed_proposal_claims();

-- +goose Down
SET LOCAL lock_timeout = '5s';

DROP TRIGGER resume_proposal_closed_claims ON resume_proposals;
DROP TRIGGER project_proposal_closed_claims ON project_proposals;
DROP FUNCTION clear_closed_proposal_claims();
ALTER TABLE resume_proposals DROP COLUMN claims;
ALTER TABLE project_proposals DROP COLUMN claims;
