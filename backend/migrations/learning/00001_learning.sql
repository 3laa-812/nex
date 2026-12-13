-- +goose Up
-- Learning module (M4-T1): per-user roadmap progress, topic notes, activity
-- days and streaks. No other module reads these tables.
CREATE SCHEMA IF NOT EXISTS learning;

CREATE TABLE learning.topic_progress (
  user_id    uuid        NOT NULL,
  roadmap_id uuid        NOT NULL,
  topic_id   uuid        NOT NULL,
  status     text        NOT NULL DEFAULT 'not_started'
             CHECK (status IN ('not_started','in_progress','done')),
  note       text        NOT NULL DEFAULT '',
  version    int         NOT NULL DEFAULT 1,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, roadmap_id, topic_id)
);
CREATE INDEX topic_progress_user_roadmap_idx ON learning.topic_progress (user_id, roadmap_id);

CREATE TRIGGER topic_progress_touch_updated_at
BEFORE UPDATE ON learning.topic_progress
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

CREATE TABLE learning.activity_days (
  user_id uuid NOT NULL,
  day     date NOT NULL,
  count   int  NOT NULL DEFAULT 0 CHECK (count >= 0),
  PRIMARY KEY (user_id, day)
);
CREATE INDEX activity_days_user_day_idx ON learning.activity_days (user_id, day DESC);
