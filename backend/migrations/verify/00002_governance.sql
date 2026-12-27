-- +goose Up
-- D-33: Immutable admin reviewer reassignment history.
CREATE TABLE IF NOT EXISTS verify.reassignments (
  id               uuid        PRIMARY KEY,
  submission_id    uuid        NOT NULL,
  from_reviewer_id uuid        NOT NULL,
  to_reviewer_id   uuid        NOT NULL,
  admin_id         uuid        NOT NULL,
  reason           text        NOT NULL CHECK (btrim(reason) <> ''),
  created_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS reassignments_submission_idx
  ON verify.reassignments (submission_id, created_at DESC);

-- D-34: Audited conflict-of-interest overrides.
CREATE TABLE IF NOT EXISTS verify.coi_overrides (
  id            uuid        PRIMARY KEY,
  submission_id uuid        NOT NULL,
  reviewer_id   uuid        NOT NULL,
  admin_id      uuid        NOT NULL,
  reason        text        NOT NULL CHECK (btrim(reason) <> ''),
  created_at    timestamptz NOT NULL DEFAULT now()
);

-- D-36: Final admin adjudication records for material reviewer disagreement.
CREATE TABLE IF NOT EXISTS verify.adjudications (
  id                  uuid        PRIMARY KEY,
  submission_id       uuid        NOT NULL UNIQUE,
  admin_id            uuid        NOT NULL,
  final_verdict       text        NOT NULL CHECK (final_verdict IN ('verified','needs_revision')),
  reason              text        NOT NULL CHECK (btrim(reason) <> ''),
  deviated_from_first boolean     NOT NULL DEFAULT false,
  deviated_from_two   boolean     NOT NULL DEFAULT false,
  decided_at          timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
SELECT 1;
