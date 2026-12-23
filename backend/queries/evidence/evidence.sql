-- name: InsertEvidenceItem :one
-- The ledger is append-only (the deny_mutation trigger enforces it); every
-- row carries a content hash so tampering with storage is detectable.
INSERT INTO evidence.evidence_items (
  id, student_id, skill_id, kind, review_id, submission_id,
  reviewer_id, level, occurred_at, content_hash, supersedes_id
) VALUES (
  sqlc.arg('id'), sqlc.arg('student_id'), sqlc.arg('skill_id'),
  sqlc.arg('kind'), sqlc.narg('review_id'), sqlc.narg('submission_id'),
  sqlc.narg('reviewer_id'), sqlc.arg('level'), sqlc.arg('occurred_at'),
  sqlc.arg('content_hash'), sqlc.narg('supersedes_id')
)
RETURNING id, student_id, skill_id, kind, review_id, submission_id,
          reviewer_id, level, occurred_at, content_hash, supersedes_id, created_at;

-- name: ListEvidenceByStudentSkill :many
-- Newest first per skill; the confidence engine walks this (05-domain-rules §8).
SELECT id, student_id, skill_id, kind, review_id, submission_id,
       reviewer_id, level, occurred_at, content_hash, supersedes_id, created_at
FROM evidence.evidence_items
WHERE student_id = sqlc.arg('student_id')
  AND skill_id = sqlc.arg('skill_id')
ORDER BY occurred_at DESC, id DESC;

-- name: ListEvidenceByStudent :many
-- All of one student's evidence, newest first. Powers the /me/evidence read.
SELECT id, student_id, skill_id, kind, review_id, submission_id,
       reviewer_id, level, occurred_at, content_hash, supersedes_id, created_at
FROM evidence.evidence_items
WHERE student_id = sqlc.arg('student_id')
ORDER BY occurred_at DESC, id DESC;

-- name: UpsertSkillConfidence :exec
-- The confidence projection (evidence.skill_confidence). Natural
-- idempotency: recomputation overwrites, and the row is guarded by the
-- computed_at check in the application so an older recompute never wins.
INSERT INTO evidence.skill_confidence (
  student_id, skill_id, level, confidence, reasons, computed_at
) VALUES (
  sqlc.arg('student_id'), sqlc.arg('skill_id'), sqlc.arg('level'),
  sqlc.arg('confidence'), sqlc.arg('reasons'), sqlc.arg('computed_at')
)
ON CONFLICT (student_id, skill_id) DO UPDATE SET
  level       = EXCLUDED.level,
  confidence  = EXCLUDED.confidence,
  reasons     = EXCLUDED.reasons,
  computed_at = EXCLUDED.computed_at
WHERE EXCLUDED.computed_at > evidence.skill_confidence.computed_at;

-- name: LockConfidencePair :exec
-- Serialises recomputation for one (student, skill) while keeping the lock
-- for the whole transaction (05-domain-rules §8: advisory lock per pair).
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg('lock_key'), 0));

-- name: ListConfidenceByStudent :many
-- The projection rows of one student, for the /me/skills read.
SELECT student_id, skill_id, level, confidence, reasons, computed_at
FROM evidence.skill_confidence
WHERE student_id = sqlc.arg('student_id');

-- name: GetProfileSettings :one
-- One student's visibility preference. Missing means private.
SELECT student_id, visibility, hidden_skill_ids, updated_at
FROM evidence.profile_settings
WHERE student_id = sqlc.arg('student_id');

-- name: UpsertProfileSettings :one
-- Replaces the visibility preference and the hidden skill list.
INSERT INTO evidence.profile_settings (student_id, visibility, hidden_skill_ids)
VALUES (
  sqlc.arg('student_id'), sqlc.arg('visibility'), sqlc.arg('hidden_skill_ids')
)
ON CONFLICT (student_id) DO UPDATE SET
  visibility       = EXCLUDED.visibility,
  hidden_skill_ids = EXCLUDED.hidden_skill_ids
RETURNING student_id, visibility, hidden_skill_ids, updated_at;

-- name: ListEligiblePeers :many
-- Students with a verified evidence item at level 2 or more in any mission
-- skill (any skill when the mission declares none), newest evidence first.
SELECT student_id
FROM evidence.evidence_items
WHERE level >= 2
  AND (
    cardinality(sqlc.arg('skill_ids')::uuid[]) = 0
    OR skill_id = ANY(sqlc.arg('skill_ids')::uuid[])
  )
GROUP BY student_id
ORDER BY MAX(occurred_at) DESC, student_id
LIMIT sqlc.arg('page_limit');

-- name: ListStudentsWithEvidence :many
-- Keyset over (student_id) of the distinct students holding evidence, for
-- the nightly decay job and the admin rebuild. Passing a nil uuid for
-- 'after' starts from the beginning.
SELECT DISTINCT student_id
FROM evidence.evidence_items
WHERE (sqlc.narg('after')::uuid IS NULL OR student_id > sqlc.narg('after')::uuid)
ORDER BY student_id
LIMIT sqlc.arg('page_size');