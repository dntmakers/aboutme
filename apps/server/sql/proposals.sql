-- name: GetGrantResumeProposalForUpdate :one
SELECT p.*
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.grant_id = sqlc.arg(grant_id)::uuid AND r.id = sqlc.arg(resume_id) AND p.state = 'pending'
FOR UPDATE OF p;

-- name: GetGrantResumeProposal :one
SELECT p.*
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.grant_id = sqlc.arg(grant_id)::uuid AND r.id = sqlc.arg(resume_id) AND p.state = 'pending'
    AND p.expires_at > sqlc.arg(now);

-- name: GetResumeProposalForUpdate :one
SELECT p.*
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.id = sqlc.arg(proposal_id) AND r.id = sqlc.arg(resume_id)
FOR UPDATE OF p;

-- name: ListPendingResumeProposals :many
SELECT sqlc.embed(p), (g.id IS NOT NULL AND g.revoked_at IS NULL)::boolean AS connected
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
LEFT JOIN oauth_grants AS g ON g.id = p.grant_id
WHERE r.id = sqlc.arg(resume_id) AND p.state = 'pending' AND p.expires_at > sqlc.arg(now)
ORDER BY p.created_at, p.id;

-- name: ListAccountPendingResumeProposals :many
SELECT p.*
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.state = 'pending' AND p.expires_at > sqlc.arg(now)
ORDER BY p.resume_id, p.created_at, p.id;

-- name: ListGrantResumeProposals :many
SELECT p.*
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.grant_id = sqlc.arg(grant_id)::uuid
    AND (p.state = 'pending' OR p.closed_at > sqlc.arg(outcomes_after)::timestamptz)
ORDER BY p.created_at DESC, p.id DESC;

-- name: ListPendingResumeProposalChanges :many
SELECT c.*
FROM resume_proposal_changes AS c
JOIN resume_proposals AS p ON p.id = c.proposal_id
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE c.proposal_id = ANY(sqlc.arg(proposal_ids)::uuid[]) AND c.state = 'pending'
ORDER BY c.created_at, c.id;

-- name: ListResumeProposalChanges :many
SELECT c.*
FROM resume_proposal_changes AS c
JOIN resume_proposals AS p ON p.id = c.proposal_id
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE c.proposal_id = ANY(sqlc.arg(proposal_ids)::uuid[])
    AND (c.state = 'pending' OR c.decided_at > sqlc.arg(outcomes_after)::timestamptz)
ORDER BY c.created_at, c.id;

-- name: CountPendingResumeProposalChanges :many
SELECT p.resume_id, count(*) AS changes
FROM resume_proposal_changes AS c
JOIN resume_proposals AS p ON p.id = c.proposal_id
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE c.state = 'pending' AND p.state = 'pending' AND p.expires_at > sqlc.arg(now)
    AND (sqlc.narg(grant_id)::uuid IS NULL OR p.grant_id = sqlc.narg(grant_id)::uuid)
GROUP BY p.resume_id;

-- name: SumPendingProposalBytes :one
SELECT ((
    SELECT coalesce(sum(p.byte_size), 0)
    FROM resume_proposals AS p
    JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
    WHERE p.state = 'pending' AND p.expires_at > sqlc.arg(now)
) + (
    SELECT coalesce(sum(l.byte_size), 0)
    FROM project_proposals AS l
    WHERE l.user_id = sqlc.arg(user_id) AND l.state = 'pending' AND l.expires_at > sqlc.arg(now)
))::bigint AS bytes;

-- name: InsertResumeProposal :one
INSERT INTO resume_proposals (resume_id, grant_id, client_name, next_sequence, byte_size, claims, created_at, updated_at, expires_at)
SELECT r.id, g.id, c.client_name, sqlc.arg(next_sequence)::bigint, sqlc.arg(byte_size)::integer, sqlc.narg(claims)::jsonb,
    sqlc.arg(created_at)::timestamptz, sqlc.arg(created_at)::timestamptz, sqlc.arg(expires_at)::timestamptz
FROM resumes AS r
JOIN oauth_grants AS g ON g.id = sqlc.arg(grant_id)::uuid AND g.user_id = r.user_id
JOIN oauth_clients AS c ON c.id = g.client_id
WHERE r.id = sqlc.arg(resume_id) AND r.user_id = sqlc.arg(user_id)
RETURNING *;

