-- name: LockReviewUsers :many
SELECT id FROM users
WHERE id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY id
FOR NO KEY UPDATE;

-- name: LockReviewResumeBySlug :one
SELECT * FROM resumes
WHERE slug = sqlc.arg(slug)::text
FOR NO KEY UPDATE;

-- name: GetReviewTargetResume :one
SELECT id, user_id,
       (live AND NOT sign_in_to_view AND reviews_enabled IS TRUE)::boolean AS reviews_open
FROM resumes
WHERE slug = sqlc.arg(slug)::text;

-- name: HasReviewBlock :one
SELECT EXISTS (
    SELECT 1 FROM review_blocks
    WHERE owner_id = sqlc.arg(owner_id)::uuid
      AND blocked_id = sqlc.arg(blocked_id)::uuid
);

-- name: LockReviewByWriter :one
SELECT * FROM resume_reviews
WHERE resume_id = sqlc.arg(resume_id)::uuid
  AND reviewer_id = sqlc.arg(reviewer_id)::uuid
FOR UPDATE;

-- name: CountReviewsOfResume :one
SELECT count(*)::bigint FROM resume_reviews
WHERE resume_id = sqlc.arg(resume_id)::uuid
  AND updated_at > sqlc.arg(standing_after)::timestamptz;

-- name: CountReviewsByWriter :one
SELECT count(*)::bigint AS standing,
       (count(*) FILTER (WHERE created_at > sqlc.arg(created_after)::timestamptz))::bigint AS recent
FROM resume_reviews
WHERE reviewer_id = sqlc.arg(reviewer_id)::uuid
  AND updated_at > sqlc.arg(standing_after)::timestamptz;

-- name: InsertReview :one
INSERT INTO resume_reviews (resume_id, reviewer_id, reviewer_name, slug_seen, created_at, updated_at)
VALUES (sqlc.arg(resume_id)::uuid, sqlc.arg(reviewer_id)::uuid, sqlc.arg(reviewer_name)::text,
        sqlc.arg(slug_seen)::text, sqlc.arg(saved_at)::timestamptz, sqlc.arg(saved_at)::timestamptz)
RETURNING *;

-- name: UpdateReview :one
UPDATE resume_reviews
SET reviewer_name = sqlc.arg(reviewer_name)::text,
    slug_seen = sqlc.arg(slug_seen)::text,
    revision = revision + 1,
    updated_at = greatest(updated_at, sqlc.arg(saved_at)::timestamptz)
WHERE id = sqlc.arg(id)::uuid
RETURNING *;

-- name: DeleteReview :execrows
DELETE FROM resume_reviews WHERE id = sqlc.arg(id)::uuid;

-- name: DeleteReviewComments :exec
DELETE FROM resume_review_comments WHERE review_id = sqlc.arg(review_id)::uuid;

-- name: InsertReviewComment :one
INSERT INTO resume_review_comments
    (id, review_id, position, section_key, section_type, entry_id, body, resolved)
VALUES (COALESCE(sqlc.narg(id)::uuid, uuidv7()), sqlc.arg(review_id)::uuid, sqlc.arg(position)::smallint,
        sqlc.narg(section_key)::text, sqlc.narg(section_type)::text, sqlc.narg(entry_id)::uuid,
        sqlc.arg(body)::text, sqlc.arg(resolved)::boolean)
RETURNING *;

-- name: ListReviewComments :many
SELECT * FROM resume_review_comments
WHERE review_id = ANY(sqlc.arg(review_ids)::uuid[])
ORDER BY review_id, position;

-- name: ListWrittenReviews :many
SELECT sqlc.embed(review),
       (resume.live AND NOT resume.sign_in_to_view AND resume.reviews_enabled IS TRUE
        AND resume.slug = review.slug_seen
        AND NOT EXISTS (
            SELECT 1 FROM review_blocks AS block
            WHERE block.owner_id = resume.user_id AND block.blocked_id = review.reviewer_id
        ))::boolean AS reviews_open
FROM resume_reviews AS review
JOIN resumes AS resume ON resume.id = review.resume_id
WHERE review.reviewer_id = sqlc.arg(reviewer_id)::uuid
  AND review.updated_at > sqlc.arg(standing_after)::timestamptz
  AND (sqlc.narg(review_id)::uuid IS NULL OR review.id = sqlc.narg(review_id)::uuid)
  AND (sqlc.narg(resume_id)::uuid IS NULL OR review.resume_id = sqlc.narg(resume_id)::uuid)
ORDER BY review.updated_at DESC, review.id DESC
LIMIT 50;

