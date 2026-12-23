-- name: GetTopicProgress :one
SELECT user_id, roadmap_id, topic_id, status, note, version, updated_at
FROM learning.topic_progress
WHERE user_id = $1 AND roadmap_id = $2 AND topic_id = $3;

-- name: ListTopicProgressByRoadmap :many
SELECT user_id, roadmap_id, topic_id, status, note, version, updated_at
FROM learning.topic_progress
WHERE user_id = $1 AND roadmap_id = $2;

-- name: InsertTopicProgress :one
INSERT INTO learning.topic_progress (user_id, roadmap_id, topic_id, status, note)
VALUES ($1, $2, $3, $4, $5)
RETURNING user_id, roadmap_id, topic_id, status, note, version, updated_at;

-- name: UpdateTopicProgress :one
UPDATE learning.topic_progress
SET status = $5, note = $6, version = version + 1, updated_at = now()
WHERE user_id = $1 AND roadmap_id = $2 AND topic_id = $3 AND version = $4
RETURNING user_id, roadmap_id, topic_id, status, note, version, updated_at;

-- name: RecordActivityDay :exec
INSERT INTO learning.activity_days (user_id, day, count)
VALUES ($1, $2, $3)
ON CONFLICT (user_id, day) DO UPDATE SET count = learning.activity_days.count + $3;

-- name: ListActivityDays :many
SELECT user_id, day, count
FROM learning.activity_days
WHERE user_id = $1 AND day >= $2
ORDER BY day;

-- name: ListTopicProgressByUser :many
SELECT user_id, roadmap_id, topic_id, status, note, version, updated_at
FROM learning.topic_progress
WHERE user_id = $1;

-- name: UpsertSkillState :exec
INSERT INTO learning.skill_state (user_id, skill_id, level, confidence, source, updated_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, skill_id) DO UPDATE
SET level = EXCLUDED.level,
    confidence = EXCLUDED.confidence,
    source = EXCLUDED.source,
    updated_at = EXCLUDED.updated_at
WHERE EXCLUDED.updated_at >= learning.skill_state.updated_at
  AND (learning.skill_state.source = 'roadmap' OR EXCLUDED.source = 'evidence');

-- name: ListSkillState :many
SELECT user_id, skill_id, level, confidence, updated_at
FROM learning.skill_state
WHERE user_id = $1
ORDER BY skill_id;

-- name: ListUserIDsByRoadmap :many
SELECT DISTINCT user_id
FROM learning.topic_progress
WHERE roadmap_id = $1
ORDER BY user_id;

-- name: GetGapReport :one
SELECT student_id, role_id, items, computed_at
FROM learning.gap_reports
WHERE student_id = $1 AND role_id = $2;

-- name: LatestGapReport :one
SELECT student_id, role_id, items, computed_at
FROM learning.gap_reports
WHERE student_id = sqlc.arg('student_id')
ORDER BY computed_at DESC
LIMIT 1;

-- name: UpsertGapReport :exec
INSERT INTO learning.gap_reports (student_id, role_id, items, computed_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (student_id, role_id) DO UPDATE
SET items = EXCLUDED.items,
    computed_at = EXCLUDED.computed_at
WHERE EXCLUDED.computed_at >= learning.gap_reports.computed_at;

-- name: GetActiveStudentRoadmap :one
SELECT id, student_id, roadmap_id, roadmap_version, status, target_date, created_at
FROM learning.student_roadmaps
WHERE student_id = $1 AND roadmap_id = $2 AND status = 'active';

-- name: GetStudentRoadmap :one
SELECT id, student_id, roadmap_id, roadmap_version, status, target_date, created_at
FROM learning.student_roadmaps
WHERE student_id = $1 AND roadmap_id = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: ListStudentRoadmaps :many
SELECT id, student_id, roadmap_id, roadmap_version, status, target_date, created_at
FROM learning.student_roadmaps
WHERE student_id = $1
ORDER BY created_at DESC;

-- name: InsertStudentRoadmap :one
INSERT INTO learning.student_roadmaps (id, student_id, roadmap_id, roadmap_version, target_date)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (student_id, roadmap_id) WHERE status = 'active' DO NOTHING
RETURNING id, student_id, roadmap_id, roadmap_version, status, target_date, created_at;

-- name: InsertTopicNote :one
INSERT INTO learning.topic_notes (id, student_id, topic_id, body, client_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (student_id, client_id) DO NOTHING
RETURNING id, student_id, topic_id, body, client_id, created_at;

-- name: GetTopicNoteByClient :one
SELECT id, student_id, topic_id, body, client_id, created_at
FROM learning.topic_notes
WHERE student_id = $1 AND client_id = $2;

-- name: ListTopicNotes :many
SELECT id, student_id, topic_id, body, client_id, created_at
FROM learning.topic_notes
WHERE student_id = $1 AND topic_id = $2
ORDER BY created_at;

-- name: UpsertAdvisorAnswers :exec
INSERT INTO learning.advisor_answers (student_id, answers)
VALUES ($1, $2)
ON CONFLICT (student_id) DO UPDATE
SET answers = EXCLUDED.answers, updated_at = now();

-- name: GetAdvisorAnswers :one
SELECT student_id, answers, updated_at
FROM learning.advisor_answers
WHERE student_id = $1;

-- name: UpsertStreakState :exec
INSERT INTO learning.streak_state (student_id, current_days, longest_days, last_day, freezes_left, freezes_reset_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, now())
ON CONFLICT (student_id) DO UPDATE
SET current_days = EXCLUDED.current_days,
    longest_days = EXCLUDED.longest_days,
    last_day = EXCLUDED.last_day,
    freezes_left = EXCLUDED.freezes_left,
    freezes_reset_at = EXCLUDED.freezes_reset_at,
    updated_at = now();

-- name: GetStreakState :one
SELECT student_id, current_days, longest_days, last_day, freezes_left, freezes_reset_at, updated_at
FROM learning.streak_state
WHERE student_id = $1;

-- name: ListActivityUserIDs :many
SELECT DISTINCT user_id
FROM learning.activity_days
ORDER BY user_id;
