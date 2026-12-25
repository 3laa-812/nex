-- name: CountBookingsByState :one
SELECT count(*)::int
FROM mentoring.bookings
WHERE state = sqlc.arg('state')::text;

-- name: CountBookingsTotal :one
SELECT count(*)::int FROM mentoring.bookings;
