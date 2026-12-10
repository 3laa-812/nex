-- name: ReserveIdempotencyKey :one
-- The first attempt claims the key. A concurrent attempt conflicts and reads
-- the row instead, so exactly one request proceeds.
INSERT INTO platform.idempotency_keys (user_id, key, route, request_hash, state, locked_until)
VALUES (
  sqlc.arg('user_id'),
  sqlc.arg('key'),
  sqlc.arg('route'),
  sqlc.arg('request_hash'),
  'in_progress',
  sqlc.arg('locked_until')
)
ON CONFLICT DO NOTHING
RETURNING true AS reserved;

-- name: GetIdempotencyKey :one
SELECT state, route, request_hash, response_status, response_body, locked_until
FROM platform.idempotency_keys
WHERE user_id = sqlc.arg('user_id') AND key = sqlc.arg('key');

-- name: TakeOverIdempotencyKey :execrows
-- The previous attempt crashed: its lock expired and nobody completed the key.
UPDATE platform.idempotency_keys
SET request_hash = sqlc.arg('request_hash'),
    route = sqlc.arg('route'),
    state = 'in_progress',
    response_status = NULL,
    response_body = NULL,
    locked_until = sqlc.arg('locked_until')
WHERE user_id = sqlc.arg('user_id')
  AND key = sqlc.arg('key')
  AND state = 'in_progress'
  AND locked_until < now();

-- name: CompleteIdempotencyKey :execrows
UPDATE platform.idempotency_keys
SET state = 'completed',
    response_status = sqlc.arg('response_status'),
    response_body = sqlc.arg('response_body'),
    locked_until = NULL
WHERE user_id = sqlc.arg('user_id')
  AND key = sqlc.arg('key')
  AND state = 'in_progress';

-- name: ReleaseIdempotencyKey :exec
-- A 5xx attempt stored nothing worth replaying, so the client may retry at once.
DELETE FROM platform.idempotency_keys
WHERE user_id = sqlc.arg('user_id')
  AND key = sqlc.arg('key')
  AND state = 'in_progress';

-- name: DeleteOldIdempotencyKeys :execrows
-- One bounded batch, so the hourly sweep never holds a long lock. The caller
-- repeats until the batch comes back short (backend design §15 cleanup job).
DELETE FROM platform.idempotency_keys AS k
WHERE (k.user_id, k.key) IN (
  SELECT old.user_id, old.key
  FROM platform.idempotency_keys AS old
  WHERE old.created_at < sqlc.arg('before')
  ORDER BY old.created_at
  LIMIT sqlc.arg('batch_size')::int
);
