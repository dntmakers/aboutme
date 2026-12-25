-- Callers hold LockUserForResumeWrite throughout mutations and replay storage.

-- name: GetTrackEntryForUser :one
SELECT * FROM track_entries WHERE id = $1 AND user_id = $2;

-- name: ListTrackEntries :many
SELECT * FROM track_entries
WHERE user_id = sqlc.arg(user_id)
    AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind)::text)
    AND (sqlc.narg(technology)::text IS NULL OR EXISTS (
        SELECT 1 FROM unnest(technologies) AS named
        WHERE lower(named) = lower(sqlc.narg(technology)::text)
    ))
    AND (sqlc.narg(project_id)::uuid IS NULL OR project_id = sqlc.narg(project_id)::uuid)
    AND (sqlc.narg(from_date)::date IS NULL OR entry_date >= sqlc.narg(from_date)::date)
    AND (sqlc.narg(to_date)::date IS NULL OR entry_date <= sqlc.narg(to_date)::date)
    AND (sqlc.narg(pattern)::text IS NULL
        OR title ILIKE sqlc.narg(pattern)::text OR body ILIKE sqlc.narg(pattern)::text)
    AND (sqlc.narg(after_date)::date IS NULL
        OR (entry_date, id) < (sqlc.narg(after_date)::date, sqlc.narg(after_id)::uuid))
ORDER BY entry_date DESC, id DESC
LIMIT sqlc.arg(page_limit);

-- name: ListTrackTechnologyNames :many
SELECT DISTINCT ON (lower(named.name)) named.name::text AS name
FROM (
    SELECT unnest(technologies) AS name, entry_date, id
    FROM track_entries WHERE user_id = $1
) AS named
ORDER BY lower(named.name), named.entry_date DESC, named.id DESC
LIMIT 200;

-- name: GetTrackUsage :one
SELECT count(*) AS entries, coalesce(sum(byte_size), 0)::bigint AS bytes
FROM track_entries WHERE user_id = $1;

-- name: CreateTrackEntry :one
INSERT INTO track_entries (
    user_id, entry_date, kind, title, body, technologies, links, project_id,
    created_by, updated_by, byte_size, created_at, updated_at
) VALUES (
    sqlc.arg(user_id), sqlc.arg(entry_date), sqlc.arg(kind), sqlc.arg(title), sqlc.arg(body),
    sqlc.arg(technologies), sqlc.arg(links), sqlc.narg(project_id), sqlc.arg(writer),
    sqlc.arg(writer), sqlc.arg(byte_size), sqlc.arg(written_at), sqlc.arg(written_at)
) RETURNING *;

-- name: ReplaceTrackEntryCAS :one
UPDATE track_entries SET entry_date = sqlc.arg(entry_date), kind = sqlc.arg(kind),
    title = sqlc.arg(title), body = sqlc.arg(body), technologies = sqlc.arg(technologies),
    links = sqlc.arg(links), project_id = sqlc.narg(project_id), updated_by = sqlc.arg(writer),
    byte_size = sqlc.arg(byte_size), revision = revision + 1, updated_at = sqlc.arg(written_at)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
    AND revision = sqlc.arg(expected_revision)
RETURNING *;

-- name: DeleteTrackEntryCAS :execrows
DELETE FROM track_entries WHERE id = $1 AND user_id = $2 AND revision = $3;

-- name: ListAccountExportTracks :many
SELECT * FROM track_entries WHERE user_id = $1 ORDER BY entry_date DESC, id DESC LIMIT 1001;
