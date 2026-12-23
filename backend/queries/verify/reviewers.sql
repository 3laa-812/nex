-- name: UpsertReviewerSettings :one
INSERT INTO verify.reviewers (user_id, skill_ids, weekly_cap, active, kind)
VALUES (sqlc.arg('user_id'), sqlc.arg('skill_ids'), sqlc.arg('weekly_cap'), true, 'mentor')
ON CONFLICT (user_id) DO UPDATE SET
  skill_ids  = EXCLUDED.skill_ids,
  weekly_cap = EXCLUDED.weekly_cap,
  active     = true,
  updated_at = now()
RETURNING user_id, skill_ids, weekly_cap, active, kind, created_at, updated_at;

-- name: EnsureCapacityForWeek :execrows
-- Idempotent: creates the weekly capacity row for every active reviewer from
-- the current weekly_cap. Used by the rollover job and lazily before assignment.
INSERT INTO verify.reviewer_capacity (reviewer_id, week_start, max_reviews)
SELECT user_id, sqlc.arg('week_start'), weekly_cap
FROM verify.reviewers
WHERE active = true
ON CONFLICT (reviewer_id, week_start) DO NOTHING;

-- name: UpsertCapacityForReviewer :exec
-- Applies a updated weekly cap to the current week without breaking the
-- assigned <= max_reviews invariant.
INSERT INTO verify.reviewer_capacity (reviewer_id, week_start, max_reviews)
VALUES (sqlc.arg('reviewer_id'), sqlc.arg('week_start'), sqlc.arg('weekly_cap'))
ON CONFLICT (reviewer_id, week_start) DO UPDATE
SET max_reviews = GREATEST(EXCLUDED.max_reviews, verify.reviewer_capacity.assigned);

-- name: ClaimCapacity :execrows
-- Guarded counter claim (backend prompt §2, concurrency rules). Zero rows
-- means the reviewer is at capacity for that week.
UPDATE verify.reviewer_capacity
SET assigned = assigned + 1
WHERE reviewer_id = sqlc.arg('reviewer_id')
  AND week_start = sqlc.arg('week_start')
  AND assigned < max_reviews;

-- name: ReleaseCapacity :exec
UPDATE verify.reviewer_capacity
SET assigned = GREATEST(assigned - 1, 0)
WHERE reviewer_id = sqlc.arg('reviewer_id')
  AND week_start = sqlc.arg('week_start');

-- name: ListAssignmentCandidates :many
-- Active reviewers whose skills overlap the mission skills (any reviewer when
-- the mission declares none), with their current-week capacity and earliest
-- last assignment. Ordering and conflict filtering happen in the domain/app.
SELECT r.user_id,
       r.skill_ids,
       r.kind,
       c.max_reviews,
       c.assigned,
       COALESCE((
         SELECT MAX(a.assigned_at)
         FROM verify.assignments a
         WHERE a.reviewer_id = r.user_id
       ), to_timestamp(0))::timestamptz AS last_assigned_at
FROM verify.reviewers r
JOIN verify.reviewer_capacity c
  ON c.reviewer_id = r.user_id
 AND c.week_start = sqlc.arg('week_start')
WHERE r.active = true
  AND (
    cardinality(sqlc.arg('skill_ids')::uuid[]) = 0
    OR cardinality(r.skill_ids) = 0
    OR r.skill_ids && sqlc.arg('skill_ids')::uuid[]
  );

-- name: LockAssignmentSubmission :exec
-- Serialises assignment of one submission so parallel replays never create
-- two active assignments.
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg('lock_key'), 0));

-- name: ListActiveAssignments :many
-- All active assignments of a submission. Mentor/company submissions have one;
-- a peer review pair has two.
SELECT id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at
FROM verify.assignments
WHERE submission_id = sqlc.arg('submission_id')
  AND state = 'assigned'
ORDER BY assigned_at, id;

-- name: EnsurePeerReviewer :one
-- Lazily registers an eligible peer with the default weekly cap. An existing
-- reviewer row is returned unchanged (its kind decides whether they can serve
-- as a peer).
INSERT INTO verify.reviewers (user_id, skill_ids, weekly_cap, active, kind)
VALUES (sqlc.arg('user_id'), '{}', 5, true, 'peer')
ON CONFLICT (user_id) DO UPDATE SET updated_at = verify.reviewers.updated_at
RETURNING user_id, skill_ids, weekly_cap, active, kind, created_at, updated_at;

