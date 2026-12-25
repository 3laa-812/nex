-- name: CountRoomsByStatus :one
SELECT count(*)::int
FROM rooms.rooms
WHERE status = sqlc.arg('status')::text;

-- name: CountMessagesSince :one
SELECT count(*)::int
FROM rooms.messages
WHERE created_at >= sqlc.arg('since')::timestamptz;
