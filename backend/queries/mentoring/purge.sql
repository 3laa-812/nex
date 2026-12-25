-- name: PurgeMentoringFeedback :exec
DELETE FROM mentoring.session_feedback
WHERE author_id = sqlc.arg('user_id')
   OR booking_id IN (
     SELECT id FROM mentoring.bookings
     WHERE student_id = sqlc.arg('user_id') OR mentor_id = sqlc.arg('user_id')
   );

-- name: PurgeMentoringActionItems :exec
DELETE FROM mentoring.action_items
WHERE student_id = sqlc.arg('user_id') OR mentor_id = sqlc.arg('user_id');

-- name: PurgeMentoringSessionNotes :exec
DELETE FROM mentoring.session_notes
WHERE booking_id IN (
  SELECT id FROM mentoring.bookings
  WHERE student_id = sqlc.arg('user_id') OR mentor_id = sqlc.arg('user_id')
);

-- name: PurgeMentoringBookings :exec
DELETE FROM mentoring.bookings
WHERE student_id = sqlc.arg('user_id') OR mentor_id = sqlc.arg('user_id');

-- name: PurgeMentoringAvailabilityRules :exec
DELETE FROM mentoring.availability_rules WHERE mentor_id = sqlc.arg('user_id');

-- name: PurgeMentoringTimeOff :exec
DELETE FROM mentoring.time_off WHERE mentor_id = sqlc.arg('user_id');