-- name: UpdateResumeProposal :execrows
UPDATE resume_proposals AS p
SET next_sequence = sqlc.arg(next_sequence), byte_size = sqlc.arg(byte_size), claims = sqlc.narg(claims)::jsonb,
    updated_at = sqlc.arg(updated_at)
FROM resumes AS r
WHERE r.id = p.resume_id AND r.user_id = sqlc.arg(user_id) AND p.id = sqlc.arg(proposal_id) AND p.state = 'pending';

-- name: InsertResumeProposalChange :one
INSERT INTO resume_proposal_changes (proposal_id, sequence, part_keys, parts, projects, schema_version, created_at, updated_at)
SELECT p.id, sqlc.arg(sequence)::bigint, sqlc.arg(part_keys)::text[], sqlc.arg(parts)::jsonb, sqlc.arg(projects)::jsonb,
    sqlc.arg(schema_version)::integer, sqlc.arg(created_at)::timestamptz, sqlc.arg(updated_at)::timestamptz
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.id = sqlc.arg(proposal_id) AND p.state = 'pending'
RETURNING id;

-- name: UpdateResumeProposalChange :execrows
UPDATE resume_proposal_changes AS c
SET sequence = sqlc.arg(sequence), part_keys = sqlc.arg(part_keys)::text[], parts = sqlc.arg(parts)::jsonb,
    projects = sqlc.arg(projects)::jsonb, updated_at = sqlc.arg(updated_at)
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.id = c.proposal_id AND p.id = sqlc.arg(proposal_id) AND c.id = sqlc.arg(change_id) AND c.state = 'pending';

-- name: DeleteResumeProposalChanges :execrows
DELETE FROM resume_proposal_changes AS c
USING resume_proposals AS p, resumes AS r
WHERE p.id = c.proposal_id AND r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
    AND p.id = sqlc.arg(proposal_id) AND c.id = ANY(sqlc.arg(change_ids)::uuid[]) AND c.state = 'pending';

-- name: DecideResumeProposalChanges :execrows
UPDATE resume_proposal_changes AS c
SET state = sqlc.arg(state), decided_at = sqlc.arg(decided_at)::timestamptz, parts = NULL, projects = NULL
FROM resume_proposals AS p
JOIN resumes AS r ON r.id = p.resume_id AND r.user_id = sqlc.arg(user_id)
WHERE p.id = c.proposal_id AND p.id = sqlc.arg(proposal_id) AND c.id = ANY(sqlc.arg(change_ids)::uuid[])
    AND c.state = 'pending';

-- name: FinishResumeProposal :execrows
UPDATE resume_proposals AS p
SET state = 'decided', closed_at = sqlc.arg(closed_at)::timestamptz, updated_at = sqlc.arg(closed_at)::timestamptz,
    byte_size = 0, claims = NULL
FROM resumes AS r
WHERE r.id = p.resume_id AND r.user_id = sqlc.arg(user_id) AND p.id = sqlc.arg(proposal_id) AND p.state = 'pending'
    AND EXISTS (SELECT 1 FROM resume_proposal_changes AS c WHERE c.proposal_id = p.id)
    AND NOT EXISTS (SELECT 1 FROM resume_proposal_changes AS c WHERE c.proposal_id = p.id AND c.state = 'pending');

-- name: DeleteEmptyResumeProposal :execrows
DELETE FROM resume_proposals AS p
USING resumes AS r
WHERE r.id = p.resume_id AND r.user_id = sqlc.arg(user_id) AND p.id = sqlc.arg(proposal_id)
    AND NOT EXISTS (SELECT 1 FROM resume_proposal_changes AS c WHERE c.proposal_id = p.id);

-- name: ExpireResumeProposal :execrows
WITH closed AS (
    UPDATE resume_proposals AS p
    SET state = 'expired', closed_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz, byte_size = 0, claims = NULL
    FROM resumes AS r
    WHERE r.id = p.resume_id AND r.user_id = sqlc.arg(user_id) AND p.id = sqlc.arg(proposal_id)
        AND p.state = 'pending' AND p.expires_at <= sqlc.arg(now)::timestamptz
    RETURNING p.id
)
UPDATE resume_proposal_changes AS c
SET state = 'expired', decided_at = sqlc.arg(now)::timestamptz, parts = NULL, projects = NULL
FROM closed
WHERE c.proposal_id = closed.id AND c.state = 'pending';

