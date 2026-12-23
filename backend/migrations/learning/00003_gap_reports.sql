-- +goose Up
-- Skill state source and the gap report projection (03-database §5,
-- 05-domain-rules §4). Evidence summary rows are authoritative; roadmap
-- progress only fills skills that have no evidence yet.
ALTER TABLE learning.skill_state
  ADD COLUMN source text NOT NULL DEFAULT 'roadmap'
  CHECK (source IN ('roadmap','evidence'));

-- Projection rebuilt by the learning.gap consumer from skill_state and the
-- role requirements. Mutable: it can be deleted and rebuilt at any time.
CREATE TABLE learning.gap_reports (
  student_id  uuid        NOT NULL,
  role_id     uuid        NOT NULL,
  items       jsonb       NOT NULL,
  computed_at timestamptz NOT NULL,
  PRIMARY KEY (student_id, role_id)
);

-- +goose Down
SELECT 1;
