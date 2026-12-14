-- name: ListPublishedMissions :many
SELECT id, slug, track_id, title, brief, kind, team_min, team_max, difficulty,
       est_hours, skill_ids, rubric_id, deliverables, source, status, version,
       created_at, updated_at
FROM mission.missions
WHERE status = 'published'
  AND (sqlc.narg('track_id')::uuid IS NULL OR track_id = sqlc.narg('track_id'))
  AND (sqlc.narg('skill_id')::uuid IS NULL OR sqlc.narg('skill_id') = ANY(skill_ids))
  AND (difficulty, id) > (sqlc.arg('after_difficulty')::smallint, sqlc.arg('after_id')::uuid)
ORDER BY difficulty, id
LIMIT sqlc.arg('limit');

-- name: GetPublishedMission :one
SELECT id, slug, track_id, title, brief, kind, team_min, team_max, difficulty,
       est_hours, skill_ids, rubric_id, deliverables, source, status, version,
       created_at, updated_at
FROM mission.missions
WHERE id = $1 AND status = 'published';

-- name: Enroll :one
INSERT INTO mission.enrollments (id, mission_id, student_id)
VALUES ($1, $2, $3)
ON CONFLICT (mission_id, student_id) DO UPDATE
SET mission_id = mission.enrollments.mission_id
RETURNING id, mission_id, student_id, team_id, state, created_at;