-- name: EnsureCapacityForReviewer :exec
-- Creates the current-week capacity row for one reviewer without changing an
-- existing row.
INSERT INTO verify.reviewer_capacity (reviewer_id, week_start, max_reviews)
VALUES (sqlc.arg('reviewer_id'), sqlc.arg('week_start'), sqlc.arg('weekly_cap'))
ON CONFLICT (reviewer_id, week_start) DO NOTHING;

-- name: InsertAssignment :one
INSERT INTO verify.assignments (
  id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at
) VALUES (
  sqlc.arg('id'), sqlc.arg('submission_id'), sqlc.arg('reviewer_id'),
  sqlc.arg('reviewer_kind'), 'assigned', sqlc.arg('assigned_at'), sqlc.arg('due_at')
)
RETURNING id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at;

-- name: ExpireOverdueAssignments :many
UPDATE verify.assignments
SET state = 'expired'
WHERE state = 'assigned'
  AND due_at < sqlc.arg('now')
RETURNING id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at;

-- name: ListReviewerAssignments :many
SELECT id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at
FROM verify.assignments
WHERE reviewer_id = sqlc.arg('reviewer_id')
  AND state = sqlc.arg('state')
  AND (sqlc.narg('after_due_at')::timestamptz IS NULL
       OR due_at > sqlc.narg('after_due_at')::timestamptz
       OR (due_at = sqlc.narg('after_due_at')::timestamptz
           AND id > sqlc.narg('after_id')::uuid))
ORDER BY due_at, id
LIMIT sqlc.arg('page_limit');

-- name: GetAssignmentByIDForReviewer :one
SELECT id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at
FROM verify.assignments
WHERE id = sqlc.arg('id')
  AND reviewer_id = sqlc.arg('reviewer_id');

-- name: GetActiveAssignmentForReviewer :one
SELECT id, submission_id, reviewer_id, reviewer_kind, state, assigned_at, due_at
FROM verify.assignments
WHERE submission_id = sqlc.arg('submission_id')
  AND reviewer_id = sqlc.arg('reviewer_id')
  AND state = 'assigned';

-- name: ReviewExists :one
SELECT EXISTS (
  SELECT 1
  FROM verify.reviews
  WHERE submission_id = sqlc.arg('submission_id')
    AND reviewer_id = sqlc.arg('reviewer_id')
) AS reviewed;

-- name: ListPeerReviews :many
-- Peer reviews already written for a submission, oldest first. Used for peer
-- agreement and disagreement escalation.
SELECT id, submission_id, assignment_id, reviewer_id, reviewer_kind, rubric_id,
       scores, verdict, feedback, created_at
FROM verify.reviews
WHERE submission_id = sqlc.arg('submission_id')
  AND reviewer_kind = 'peer'
ORDER BY created_at, id;

-- name: InsertReview :one
INSERT INTO verify.reviews (
  id, submission_id, assignment_id, reviewer_id, reviewer_kind,
  rubric_id, scores, verdict, feedback, created_at
) VALUES (
  sqlc.arg('id'), sqlc.arg('submission_id'), sqlc.arg('assignment_id'),
  sqlc.arg('reviewer_id'), sqlc.arg('reviewer_kind'), sqlc.arg('rubric_id'),
  sqlc.arg('scores'), sqlc.arg('verdict'), sqlc.arg('feedback'), sqlc.arg('created_at')
)
RETURNING id, submission_id, assignment_id, reviewer_id, reviewer_kind,
          rubric_id, scores, verdict, feedback, created_at;

-- name: CompleteAssignment :execrows
UPDATE verify.assignments
SET state = 'completed'
WHERE id = sqlc.arg('id') AND state = 'assigned';

-- name: HasReviewedSubmissions :one
-- Conflict of interest: the reviewer already reviewed one of the student's
-- earlier attempts for the same mission (05-domain-rules §7).
SELECT EXISTS (
  SELECT 1
  FROM verify.reviews
  WHERE reviewer_id = sqlc.arg('reviewer_id')
    AND submission_id = ANY(sqlc.arg('submission_ids')::uuid[])
) AS reviewed;
