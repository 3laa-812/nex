-- +goose Up
-- Skill state (M4-T2 contract): per-user skill level and confidence.
CREATE TABLE learning.skill_state (
  user_id    uuid        NOT NULL,
  skill_id   uuid        NOT NULL,
  level      smallint    NOT NULL DEFAULT 0 CHECK (level BETWEEN 0 AND 4),
  confidence double precision NOT NULL DEFAULT 0 CHECK (confidence BETWEEN 0 AND 1),
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, skill_id)
);
CREATE INDEX skill_state_user_idx ON learning.skill_state (user_id);
