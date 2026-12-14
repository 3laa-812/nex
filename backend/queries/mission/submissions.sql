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
