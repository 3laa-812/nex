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
INSERT INTO learning.skill_state (user_id, skill_id, level, confidence, updated_at)
VALUES ($1, $2, $3, $4, now())
ON CONFLICT (user_id, skill_id) DO UPDATE
SET level = EXCLUDED.level,
    confidence = EXCLUDED.confidence,
    updated_at = now();

-- name: ListSkillState :many
SELECT user_id, skill_id, level, confidence, updated_at
FROM learning.skill_state
WHERE user_id = $1
ORDER BY skill_id;
