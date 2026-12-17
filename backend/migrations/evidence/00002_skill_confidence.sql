-- +goose Up
-- The confidence projection (03-database §9): one row per (student, skill),
-- recomputed as a pure function of evidence.evidence_items. It carries no
-- history and may be deleted and rebuilt at any time (the rebuild job), so
-- unlike the ledger it is fully mutable.
CREATE TABLE evidence.skill_confidence (
  student_id  uuid        NOT NULL,
  skill_id    uuid        NOT NULL,
  level       smallint    NOT NULL CHECK (level BETWEEN 1 AND 4),
  confidence  text        NOT NULL CHECK (confidence IN ('high','medium','low')),
  reasons     jsonb       NOT NULL,
  computed_at timestamptz NOT NULL,
  PRIMARY KEY (student_id, skill_id)
);

-- The decay job walks students whose evidence crossed a decay boundary.
CREATE INDEX skill_confidence_computed_idx ON evidence.skill_confidence (computed_at);

-- +goose Down
-- Forward-only by policy: the projection can always be rebuilt from the
-- ledger, but the down migration is kept a no-op like every other module.
SELECT 1;