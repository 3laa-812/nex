-- name: SetMissionPurgeUser :exec
SELECT set_config('nex.purge_user', sqlc.arg('user_id')::text, true);

-- name: DecrementMissionTeamCountsForUser :exec
UPDATE mission.teams t
SET member_count = GREATEST(t.member_count - 1, 0)
FROM mission.team_members tm
WHERE tm.team_id = t.id AND tm.student_id = sqlc.arg('user_id');

-- name: PurgeMissionTeamMemberships :exec
DELETE FROM mission.team_members WHERE student_id = sqlc.arg('user_id');

-- name: PurgeMissionEnrollments :exec
DELETE FROM mission.enrollments WHERE student_id = sqlc.arg('user_id');

-- name: PurgeMissionProcessLogByAuthor :exec
DELETE FROM mission.process_log WHERE author_id = sqlc.arg('user_id');

-- name: PurgeMissionProcessLogForIndividualSubmissions :exec
DELETE FROM mission.process_log
WHERE submission_id IN (
  SELECT id FROM mission.submissions
  WHERE submitted_by = sqlc.arg('user_id') AND team_id IS NULL
);

-- name: PurgeMissionArtifactsForIndividualSubmissions :exec
DELETE FROM mission.submission_artifacts
WHERE submission_id IN (
  SELECT id FROM mission.submissions
  WHERE submitted_by = sqlc.arg('user_id') AND team_id IS NULL
);

-- name: PurgeMissionIndividualSubmissions :exec
DELETE FROM mission.submissions
WHERE submitted_by = sqlc.arg('user_id') AND team_id IS NULL;

-- name: EraseMissionTeamSubmitter :exec
UPDATE mission.submissions
SET submitted_by = '00000000-0000-0000-0000-000000000000'::uuid
WHERE submitted_by = sqlc.arg('user_id') AND team_id IS NOT NULL;

-- name: EraseMissionTeamCreator :exec
UPDATE mission.teams
SET created_by = '00000000-0000-0000-0000-000000000000'::uuid
WHERE created_by = sqlc.arg('user_id');
