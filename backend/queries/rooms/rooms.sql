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
WHERE room_id = sqlc.arg('room_id') AND client_id = sqlc.arg('client_id')
  AND created_at >= now() - interval '1 hour';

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

-- name: ScheduleSession :one
INSERT INTO rooms.sessions (id, room_id, starts_at, duration_min, state)
VALUES (sqlc.arg('id'), sqlc.arg('room_id'), sqlc.arg('starts_at'), sqlc.arg('duration_min'), 'scheduled')
RETURNING id, room_id, starts_at, duration_min, state, started_at, ended_at, reminded_at;

-- name: GetSession :one
SELECT id, room_id, starts_at, duration_min, state, started_at, ended_at, reminded_at
FROM rooms.sessions
WHERE id = sqlc.arg('id');

-- name: StartSession :one
UPDATE rooms.sessions
SET state = 'running', started_at = sqlc.arg('started_at')
WHERE id = sqlc.arg('id') AND state = 'scheduled'
RETURNING id, room_id, starts_at, duration_min, state, started_at, ended_at, reminded_at;

-- name: EndSession :one
UPDATE rooms.sessions
SET state = 'ended', ended_at = sqlc.arg('ended_at')
WHERE id = sqlc.arg('id') AND state = 'running'
RETURNING id, room_id, starts_at, duration_min, state, started_at, ended_at, reminded_at;

-- name: ListRunningDueSessions :many
SELECT id, room_id, starts_at, duration_min, state, started_at, ended_at, reminded_at
FROM rooms.sessions
WHERE state = 'running'
  AND started_at + make_interval(mins => duration_min::int) <= sqlc.arg('now')::timestamptz
ORDER BY started_at ASC, id ASC;

-- name: ListSessionParticipants :many
SELECT user_id, goal, achieved
FROM rooms.session_goals
WHERE session_id = sqlc.arg('session_id')
ORDER BY user_id;

-- name: UpsertSessionGoal :one
INSERT INTO rooms.session_goals (session_id, user_id, goal)
VALUES (sqlc.arg('session_id'), sqlc.arg('user_id'), sqlc.arg('goal'))
ON CONFLICT (session_id, user_id) DO UPDATE SET goal = EXCLUDED.goal
RETURNING session_id, user_id, goal, achieved;

-- name: CheckinSessionGoal :one
INSERT INTO rooms.session_goals (session_id, user_id, goal, achieved)
VALUES (sqlc.arg('session_id'), sqlc.arg('user_id'), '', sqlc.arg('achieved'))
ON CONFLICT (session_id, user_id) DO UPDATE SET achieved = EXCLUDED.achieved
RETURNING session_id, user_id, goal, achieved;

-- name: ClaimDueSessionReminders :many
UPDATE rooms.sessions
SET reminded_at = sqlc.arg('now')::timestamptz
WHERE state = 'scheduled'
  AND reminded_at IS NULL
  AND starts_at >= sqlc.arg('now')::timestamptz
  AND starts_at <= sqlc.arg('now')::timestamptz + make_interval(mins => 10)
RETURNING id, room_id, starts_at, duration_min, state, started_at, ended_at, reminded_at;

-- name: MemberMuted :one
SELECT muted FROM rooms.members
WHERE room_id = sqlc.arg('room_id') AND user_id = sqlc.arg('user_id');

-- name: SetMemberMuted :execrows
UPDATE rooms.members
SET muted = sqlc.arg('muted')
WHERE room_id = sqlc.arg('room_id') AND user_id = sqlc.arg('user_id');

-- name: ListRoomIDsAfter :many
SELECT id FROM rooms.rooms
WHERE (sqlc.narg('after_id')::uuid IS NULL OR id > sqlc.narg('after_id')::uuid)
ORDER BY id ASC
LIMIT sqlc.arg('lim');

-- name: CountRoomMembers :one
SELECT count(*)::int FROM rooms.members
WHERE room_id = sqlc.arg('room_id');

-- name: ReconcileRoomMemberCount :execrows
UPDATE rooms.rooms
SET member_count = LEAST(sqlc.arg('member_count')::int, capacity), version = version + 1
WHERE id = sqlc.arg('id')
  AND member_count <> LEAST(sqlc.arg('member_count')::int, capacity);

-- name: CloseRoom :one
UPDATE rooms.rooms
SET status = 'closed', version = version + 1
WHERE id = sqlc.arg('id') AND status = 'open'
RETURNING id, owner_id, kind, title, subject, visibility, invite_code,
          capacity, member_count, status, schedule, version, created_at;

-- name: ListMemberRooms :many
SELECT r.id, r.owner_id, r.kind, r.title, r.subject, r.visibility, r.invite_code,
       r.capacity, r.member_count, r.status, r.schedule, r.version, r.created_at
FROM rooms.rooms r
JOIN rooms.members m ON m.room_id = r.id
WHERE m.user_id = sqlc.arg('user_id') AND r.status = 'open'
ORDER BY m.joined_at DESC, r.id;

-- name: ListRoomMembers :many
SELECT user_id, role, muted, joined_at
FROM rooms.members
WHERE room_id = sqlc.arg('room_id')
ORDER BY (role = 'host') DESC, joined_at, user_id;

-- A scheduled session nobody started stops counting once its slot has passed.
-- name: GetCurrentSession :one
SELECT id, room_id, starts_at, duration_min, state, started_at, ended_at, reminded_at
FROM rooms.sessions
WHERE room_id = sqlc.arg('room_id')
  AND (state = 'running'
       OR (state = 'scheduled'
           AND starts_at + make_interval(mins => duration_min::int) > sqlc.arg('now')::timestamptz))
ORDER BY (state = 'running') DESC, starts_at, id
LIMIT 1;
