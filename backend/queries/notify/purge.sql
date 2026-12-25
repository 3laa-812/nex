-- name: PurgeNotifyDeliveries :exec
DELETE FROM notify.deliveries WHERE user_id = sqlc.arg('user_id');

-- name: PurgeNotifyNotifications :exec
DELETE FROM notify.notifications WHERE user_id = sqlc.arg('user_id');

-- name: PurgeNotifySyncLog :exec
DELETE FROM notify.sync_log WHERE user_id = sqlc.arg('user_id');

-- name: PurgeNotifySyncMutations :exec
DELETE FROM notify.sync_mutations WHERE user_id = sqlc.arg('user_id');

-- name: PurgeNotifyDevices :exec
DELETE FROM notify.devices WHERE user_id = sqlc.arg('user_id');

-- name: PurgeNotifyPreferences :exec
DELETE FROM notify.preferences WHERE user_id = sqlc.arg('user_id');

-- name: PurgeNotifyUserCursor :exec
DELETE FROM notify.user_cursor WHERE user_id = sqlc.arg('user_id');
