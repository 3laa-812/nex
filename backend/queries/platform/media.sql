-- name: InsertMediaObject :one
-- The API writes the row before it presigns the upload, so an interrupted
-- upload leaves a pending row for the sweep job, never an orphan object.
INSERT INTO platform.media_objects (id, owner_id, kind, object_key, content_type, size_bytes, sha256)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('owner_id'),
  sqlc.arg('kind'),
  sqlc.arg('object_key'),
  sqlc.arg('content_type'),
  sqlc.arg('size_bytes'),
  sqlc.narg('sha256')
)
RETURNING *;

-- name: GetMediaObject :one
SELECT * FROM platform.media_objects WHERE id = sqlc.arg('id');

-- name: GetMediaObjectByKey :one
SELECT * FROM platform.media_objects WHERE object_key = sqlc.arg('object_key');

-- name: MarkMediaAvailable :execrows
-- Only a pending row changes, so a replayed processing job changes nothing.
UPDATE platform.media_objects
SET state = 'available', available_at = now()
WHERE id = sqlc.arg('id') AND state = 'pending';

-- name: MarkMediaRejected :execrows
UPDATE platform.media_objects
SET state = 'rejected'
WHERE id = sqlc.arg('id') AND state = 'pending';

-- name: MarkMediaDeleted :execrows
-- Deletes the row for an object that never became available.
UPDATE platform.media_objects
SET state = 'deleted'
WHERE id = sqlc.arg('id') AND state IN ('pending', 'rejected');

-- name: ListPendingMediaBefore :many
-- platform.media.sweep deletes these rows and their objects after 24 h.
SELECT * FROM platform.media_objects
WHERE state = 'pending' AND created_at < sqlc.arg('before')
ORDER BY created_at
LIMIT sqlc.arg('page_size');
