-- +goose Up
CREATE SCHEMA IF NOT EXISTS evidence;

-- Evidence is the proof ledger (03-database §9): every skill claim a student
-- makes must trace back to one immutable row here. Rows are append-only; the
-- confidence engine (05-domain-rules §8) recomputes from occurred_at and never
-- edits history. Correction happens by inserting a row that supersedes an old
-- one, never by mutating the old row.
CREATE TABLE evidence.evidence_items (
  id             uuid        PRIMARY KEY,
  student_id     uuid        NOT NULL,
  skill_id       uuid        NOT NULL,
  kind           text        NOT NULL CHECK (kind IN (
                   'live_defense','mentor_review','company_review',
                   'practical_task','peer_review')),
  review_id      uuid,
  submission_id  uuid,
  reviewer_id    uuid,
  level          smallint    NOT NULL CHECK (level BETWEEN 1 AND 4),
  occurred_at    timestamptz NOT NULL,
  content_hash   bytea       NOT NULL,
  supersedes_id  uuid        REFERENCES evidence.evidence_items(id),
  created_at     timestamptz NOT NULL DEFAULT now()
);

-- The confidence engine walks one student's evidence newest-first per skill.
CREATE INDEX evidence_items_student_skill_idx
  ON evidence.evidence_items (student_id, skill_id, occurred_at DESC);

-- Append-only by rule (03-database §9): UPDATE and DELETE raise, so no code
-- path can edit or delete a ledger row. The same guard the mission process
-- log carries; corrections are new rows, never mutations.
-- +goose StatementBegin
CREATE FUNCTION evidence.deny_mutation() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'evidence.evidence_items is append-only';
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER evidence_items_no_update
  BEFORE UPDATE ON evidence.evidence_items
  FOR EACH ROW EXECUTE FUNCTION evidence.deny_mutation();

CREATE TRIGGER evidence_items_no_delete
  BEFORE DELETE ON evidence.evidence_items
  FOR EACH ROW EXECUTE FUNCTION evidence.deny_mutation();

-- +goose Down
-- Forward-only by policy (migrations embed the same rule as every module):
-- dropping the ledger would destroy proof history, so the down migration is
-- a no-op. The trigger functions stay; they only guard rows.
SELECT 1;