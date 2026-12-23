-- name: GetEnrollmentForSubmit :one
SELECT id, mission_id, student_id, team_id, state, created_at
FROM mission.enrollments
WHERE mission_id = sqlc.arg('mission_id') AND student_id = sqlc.arg('student_id');

-- name: GetTeamForSubmit :one
SELECT id, mission_id, name, created_by, max_members, member_count, created_at
FROM mission.teams
WHERE id = sqlc.arg('id');

-- name: IsTeamMember :one
SELECT EXISTS (
  SELECT 1 FROM mission.team_members
  WHERE team_id = sqlc.arg('team_id') AND student_id = sqlc.arg('student_id')
) AS member;

-- name: InsertSubmission :one
INSERT INTO mission.submissions (
  id, mission_id, team_id, submitted_by, state, summary, repo_url, commit_sha,
  attempt, submitted_at
) VALUES (
  sqlc.arg('id'), sqlc.arg('mission_id'), sqlc.arg('team_id'),
  sqlc.arg('submitted_by'), 'submitted', sqlc.arg('summary'),
  sqlc.arg('repo_url'), sqlc.arg('commit_sha'), 1, now()
)
RETURNING *;

-- name: InsertSubmissionArtifact :exec
INSERT INTO mission.submission_artifacts (submission_id, media_id, deliverable_key)
VALUES (sqlc.arg('submission_id'), sqlc.arg('media_id'), sqlc.arg('deliverable_key'));

-- name: GetSubmission :one
SELECT * FROM mission.submissions WHERE id = sqlc.arg('id');

-- name: ListSubmissionArtifacts :many
SELECT media_id, deliverable_key
FROM mission.submission_artifacts
WHERE submission_id = sqlc.arg('submission_id')
ORDER BY deliverable_key, media_id;

-- name: MarkSubmissionResubmitted :one
-- Only a submission that needs revision moves, so a retry cannot add an
-- attempt. The guard lives in the UPDATE.
UPDATE mission.submissions
SET state = 'submitted', attempt = attempt + 1, submitted_at = now(),
    version = version + 1
WHERE id = sqlc.arg('id') AND state = 'needs_revision'
RETURNING *;

-- name: SetSubmissionSnapshotKey :execrows
-- The job writes the key once. A row that already has one keeps it, so a
-- retried job changes nothing.
UPDATE mission.submissions
SET snapshot_key = sqlc.arg('snapshot_key'), version = version + 1
WHERE id = sqlc.arg('id') AND snapshot_key IS NULL;

-- name: ListTeamMemberIDs :many
-- Team members are excluded from reviewing their own team's submission
-- (05-domain-rules §7 conflict of interest).
SELECT student_id
FROM mission.team_members
WHERE team_id = sqlc.arg('team_id')
ORDER BY student_id;

-- name: ListPreviousSubmissionIDs :many
-- Earlier submissions by the same student for the same mission, for the
-- "keep a second opinion" conflict rule.
SELECT id
FROM mission.submissions
WHERE mission_id = sqlc.arg('mission_id')
  AND submitted_by = sqlc.arg('student_id')
  AND id <> sqlc.arg('exclude_id')
ORDER BY created_at, id;

-- name: MarkSubmissionInReview :execrows
-- Assignment moves submitted -> in_review with a guarded update.
UPDATE mission.submissions
SET state = 'in_review', version = version + 1
WHERE id = sqlc.arg('id') AND state = 'submitted';

-- name: ResetSubmissionToSubmitted :execrows
-- Expiring an overdue assignment returns the submission to the pool.
UPDATE mission.submissions
SET state = 'submitted', version = version + 1
WHERE id = sqlc.arg('id') AND state = 'in_review';

-- name: GetSubmissionReviewContext :one
SELECT s.id, s.mission_id, s.submitted_by, s.team_id, s.attempt, s.state,
       s.summary, s.repo_url, s.commit_sha, s.snapshot_key, s.submitted_at,
       m.title, m.rubric_id, m.difficulty, m.skill_ids
FROM mission.submissions s
JOIN mission.missions m ON m.id = s.mission_id
WHERE s.id = sqlc.arg('id');

-- name: ListProcessLogAuthors :many
SELECT DISTINCT author_id
FROM mission.process_log
WHERE submission_id = sqlc.arg('submission_id')
ORDER BY author_id;

-- name: MarkSubmissionReviewed :execrows
UPDATE mission.submissions
SET state = sqlc.arg('state'), version = version + 1
WHERE id = sqlc.arg('id') AND state = 'in_review';

-- name: ListSubmissionsAwaitingReview :many
-- Submissions still in submitted state, for the assignment sweep retry.
SELECT s.id, s.mission_id, s.submitted_by, s.team_id, s.attempt, m.skill_ids
FROM mission.submissions s
JOIN mission.missions m ON m.id = s.mission_id
WHERE s.state = 'submitted'
ORDER BY s.submitted_at NULLS FIRST, s.id
LIMIT sqlc.arg('limit');
