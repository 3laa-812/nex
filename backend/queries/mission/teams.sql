-- name: InsertTeam :one
INSERT INTO mission.teams (id, mission_id, name, created_by, max_members, member_count)
VALUES ($1, $2, $3, $4, $5, 1)
RETURNING id, mission_id, name, created_by, max_members, member_count, created_at;

-- name: GetTeam :one
SELECT id, mission_id, name, created_by, max_members, member_count, created_at
FROM mission.teams
WHERE id = $1;

-- name: GetTeamForUpdate :one
SELECT id, mission_id, name, created_by, max_members, member_count, created_at
FROM mission.teams
WHERE id = $1
FOR UPDATE;

-- name: IncrementTeamMember :one
UPDATE mission.teams
SET member_count = member_count + 1
WHERE id = $1 AND member_count < max_members
RETURNING id, mission_id, name, created_by, max_members, member_count, created_at;

-- name: DecrementTeamMember :one
UPDATE mission.teams
SET member_count = member_count - 1
WHERE id = $1 AND member_count > 0
RETURNING id, mission_id, name, created_by, max_members, member_count, created_at;

-- name: InsertTeamMember :exec
INSERT INTO mission.team_members (team_id, student_id)
VALUES ($1, $2)
ON CONFLICT (team_id, student_id) DO NOTHING;

-- name: GetTeamMember :one
SELECT team_id, student_id, role, joined_at
FROM mission.team_members
WHERE team_id = $1 AND student_id = $2;

-- name: DeleteTeamMember :execrows
DELETE FROM mission.team_members
WHERE team_id = $1 AND student_id = $2;

-- name: RosterFrozen :one
SELECT EXISTS (
  SELECT 1 FROM mission.submissions
  WHERE team_id = $1 AND state <> 'draft'
) AS frozen;

-- name: SetEnrollmentTeam :exec
INSERT INTO mission.enrollments (id, mission_id, student_id, team_id)
VALUES ($1, $2, $3, $4)
ON CONFLICT (mission_id, student_id) DO UPDATE
SET team_id = EXCLUDED.team_id;

-- name: ClearEnrollmentTeam :exec
UPDATE mission.enrollments
SET team_id = NULL
WHERE mission_id = $1 AND student_id = $2;
