-- name: LockCanonicalAccountEmail :exec
SELECT pg_advisory_xact_lock(
  hashtextextended('aboutme.email.v1:' || sqlc.arg(email)::text, 0)
);

-- name: ListAccountDeletionResumeSetForUpdate :many
SELECT id, revision
FROM resumes
WHERE user_id = sqlc.arg(user_id)::uuid
ORDER BY id
FOR UPDATE;

-- name: GetAccountDeletionSessionForUpdate :one
SELECT *
FROM sessions
WHERE id = sqlc.arg(id)::uuid
  AND user_id = sqlc.arg(user_id)::uuid
FOR UPDATE;

-- name: InsertAccountDeletedAuditEvent :one
INSERT INTO lifecycle_audit_events (id, kind, occurred_at, media_job_id)
VALUES (sqlc.arg(id)::uuid, 'account_deleted', sqlc.arg(occurred_at)::timestamptz, NULL)
RETURNING *;

-- name: GetAccountDeletedAuditEvent :one
SELECT *
FROM lifecycle_audit_events
WHERE id = sqlc.arg(id)::uuid
  AND kind = 'account_deleted'
  AND media_job_id IS NULL;

-- name: DeleteAccountUser :execrows
DELETE FROM users WHERE id = sqlc.arg(id)::uuid;

-- name: GetResumeOwnerBySlug :one
SELECT id, user_id FROM resumes WHERE slug = sqlc.arg(slug)::text;

-- name: LockAccountDeletionReviews :many
SELECT id FROM resume_reviews
WHERE reviewer_id = sqlc.arg(user_id)::uuid
   OR resume_id IN (SELECT id FROM resumes WHERE user_id = sqlc.arg(user_id)::uuid)
ORDER BY id
FOR UPDATE;

-- name: LockAccountDeletionReviewRemovals :many
SELECT id FROM review_removals
WHERE reviewer_id = sqlc.arg(user_id)::uuid
   OR resume_id IN (SELECT id FROM resumes WHERE user_id = sqlc.arg(user_id)::uuid)
ORDER BY id
FOR UPDATE;

-- name: ListAccountDeletionReviewBlocks :many
SELECT id FROM review_blocks
WHERE owner_id = sqlc.arg(user_id)::uuid OR blocked_id = sqlc.arg(user_id)::uuid
ORDER BY id;

-- name: DeleteAccountReviewBlock :exec
DELETE FROM review_blocks WHERE id = sqlc.arg(id)::uuid;

-- name: GetOperatorReview :one
SELECT * FROM resume_reviews
WHERE id = sqlc.arg(id)::uuid
  AND updated_at > sqlc.arg(standing_after)::timestamptz;

-- name: GetOperatorReviewWriter :one
SELECT reviewer_id FROM resume_reviews AS review
WHERE review.id = sqlc.arg(id)::uuid AND review.updated_at > sqlc.arg(standing_after)::timestamptz
UNION ALL
SELECT removal.reviewer_id FROM review_removals AS removal
WHERE removal.id = sqlc.arg(id)::uuid AND removal.removed_at > sqlc.arg(removed_after)::timestamptz;
