-- name: InsertMediaObject :one
-- The API writes the row before it presigns the upload, so an interrupted
-- upload leaves a pending row for the sweep job, never an orphan object.
INSERT INTO platform.media_objects (id, owner_id, kind, object_key, content_type, size_bytes)
VALUES (
  sqlc.arg('id'),
  sqlc.arg('owner_id'),
  sqlc.arg('kind'),
  sqlc.arg('object_key'),
  sqlc.arg('content_type'),
  sqlc.arg('size_bytes')
)
RETURNING *;

-- name: GetMediaObject :one
SELECT * FROM platform.media_objects WHERE id = sqlc.arg('id');

-- name: GetMediaObjectByKey :one
SELECT * FROM platform.media_objects WHERE object_key = sqlc.arg('object_key');

-- name: MarkMediaAvailable :execrows
-- Only a pending row changes, so a replayed processing job changes nothing.
UPDATE platform.media_objects
SET state = 'available', scan_state = sqlc.arg('scan_state'), available_at = now()
WHERE id = sqlc.arg('id') AND state = 'pending';

-- name: UpdateMediaSizeBytes :exec
-- The processing job may re-encode an image (metadata strip), which changes
-- the stored size. Keep the row in sync so quota accounting stays correct.
UPDATE platform.media_objects
SET size_bytes = sqlc.arg('size_bytes')
WHERE id = sqlc.arg('id');

-- name: SetMediaThumbnail :exec
-- Records the key of the thumbnail the processing job wrote next to the
-- original object. Null until a thumbnail exists.
UPDATE platform.media_objects
SET thumbnail_key = sqlc.arg('thumbnail_key')
WHERE id = sqlc.arg('id');

-- name: MarkMediaRejected :execrows
UPDATE platform.media_objects
SET state = 'rejected', scan_state = sqlc.arg('scan_state')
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

-- name: LockMediaForSubmission :one
-- The submission transaction locks the row, so two submissions cannot claim
-- the same upload. Only an available, unlinked upload of this owner matches.
SELECT * FROM platform.media_objects
WHERE id = sqlc.arg('id') AND owner_id = sqlc.arg('owner_id')
  AND state = 'available' AND submission_id IS NULL
FOR UPDATE;

-- name: AttachMediaToSubmission :execrows
UPDATE platform.media_objects
SET submission_id = sqlc.arg('submission_id')
WHERE id = sqlc.arg('id') AND submission_id IS NULL;

-- name: CountMediaCreatedSince :one
-- The presign quota counts every row created in the window, rejected ones too:
-- each row is one presigned PUT the API already handed out.
SELECT count(*) FROM platform.media_objects
WHERE owner_id = sqlc.arg('owner_id') AND created_at >= sqlc.arg('since');

-- name: SumStagedMediaBytes :one
-- Total size of the owner's uploads that could still join a submission. Media
-- that a submission already uses is finished work: it stops counting.
SELECT coalesce(sum(size_bytes), 0)::bigint FROM platform.media_objects
WHERE owner_id = sqlc.arg('owner_id') AND state IN ('pending', 'available')
  AND submission_id IS NULL;