-- name: DeleteWrittenReview :execrows
DELETE FROM resume_reviews
WHERE id = sqlc.arg(id)::uuid
  AND reviewer_id = sqlc.arg(reviewer_id)::uuid
  AND updated_at > sqlc.arg(standing_after)::timestamptz;

-- name: OwnsReviewedResume :one
SELECT EXISTS (
    SELECT 1 FROM resumes
    WHERE id = sqlc.arg(id)::uuid AND user_id = sqlc.arg(owner_id)::uuid
);

-- name: ListReviewCounts :many
SELECT resume.id AS resume_id,
       count(*)::bigint AS total,
       (count(*) FILTER (WHERE review.revision > review.seen_revision))::bigint AS unseen
FROM resumes AS resume
JOIN resume_reviews AS review ON review.resume_id = resume.id
WHERE resume.user_id = sqlc.arg(owner_id)::uuid
  AND review.updated_at > sqlc.arg(standing_after)::timestamptz
GROUP BY resume.id, resume.created_at
ORDER BY resume.created_at, resume.id
LIMIT 3;

-- name: ListReceivedReviews :many
SELECT review.*
FROM resume_reviews AS review
JOIN resumes AS resume ON resume.id = review.resume_id
WHERE resume.id = sqlc.arg(resume_id)::uuid
  AND resume.user_id = sqlc.arg(owner_id)::uuid
  AND review.updated_at > sqlc.arg(standing_after)::timestamptz
ORDER BY review.updated_at DESC, review.id DESC
LIMIT 50;

-- name: LockReceivedReviews :many
SELECT review.*
FROM resume_reviews AS review
JOIN resumes AS resume ON resume.id = review.resume_id
WHERE resume.id = sqlc.arg(resume_id)::uuid
  AND resume.user_id = sqlc.arg(owner_id)::uuid
  AND review.id = ANY(sqlc.arg(ids)::uuid[])
  AND review.updated_at > sqlc.arg(standing_after)::timestamptz
ORDER BY review.id
FOR UPDATE OF review;

-- name: GetReceivedReviewWriter :one
SELECT review.reviewer_id
FROM resume_reviews AS review
JOIN resumes AS resume ON resume.id = review.resume_id
WHERE review.id = sqlc.arg(id)::uuid
  AND resume.id = sqlc.arg(resume_id)::uuid
  AND resume.user_id = sqlc.arg(owner_id)::uuid
  AND review.updated_at > sqlc.arg(standing_after)::timestamptz;

-- name: MarkReviewSeen :exec
UPDATE resume_reviews
SET seen_revision = greatest(seen_revision, least(revision, sqlc.arg(shown_revision)::bigint))
WHERE id = sqlc.arg(id)::uuid;

-- name: SetReviewCommentResolved :execrows
UPDATE resume_review_comments
SET resolved = sqlc.arg(resolved)::boolean
WHERE id = sqlc.arg(id)::uuid AND review_id = sqlc.arg(review_id)::uuid;

-- name: LockResumeWithReviews :one
SELECT id FROM resumes WHERE id = sqlc.arg(id)::uuid FOR UPDATE;

-- name: LockReviewsOfResume :many
SELECT id FROM resume_reviews
WHERE resume_id = sqlc.arg(resume_id)::uuid
ORDER BY id
FOR UPDATE;

-- name: LockReviewsByWriterForOwner :many
SELECT review.*
FROM resume_reviews AS review
JOIN resumes AS resume ON resume.id = review.resume_id
WHERE resume.user_id = sqlc.arg(owner_id)::uuid
  AND review.reviewer_id = sqlc.arg(reviewer_id)::uuid
ORDER BY review.id
FOR UPDATE OF review;

-- name: DeleteReviews :execrows
DELETE FROM resume_reviews WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: CountReviewBlocks :one
SELECT count(*)::bigint FROM review_blocks WHERE owner_id = sqlc.arg(owner_id)::uuid;

-- name: InsertReviewBlock :exec
INSERT INTO review_blocks (owner_id, blocked_id, blocked_name, created_at)
VALUES (sqlc.arg(owner_id)::uuid, sqlc.arg(blocked_id)::uuid, sqlc.arg(blocked_name)::text,
        sqlc.arg(created_at)::timestamptz)
ON CONFLICT (owner_id, blocked_id) DO NOTHING;

-- name: ListReviewBlocks :many
SELECT id, blocked_name, created_at FROM review_blocks
WHERE owner_id = sqlc.arg(owner_id)::uuid
ORDER BY created_at DESC, id DESC
LIMIT 200;

-- name: DeleteReviewBlock :execrows
DELETE FROM review_blocks
WHERE id = sqlc.arg(id)::uuid AND owner_id = sqlc.arg(owner_id)::uuid;