-- name: ExpireResumeProposalsPage :one
WITH due AS (
    SELECT id FROM resume_proposals
    WHERE state = 'pending' AND expires_at <= sqlc.arg(now)::timestamptz
    ORDER BY expires_at, id
    LIMIT sqlc.arg(page_limit)
    FOR UPDATE SKIP LOCKED
), closed AS (
    UPDATE resume_proposals AS p
    SET state = 'expired', closed_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz, byte_size = 0, claims = NULL
    FROM due
    WHERE p.id = due.id
    RETURNING p.id
), cleared AS (
    UPDATE resume_proposal_changes AS c
    SET state = 'expired', decided_at = sqlc.arg(now)::timestamptz, parts = NULL, projects = NULL
    FROM closed
    WHERE c.proposal_id = closed.id AND c.state = 'pending'
    RETURNING c.id
)
SELECT (SELECT count(*) FROM closed)::bigint AS proposals, (SELECT count(*) FROM cleared)::bigint AS changes;

-- name: WithdrawResumeProposalsForGrant :one
WITH closed AS (
    UPDATE resume_proposals AS p
    SET state = 'withdrawn', closed_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz, byte_size = 0, claims = NULL
    FROM resumes AS r
    WHERE r.id = p.resume_id AND r.user_id = sqlc.arg(user_id) AND p.grant_id = sqlc.arg(grant_id)::uuid
        AND p.state = 'pending'
    RETURNING p.id
), cleared AS (
    UPDATE resume_proposal_changes AS c
    SET state = 'withdrawn', decided_at = sqlc.arg(now)::timestamptz, parts = NULL, projects = NULL
    FROM closed
    WHERE c.proposal_id = closed.id AND c.state = 'pending'
)
SELECT count(*)::bigint AS proposals FROM closed;

-- name: ListProjectRevisions :many
SELECT id, revision FROM projects
WHERE user_id = sqlc.arg(user_id) AND id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteDecidedResumeProposalChangesPage :execrows
WITH doomed AS (
    SELECT id FROM resume_proposal_changes
    WHERE decided_at IS NOT NULL AND decided_at <= sqlc.arg(cutoff)::timestamptz
    ORDER BY decided_at, id
    LIMIT LEAST(sqlc.arg(limit_rows)::int, 1000)
    FOR UPDATE SKIP LOCKED
)
DELETE FROM resume_proposal_changes AS c
USING doomed
WHERE c.id = doomed.id;

-- name: DeleteClosedResumeProposalsPage :execrows
WITH doomed AS (
    SELECT id FROM resume_proposals
    WHERE closed_at IS NOT NULL AND closed_at <= sqlc.arg(cutoff)::timestamptz
    ORDER BY closed_at, id
    LIMIT LEAST(sqlc.arg(limit_rows)::int, 1000)
    FOR UPDATE SKIP LOCKED
)
DELETE FROM resume_proposals AS p
USING doomed
WHERE p.id = doomed.id;

-- name: GetResumeProposalsBacklog :one
WITH due AS (
    SELECT expires_at AS due_at FROM resume_proposals
    WHERE state = 'pending' AND expires_at <= sqlc.arg(now)::timestamptz
    UNION ALL
    SELECT decided_at + (sqlc.arg(now)::timestamptz - sqlc.arg(cutoff)::timestamptz) FROM resume_proposal_changes
    WHERE decided_at IS NOT NULL AND decided_at <= sqlc.arg(cutoff)::timestamptz
    UNION ALL
    SELECT closed_at + (sqlc.arg(now)::timestamptz - sqlc.arg(cutoff)::timestamptz) FROM resume_proposals
    WHERE closed_at IS NOT NULL AND closed_at <= sqlc.arg(cutoff)::timestamptz
)
SELECT count(*)::bigint AS backlog,
       COALESCE(floor(extract(epoch FROM greatest(sqlc.arg(now)::timestamptz - min(due_at), interval '0 seconds'))), 0)::bigint
           AS oldest_age_seconds
FROM due;
