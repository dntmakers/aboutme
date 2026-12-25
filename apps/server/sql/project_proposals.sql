-- name: GetGrantProjectProposal :one
SELECT * FROM project_proposals
WHERE user_id = sqlc.arg(user_id) AND grant_id = sqlc.arg(grant_id)::uuid AND project_id = sqlc.arg(project_id)
    AND state = 'pending' AND expires_at > sqlc.arg(now);

-- name: GetGrantProjectProposalForUpdate :one
SELECT * FROM project_proposals
WHERE user_id = sqlc.arg(user_id) AND grant_id = sqlc.arg(grant_id)::uuid AND project_id = sqlc.arg(project_id)
    AND state = 'pending'
FOR UPDATE;

-- name: GetProjectProposal :one
SELECT * FROM project_proposals
WHERE id = sqlc.arg(proposal_id) AND project_id = sqlc.arg(project_id) AND user_id = sqlc.arg(user_id);

-- name: GetProjectProposalForUpdate :one
SELECT * FROM project_proposals
WHERE id = sqlc.arg(proposal_id) AND project_id = sqlc.arg(project_id) AND user_id = sqlc.arg(user_id)
FOR UPDATE;

-- name: ListPendingProjectProposals :many
SELECT sqlc.embed(p), (g.id IS NOT NULL AND g.revoked_at IS NULL)::boolean AS connected
FROM project_proposals AS p
LEFT JOIN oauth_grants AS g ON g.id = p.grant_id
WHERE p.user_id = sqlc.arg(user_id) AND p.project_id = sqlc.arg(project_id)
    AND p.state = 'pending' AND p.expires_at > sqlc.arg(now)
ORDER BY p.created_at, p.id;

-- name: ListAccountPendingProjectProposals :many
SELECT * FROM project_proposals
WHERE user_id = sqlc.arg(user_id) AND state = 'pending' AND expires_at > sqlc.arg(now)
ORDER BY project_id, created_at, id;

-- name: ListGrantProjectProposals :many
SELECT * FROM project_proposals
WHERE user_id = sqlc.arg(user_id) AND grant_id = sqlc.arg(grant_id)::uuid
    AND (state = 'pending' OR closed_at > sqlc.arg(outcomes_after)::timestamptz)
ORDER BY created_at DESC, id DESC;

-- name: CountPendingProjectProposals :many
SELECT project_id, count(*) AS proposals
FROM project_proposals
WHERE user_id = sqlc.arg(user_id) AND state = 'pending' AND expires_at > sqlc.arg(now)
GROUP BY project_id;

-- name: InsertProjectProposal :one
INSERT INTO project_proposals (user_id, project_id, grant_id, client_name, kind, base_revision, result, claims, byte_size,
    created_at, updated_at, expires_at)
SELECT p.user_id, p.id, g.id, c.client_name, sqlc.arg(kind)::text, sqlc.arg(base_revision)::bigint,
    sqlc.narg(result)::jsonb, sqlc.narg(claims)::jsonb, sqlc.arg(byte_size)::integer,
    sqlc.arg(created_at)::timestamptz, sqlc.arg(created_at)::timestamptz, sqlc.arg(expires_at)::timestamptz
FROM projects AS p
JOIN oauth_grants AS g ON g.id = sqlc.arg(grant_id)::uuid AND g.user_id = p.user_id
JOIN oauth_clients AS c ON c.id = g.client_id
WHERE p.id = sqlc.arg(project_id) AND p.user_id = sqlc.arg(user_id)
RETURNING *;

-- name: UpdateProjectProposal :one
UPDATE project_proposals
SET kind = sqlc.arg(kind), base_revision = sqlc.arg(base_revision), result = sqlc.narg(result)::jsonb,
    claims = sqlc.narg(claims)::jsonb, byte_size = sqlc.arg(byte_size), sequence = sequence + 1, updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(proposal_id) AND user_id = sqlc.arg(user_id) AND state = 'pending'
RETURNING *;

-- name: DeletePendingProjectProposal :execrows
DELETE FROM project_proposals
WHERE id = sqlc.arg(proposal_id) AND user_id = sqlc.arg(user_id) AND state = 'pending';

-- name: CloseProjectProposal :execrows
UPDATE project_proposals
SET state = sqlc.arg(state), closed_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz,
    result = NULL, claims = NULL, byte_size = 0
WHERE id = sqlc.arg(proposal_id) AND user_id = sqlc.arg(user_id) AND state = 'pending';

-- name: DismissProjectProposals :execrows
UPDATE project_proposals
SET state = 'dismissed', closed_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz,
    result = NULL, claims = NULL, byte_size = 0
WHERE project_id = sqlc.arg(project_id) AND user_id = sqlc.arg(user_id) AND state = 'pending';

-- name: WithdrawProjectProposalsForGrant :execrows
UPDATE project_proposals
SET state = 'withdrawn', closed_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz,
    result = NULL, claims = NULL, byte_size = 0
WHERE grant_id = sqlc.arg(grant_id)::uuid AND user_id = sqlc.arg(user_id) AND state = 'pending';

-- name: ExpireProjectProposalsPage :execrows
WITH due AS (
    SELECT id FROM project_proposals
    WHERE state = 'pending' AND expires_at <= sqlc.arg(now)::timestamptz
    ORDER BY expires_at, id
    LIMIT sqlc.arg(page_limit)
    FOR UPDATE SKIP LOCKED
)
UPDATE project_proposals AS p
SET state = 'expired', closed_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz,
    result = NULL, claims = NULL, byte_size = 0
FROM due
WHERE p.id = due.id;

-- name: DeleteClosedProjectProposalsPage :execrows
WITH doomed AS (
    SELECT id FROM project_proposals
    WHERE closed_at IS NOT NULL AND closed_at <= sqlc.arg(cutoff)::timestamptz
    ORDER BY closed_at, id
    LIMIT LEAST(sqlc.arg(limit_rows)::int, 1000)
    FOR UPDATE SKIP LOCKED
)
DELETE FROM project_proposals AS p
USING doomed
WHERE p.id = doomed.id;

-- name: GetProjectProposalsBacklog :one
WITH due AS (
    SELECT expires_at AS due_at FROM project_proposals
    WHERE state = 'pending' AND expires_at <= sqlc.arg(now)::timestamptz
    UNION ALL
    SELECT closed_at + (sqlc.arg(now)::timestamptz - sqlc.arg(cutoff)::timestamptz) FROM project_proposals
    WHERE closed_at IS NOT NULL AND closed_at <= sqlc.arg(cutoff)::timestamptz
)
SELECT count(*)::bigint AS backlog,
       COALESCE(floor(extract(epoch FROM greatest(sqlc.arg(now)::timestamptz - min(due_at), interval '0 seconds'))), 0)::bigint
           AS oldest_age_seconds
FROM due;
