-- name: CountAssignmentsByState :one
SELECT count(*)::int
FROM verify.assignments
WHERE state = sqlc.arg('state')::text;

-- name: CountReviews :one
SELECT count(*)::int FROM verify.reviews;

-- name: AvgReviewHours :one
SELECT COALESCE(
  AVG(EXTRACT(EPOCH FROM (rev.created_at - a.assigned_at)) / 3600.0),
  0
)::float8
FROM verify.reviews rev
JOIN verify.assignments a ON a.id = rev.assignment_id;
