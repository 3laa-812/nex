-- name: InsertBooking :one
-- Inserts a booking. The exclusion constraints on mentoring.bookings reject
-- an overlapping held/confirmed booking for the same mentor or student with
-- SQLSTATE 23P01 (mapped to slot_taken by the adapter).
INSERT INTO mentoring.bookings (
  id, mentor_id, student_id, during, kind, state, topic, intake
) VALUES (
  sqlc.arg('id'), sqlc.arg('mentor_id'), sqlc.arg('student_id'),
  tstzrange(sqlc.arg('start_at')::timestamptz, sqlc.arg('end_at')::timestamptz, '[]'),
  sqlc.arg('kind'), sqlc.arg('state'), sqlc.arg('topic'), sqlc.arg('intake')::jsonb
)
RETURNING id;

-- name: GetBooking :one
SELECT id, mentor_id, student_id,
       lower(during)::timestamptz AS start_at, upper(during)::timestamptz AS end_at,
       kind, state, topic, intake, hold_expires_at, meeting_url,
       price_minor, currency, cancelled_by, cancelled_at, cancelled_late, version, created_at
FROM mentoring.bookings
WHERE id = sqlc.arg('id');

-- name: ListBookingsForUser :many
SELECT id, mentor_id, student_id,
       lower(during)::timestamptz AS start_at, upper(during)::timestamptz AS end_at,
       kind, state, topic, intake, hold_expires_at, meeting_url,
       price_minor, currency, cancelled_by, cancelled_at, cancelled_late, version, created_at
FROM mentoring.bookings
WHERE (student_id = sqlc.arg('user_id') OR mentor_id = sqlc.arg('user_id'))
  AND (sqlc.arg('state')::text = '' OR state = sqlc.arg('state'))
  AND (NOT sqlc.arg('cursor_set')::bool
       OR created_at < sqlc.arg('cursor_time')::timestamptz
       OR (created_at = sqlc.arg('cursor_time')::timestamptz AND id < sqlc.arg('cursor_id')::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('lim');

-- name: SetMeetingURL :exec
UPDATE mentoring.bookings SET meeting_url = sqlc.arg('url') WHERE id = sqlc.arg('id');

-- name: SweepNoShow :exec
UPDATE mentoring.bookings
SET state = 'no_show', version = version + 1
WHERE state = 'confirmed' AND upper(during) < sqlc.arg('cutoff')::timestamptz;

-- name: UpdateBookingState :execrows
UPDATE mentoring.bookings
SET state = sqlc.arg('state'), version = version + 1,
    cancelled_by = CASE WHEN sqlc.arg('state') = 'cancelled'
                        THEN sqlc.narg('cancelled_by')::uuid ELSE cancelled_by END,
    cancelled_at = CASE WHEN sqlc.arg('state') = 'cancelled'
                        THEN now() ELSE cancelled_at END,
    cancelled_late = CASE WHEN sqlc.arg('state') = 'cancelled'
                          THEN (now() > lower(during) - interval '24 hours')
                          ELSE cancelled_late END
WHERE id = sqlc.arg('id') AND state = sqlc.arg('from_state');

-- name: FlipExpiredHolds :exec
UPDATE mentoring.bookings
SET state = 'expired', version = version + 1
WHERE state = 'held' AND hold_expires_at IS NOT NULL AND hold_expires_at < now();

-- name: CountMentorBookingsInWeek :one
SELECT count(*)::int
FROM mentoring.bookings
WHERE mentor_id = sqlc.arg('mentor_id')
  AND state IN ('held','confirmed')
  AND lower(during) >= sqlc.arg('week_start')::timestamptz
  AND lower(during) < sqlc.arg('week_end')::timestamptz;

-- name: LockMentor :exec
SELECT pg_advisory_xact_lock(hashtext(sqlc.arg('mentor_id')::text));

-- name: SetBookingBrief :exec
UPDATE mentoring.bookings SET brief = sqlc.arg('brief')::jsonb WHERE id = sqlc.arg('id');

-- name: GetBookingBrief :one
SELECT brief FROM mentoring.bookings WHERE id = sqlc.arg('id');

-- name: LastSessionSummary :one
SELECT b.id AS booking_id, n.mentor_summary, upper(b.during)::timestamptz AS ended_at
FROM mentoring.bookings b
JOIN mentoring.session_notes n ON n.booking_id = b.id
WHERE b.mentor_id = sqlc.arg('mentor_id')
  AND b.student_id = sqlc.arg('student_id')
  AND b.id <> sqlc.arg('exclude_id')
  AND b.state = 'completed'
  AND n.mentor_summary IS NOT NULL AND n.mentor_summary <> ''
ORDER BY upper(b.during) DESC
LIMIT 1;
