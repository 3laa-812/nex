-- name: ListAvailabilityRules :many
SELECT id, mentor_id, weekday, start_time::text AS start_time, end_time::text AS end_time, tz, slot_minutes, active
FROM mentoring.availability_rules
WHERE mentor_id = sqlc.arg('mentor_id');

-- name: ReplaceAvailabilityRules :exec
DELETE FROM mentoring.availability_rules WHERE mentor_id = sqlc.arg('mentor_id');

-- name: InsertAvailabilityRule :exec
INSERT INTO mentoring.availability_rules (
  id, mentor_id, weekday, start_time, end_time, tz, slot_minutes, active
) VALUES (
  sqlc.arg('id'), sqlc.arg('mentor_id'), sqlc.arg('weekday'),
  sqlc.arg('start_time')::time, sqlc.arg('end_time')::time,
  sqlc.arg('tz'), sqlc.arg('slot_minutes'), sqlc.arg('active')
);

-- name: ListTimeOff :many
SELECT id, mentor_id, lower(during)::timestamptz AS start_at, upper(during)::timestamptz AS end_at
FROM mentoring.time_off
WHERE mentor_id = sqlc.arg('mentor_id');

-- name: InsertTimeOff :one
INSERT INTO mentoring.time_off (id, mentor_id, during)
VALUES (sqlc.arg('id'), sqlc.arg('mentor_id'),
  tstzrange(sqlc.arg('start_at')::timestamptz, sqlc.arg('end_at')::timestamptz, '[]'))
RETURNING id;

-- name: DeleteTimeOff :execrows
DELETE FROM mentoring.time_off
WHERE id = sqlc.arg('id') AND mentor_id = sqlc.arg('mentor_id');

-- name: DeleteTimeOffByMentor :exec
DELETE FROM mentoring.time_off WHERE mentor_id = sqlc.arg('mentor_id');

-- name: ListMentorBookingsInRange :many
SELECT lower(during)::timestamptz AS start_at, upper(during)::timestamptz AS end_at
FROM mentoring.bookings
WHERE mentor_id = sqlc.arg('mentor_id')
  AND state IN ('held', 'confirmed')
  AND during && tstzrange(sqlc.arg('from_at')::timestamptz, sqlc.arg('to_at')::timestamptz, '[]');