-- name: PurgeRoomSessionGoalsForUser :exec
DELETE FROM rooms.session_goals WHERE user_id = sqlc.arg('user_id');

-- name: PurgeRoomMessagesForUser :exec
DELETE FROM rooms.messages WHERE author_id = sqlc.arg('user_id');

-- name: ReleaseUserRoomSeats :exec
UPDATE rooms.rooms r
SET member_count = GREATEST(r.member_count - 1, 0), version = r.version + 1
FROM rooms.members m
WHERE m.room_id = r.id AND m.user_id = sqlc.arg('user_id');

-- name: PurgeRoomMembersForUser :exec
DELETE FROM rooms.members WHERE user_id = sqlc.arg('user_id');

-- name: PurgeOwnedRoomSessionGoals :exec
DELETE FROM rooms.session_goals
WHERE session_id IN (
  SELECT s.id FROM rooms.sessions s
  JOIN rooms.rooms r ON r.id = s.room_id
  WHERE r.owner_id = sqlc.arg('user_id')
);

-- name: PurgeOwnedRoomSessions :exec
DELETE FROM rooms.sessions
WHERE room_id IN (SELECT id FROM rooms.rooms WHERE owner_id = sqlc.arg('user_id'));

-- name: PurgeOwnedRoomMembers :exec
DELETE FROM rooms.members
WHERE room_id IN (SELECT id FROM rooms.rooms WHERE owner_id = sqlc.arg('user_id'));

-- name: PurgeOwnedRoomMessages :exec
DELETE FROM rooms.messages
WHERE room_id IN (SELECT id FROM rooms.rooms WHERE owner_id = sqlc.arg('user_id'));

-- name: PurgeOwnedRoomSeq :exec
DELETE FROM rooms.room_seq
WHERE room_id IN (SELECT id FROM rooms.rooms WHERE owner_id = sqlc.arg('user_id'));

-- name: PurgeOwnedRooms :exec
DELETE FROM rooms.rooms WHERE owner_id = sqlc.arg('user_id');
