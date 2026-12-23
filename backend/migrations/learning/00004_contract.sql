-- +goose Up
-- Align learning with docs/BE/03-database.md section 5: document statuses,
-- started roadmaps, append-only notes, advisor answers and streak state.

ALTER TABLE learning.topic_progress DROP CONSTRAINT IF EXISTS topic_progress_status_check;
UPDATE learning.topic_progress SET status = CASE status
  WHEN 'not_started' THEN 'todo'
  WHEN 'in_progress' THEN 'doing'
  ELSE status END;
ALTER TABLE learning.topic_progress
  ALTER COLUMN status SET DEFAULT 'todo',
  ADD CONSTRAINT topic_progress_status_check CHECK (status IN ('todo','doing','done'));

CREATE TABLE IF NOT EXISTS learning.student_roadmaps (
  id              uuid        PRIMARY KEY,
  student_id      uuid        NOT NULL,
  roadmap_id      uuid        NOT NULL,
  roadmap_version integer     NOT NULL,
  status          text        NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused','completed')),
  target_date     date,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS student_roadmaps_active_uidx
  ON learning.student_roadmaps (student_id, roadmap_id) WHERE status = 'active';

CREATE TABLE IF NOT EXISTS learning.topic_notes (
  id         uuid        PRIMARY KEY,
  student_id uuid        NOT NULL,
  topic_id   uuid        NOT NULL,
  body       text        NOT NULL,
  client_id  uuid        NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (student_id, client_id)
);
CREATE INDEX IF NOT EXISTS topic_notes_topic_idx
  ON learning.topic_notes (student_id, topic_id, created_at);

CREATE TABLE IF NOT EXISTS learning.advisor_answers (
  student_id uuid        PRIMARY KEY,
  answers    jsonb       NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS learning.streak_state (
  student_id       uuid        PRIMARY KEY,
  current_days     integer     NOT NULL DEFAULT 0,
  longest_days     integer     NOT NULL DEFAULT 0,
  last_day         date,
  freezes_left     smallint    NOT NULL DEFAULT 2,
  freezes_reset_at date,
  updated_at       timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
