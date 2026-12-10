-- name: InsertOutboxEvent :one
INSERT INTO platform.outbox (
  event_id, aggregate, aggregate_id, agg_version, type, schema_version, payload, trace_id, created_at
) VALUES (
  sqlc.arg('event_id'),
  sqlc.arg('aggregate'),
  sqlc.arg('aggregate_id'),
  sqlc.arg('agg_version'),
  sqlc.arg('type'),
  sqlc.arg('schema_version'),
  sqlc.arg('payload'),
  sqlc.narg('trace_id'),
  COALESCE(sqlc.narg('created_at')::timestamptz, now())
)
RETURNING id;

-- name: ClaimUnpublishedOutbox :many
-- The relay holds these rows until it commits, so parallel relays never
-- dispatch the same event twice.
SELECT id, event_id, aggregate, aggregate_id, agg_version, type, schema_version, payload, trace_id, created_at
FROM platform.outbox
WHERE published_at IS NULL
ORDER BY id
LIMIT sqlc.arg('batch')
FOR UPDATE SKIP LOCKED;

-- name: MarkOutboxPublished :exec
UPDATE platform.outbox
SET published_at = now()
WHERE id = ANY(sqlc.arg('ids')::bigint[]);

-- name: InsertProcessedEvent :one
-- Returns true on the first insert. On a repeat the conflict returns no row,
-- which the caller reads as "already processed".
INSERT INTO platform.processed_events (consumer, event_id)
VALUES (sqlc.arg('consumer'), sqlc.arg('event_id'))
ON CONFLICT DO NOTHING
RETURNING true AS inserted;

-- name: DeleteOldProcessedEvents :execrows
-- One bounded batch; the caller repeats until the batch comes back short.
DELETE FROM platform.processed_events AS p
WHERE (p.consumer, p.event_id) IN (
  SELECT old.consumer, old.event_id
  FROM platform.processed_events AS old
  WHERE old.processed_at < sqlc.arg('before')
  ORDER BY old.processed_at
  LIMIT sqlc.arg('batch_size')::int
);

-- name: DeletePublishedOutboxBefore :execrows
-- Retention keeps published events for 7 days. Unpublished rows are never
-- deleted here: a stuck relay must not lose events.
DELETE FROM platform.outbox AS o
WHERE o.created_at < sqlc.arg('before')
  AND o.published_at IS NOT NULL
  AND o.id IN (
    SELECT old.id
    FROM platform.outbox AS old
    WHERE old.created_at < sqlc.arg('before') AND old.published_at IS NOT NULL
    ORDER BY old.created_at
    LIMIT sqlc.arg('batch_size')::int
  );
