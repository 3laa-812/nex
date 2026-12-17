-- name: FindProcessLogByClient :one
-- A retry with the same client id returns the first entry, so an offline
-- replay never duplicates a row.
SELECT id, submission_id, author_id, client_id, kind, body, created_at
FROM mission.process_log
WHERE submission_id = sqlc.arg('submission_id')
  AND author_id = sqlc.arg('author_id')
  AND client_id = sqlc.arg('client_id')
ORDER BY created_at, id
LIMIT 1;

-- name: InsertProcessLog :one
INSERT INTO mission.process_log (
  id, submission_id, author_id, client_id, kind, body, created_at, received_at
) VALUES (
  sqlc.arg('id'), sqlc.arg('submission_id'), sqlc.arg('author_id'),
  sqlc.arg('client_id'), sqlc.arg('kind'), sqlc.arg('body'),
  sqlc.arg('created_at'), now()
)
RETURNING id, submission_id, author_id, client_id, kind, body, created_at;

-- name: ListProcessLogPage :many
-- Keyset over (created_at, id), oldest first. A NULL position starts the
-- log at the top.
SELECT id, submission_id, author_id, client_id, kind, body, created_at
FROM mission.process_log
WHERE submission_id = sqlc.arg('submission_id')
  AND (sqlc.narg('after_created_at')::timestamptz IS NULL
       OR created_at > sqlc.narg('after_created_at')::timestamptz
       OR (created_at = sqlc.narg('after_created_at')::timestamptz
           AND id > sqlc.narg('after_id')::uuid))
ORDER BY created_at, id
LIMIT sqlc.arg('page_limit');