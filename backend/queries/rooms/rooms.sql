-- name: CreateRoom :one
INSERT INTO rooms.rooms (
  id, owner_id, kind, title, subject, visibility, invite_code, capacity
) VALUES (
  sqlc.arg('id'), sqlc.arg('owner_id'), sqlc.arg('kind'), sqlc.arg('title'),
  sqlc.arg('subject')::jsonb, sqlc.arg('visibility'), sqlc.narg('invite_code')::text,
  sqlc.arg('capacity')
)
RETURNING id, owner_id, kind, title, subject, visibility, invite_code,
          capacity, member_count, status, schedule, version, created_at;

-- name: InsertRoomSeq :exec
INSERT INTO rooms.room_seq (room_id, last_seq) VALUES (sqlc.arg('room_id'), 0)
ON CONFLICT (room_id) DO NOTHING;

-- name: InsertMember :execrows
INSERT INTO rooms.members (room_id, user_id, role)
VALUES (sqlc.arg('room_id'), sqlc.arg('user_id'), sqlc.arg('role'))
ON CONFLICT (room_id, user_id) DO NOTHING;

-- Serves the atomic seat claim: only one update can pass the capacity guard.
-- name: ClaimSeat :execrows
UPDATE rooms.rooms
SET member_count = member_count + 1, version = version + 1
WHERE id = sqlc.arg('id') AND member_count < capacity AND status = 'open';

-- name: ReleaseSeat :execrows
UPDATE rooms.rooms
SET member_count = GREATEST(member_count - 1, 0), version = version + 1
WHERE id = sqlc.arg('id');

-- name: DeleteMember :execrows
DELETE FROM rooms.members
WHERE room_id = sqlc.arg('room_id') AND user_id = sqlc.arg('user_id');

-- name: GetMemberRole :one
SELECT role FROM rooms.members
WHERE room_id = sqlc.arg('room_id') AND user_id = sqlc.arg('user_id');

-- name: CountUserMemberships :one
SELECT count(*)::int FROM rooms.members m
JOIN rooms.rooms r ON r.id = m.room_id
WHERE m.user_id = sqlc.arg('user_id') AND r.status = 'open';

-- name: LockRoomUser :exec
SELECT pg_advisory_xact_lock(hashtext(sqlc.arg('user_id')::text));

-- name: GetRoom :one
SELECT id, owner_id, kind, title, subject, visibility, invite_code,
       capacity, member_count, status, schedule, version, created_at
FROM rooms.rooms
WHERE id = sqlc.arg('id');

-- name: ListPublicRooms :many
SELECT id, owner_id, kind, title, subject, visibility, invite_code,
       capacity, member_count, status, schedule, version, created_at
FROM rooms.rooms
WHERE visibility = 'public' AND status = 'open'
  AND (sqlc.arg('kind')::text = '' OR kind = sqlc.arg('kind'))
  AND (sqlc.arg('subject')::text = '' OR subject->>'label' = sqlc.arg('subject'))
  AND (NOT sqlc.arg('cursor_set')::bool
       OR created_at < sqlc.arg('cursor_time')::timestamptz
       OR (created_at = sqlc.arg('cursor_time')::timestamptz AND id < sqlc.arg('cursor_id')::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('lim');

-- name: GetRoomLastSeq :one
SELECT last_seq FROM rooms.room_seq WHERE room_id = sqlc.arg('room_id');

-- name: LockMessageClient :exec
SELECT pg_advisory_xact_lock(hashtext(sqlc.arg('room_id')::text || ':' || sqlc.arg('client_id')::text));

-- name: GetMessageByClientID :one
SELECT id, room_id, seq, author_id, kind, body, client_id, created_at
FROM rooms.messages
WHERE room_id = sqlc.arg('room_id') AND client_id = sqlc.arg('client_id');

-- name: NextRoomSeq :one
UPDATE rooms.room_seq SET last_seq = last_seq + 1
WHERE room_id = sqlc.arg('room_id')
RETURNING last_seq;

-- name: InsertMessage :one
INSERT INTO rooms.messages (room_id, seq, id, author_id, kind, body, client_id, created_at)
VALUES (
  sqlc.arg('room_id'), sqlc.arg('seq'), sqlc.arg('id'), sqlc.arg('author_id'),
  sqlc.arg('kind'), sqlc.arg('body'), sqlc.arg('client_id'), sqlc.arg('created_at')
)
RETURNING id, room_id, seq, author_id, kind, body, client_id, created_at;

-- name: ListMessagesAfter :many
SELECT id, room_id, seq, author_id, kind, body, client_id, created_at
FROM rooms.messages
WHERE room_id = sqlc.arg('room_id') AND seq > sqlc.arg('after_seq')
ORDER BY seq ASC
LIMIT sqlc.arg('lim');
