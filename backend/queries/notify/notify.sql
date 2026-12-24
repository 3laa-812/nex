-- name: NextUserSeq :one
INSERT INTO notify.user_cursor (user_id, next_seq)
VALUES ($1, 2)
ON CONFLICT (user_id) DO UPDATE SET next_seq = notify.user_cursor.next_seq + 1
RETURNING (next_seq - 1)::bigint AS seq;

-- name: GetUserCursor :one
SELECT (next_seq - 1)::bigint AS seq
FROM notify.user_cursor
WHERE user_id = $1;

-- name: InsertNotification :exec
INSERT INTO notify.notifications (id, user_id, seq, type, payload, dedupe_key, created_at, read_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: FindNotificationByDedupe :one
SELECT id
FROM notify.notifications
WHERE user_id = $1 AND type = $2 AND dedupe_key = $3
ORDER BY seq DESC
LIMIT 1;

-- name: GetNotificationByID :one
SELECT id, user_id, seq, type, payload, dedupe_key, created_at, read_at
FROM notify.notifications
WHERE id = $1
LIMIT 1;

-- name: ListNotifications :many
SELECT id, user_id, seq, type, payload, dedupe_key, created_at, read_at
FROM notify.notifications
WHERE user_id = $1 AND ($2::bigint <= 0 OR seq < $2)
ORDER BY seq DESC
LIMIT $3;

-- name: CountUnreadNotifications :one
SELECT count(*)::bigint
FROM notify.notifications
WHERE user_id = $1 AND read_at IS NULL;

-- name: MarkNotificationsRead :execrows
UPDATE notify.notifications
SET read_at = $3
WHERE user_id = $1 AND seq <= $2 AND read_at IS NULL;

-- name: CancelPendingDeliveries :exec
UPDATE notify.deliveries AS d
SET state = 'cancelled'
WHERE d.user_id = $1 AND d.state = 'pending'
  AND d.channel IN ('push', 'email')
  AND notification_id IN (
    SELECT n.id FROM notify.notifications n WHERE n.user_id = $1 AND n.seq <= $2
  );

-- name: InsertSyncLog :exec
INSERT INTO notify.sync_log (user_id, seq, entity, entity_id, op, version, changed_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetSyncEntry :one
SELECT user_id, seq, entity, entity_id, op, version, changed_at
FROM notify.sync_log
WHERE user_id = $1 AND seq = $2
LIMIT 1;

-- name: ListSyncSince :many
SELECT user_id, seq, entity, entity_id, op, version, changed_at
FROM notify.sync_log
WHERE user_id = $1 AND seq > $2
ORDER BY seq ASC
LIMIT $3;

-- name: ClaimSyncMutation :execrows
INSERT INTO notify.sync_mutations (user_id, mutation_id, kind, applied_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, mutation_id) DO NOTHING;

-- name: DeleteSyncMutation :exec
DELETE FROM notify.sync_mutations
WHERE user_id = $1 AND mutation_id = $2;

-- name: UpsertDevice :one
INSERT INTO notify.devices (id, user_id, platform, endpoint, p256dh, auth, last_seen, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (user_id, endpoint) DO UPDATE
SET p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth, last_seen = EXCLUDED.last_seen
RETURNING id, user_id, platform, endpoint, p256dh, auth, last_seen, created_at;

-- name: DeleteDevice :execrows
DELETE FROM notify.devices
WHERE id = $1 AND user_id = $2;

-- name: ListDevices :many
SELECT id, user_id, platform, endpoint, p256dh, auth, last_seen, created_at
FROM notify.devices
WHERE user_id = $1
ORDER BY created_at, id;

-- name: ListPreferences :many
SELECT user_id, type, channel, enabled, quiet_start, quiet_end
FROM notify.preferences
WHERE user_id = $1
ORDER BY type, channel;

-- name: DeletePreferences :exec
DELETE FROM notify.preferences
WHERE user_id = $1;

-- name: InsertPreference :exec
INSERT INTO notify.preferences (user_id, type, channel, enabled, quiet_start, quiet_end)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: InsertDelivery :execrows
INSERT INTO notify.deliveries (id, notification_id, user_id, channel, device_id, state, scheduled_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (notification_id, channel, device_id) DO NOTHING;

-- name: UpdateDeliveryState :exec
UPDATE notify.deliveries
SET state = $2, attempts = attempts + 1, last_error = $3, sent_at = $4
WHERE id = $1;

-- name: ListDeliveriesForNotification :many
SELECT id, notification_id, user_id, channel, device_id, state, attempts, last_error, scheduled_at, sent_at, created_at
FROM notify.deliveries
WHERE notification_id = $1
ORDER BY created_at, channel, id;

-- name: HasSyncOlderThan :one
SELECT EXISTS (
  SELECT 1 FROM notify.sync_log
  WHERE user_id = $1 AND seq > $2 AND changed_at < $3
) AS expired;

-- name: LockUser :exec
SELECT pg_advisory_xact_lock(hashtext($1::text));
