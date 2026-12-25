-- name: PurgeVerifyReviews :exec
DELETE FROM verify.reviews WHERE reviewer_id = sqlc.arg('user_id');

-- name: PurgeVerifyAssignments :exec
DELETE FROM verify.assignments WHERE reviewer_id = sqlc.arg('user_id');

-- name: PurgeVerifyReviewerCapacity :exec
DELETE FROM verify.reviewer_capacity WHERE reviewer_id = sqlc.arg('user_id');

-- name: PurgeVerifyReviewers :exec
DELETE FROM verify.reviewers WHERE user_id = sqlc.arg('user_id');
