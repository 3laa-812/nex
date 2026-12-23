-- +goose Up
-- verify schema (03-database §8): reviewers, weekly capacity, assignments and
-- immutable reviews. Capacity is a guarded counter claim; assignments are
-- unique per (submission, reviewer).

CREATE SCHEMA IF NOT EXISTS verify;

CREATE TABLE verify.reviewers (
  user_id    uuid        PRIMARY KEY,
  skill_ids  uuid[]      NOT NULL DEFAULT '{}',
  weekly_cap smallint    NOT NULL DEFAULT 5 CHECK (weekly_cap BETWEEN 0 AND 50),
  active     boolean     NOT NULL DEFAULT true,
  kind       text        NOT NULL DEFAULT 'mentor' CHECK (kind IN ('mentor','peer','company')),
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER reviewers_touch_updated_at
  BEFORE UPDATE ON verify.reviewers
  FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

CREATE TABLE verify.reviewer_capacity (
  reviewer_id uuid NOT NULL REFERENCES verify.reviewers(user_id) ON DELETE CASCADE,
  week_start  date NOT NULL,
  max_reviews int  NOT NULL,
  assigned    int  NOT NULL DEFAULT 0 CHECK (assigned >= 0 AND assigned <= max_reviews),
  PRIMARY KEY (reviewer_id, week_start)
);

-- Serves the weekly capacity rollover and the assignment candidate lookup.
CREATE INDEX reviewer_capacity_week_idx ON verify.reviewer_capacity (week_start);

CREATE TABLE verify.assignments (
  id            uuid        PRIMARY KEY,
  submission_id uuid        NOT NULL,
  reviewer_id   uuid        NOT NULL REFERENCES verify.reviewers(user_id),
  reviewer_kind text        NOT NULL CHECK (reviewer_kind IN ('mentor','peer','company')),
  state         text        NOT NULL DEFAULT 'assigned' CHECK (state IN ('assigned','completed','declined','expired')),
  assigned_at   timestamptz NOT NULL DEFAULT now(),
  due_at        timestamptz NOT NULL,
  UNIQUE (submission_id, reviewer_id)
);

-- Serves the reviewer queue (M8-T4) and last-assignment ordering.
CREATE INDEX assignments_reviewer_idx ON verify.assignments (reviewer_id, state, due_at);
-- Serves the active-assignment check in the assignment consumer.
CREATE INDEX assignments_submission_state_idx ON verify.assignments (submission_id, state);
-- Serves the overdue-assignment sweep.
CREATE INDEX assignments_due_idx ON verify.assignments (due_at) WHERE state = 'assigned';

CREATE TABLE verify.reviews (
  id             uuid        PRIMARY KEY,
  submission_id  uuid        NOT NULL,
  assignment_id  uuid        NOT NULL REFERENCES verify.assignments(id),
  reviewer_id    uuid        NOT NULL,
  reviewer_kind  text        NOT NULL,
  rubric_id      uuid        NOT NULL,
  scores         jsonb       NOT NULL,
  verdict        text        NOT NULL CHECK (verdict IN ('verified','needs_revision')),
  feedback       text,
  created_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (submission_id, reviewer_id)
);

-- Serves the conflict-of-interest check for a reviewer's earlier reviews.
CREATE INDEX reviews_reviewer_idx ON verify.reviews (reviewer_id, submission_id);

-- +goose Down
SELECT 1;
