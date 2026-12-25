-- name: PurgeLearningTopicProgress :exec
DELETE FROM learning.topic_progress WHERE user_id = sqlc.arg('user_id');

-- name: PurgeLearningActivityDays :exec
DELETE FROM learning.activity_days WHERE user_id = sqlc.arg('user_id');

-- name: PurgeLearningSkillState :exec
DELETE FROM learning.skill_state WHERE user_id = sqlc.arg('user_id');

-- name: PurgeLearningGapReports :exec
DELETE FROM learning.gap_reports WHERE student_id = sqlc.arg('user_id');

-- name: PurgeLearningStudentRoadmaps :exec
DELETE FROM learning.student_roadmaps WHERE student_id = sqlc.arg('user_id');

-- name: PurgeLearningTopicNotes :exec
DELETE FROM learning.topic_notes WHERE student_id = sqlc.arg('user_id');

-- name: PurgeLearningAdvisorAnswers :exec
DELETE FROM learning.advisor_answers WHERE student_id = sqlc.arg('user_id');

-- name: PurgeLearningStreakState :exec
DELETE FROM learning.streak_state WHERE student_id = sqlc.arg('user_id');
