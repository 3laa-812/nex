-- +goose Up
-- D-29 & D-30: Multiple active Career Targets per student (max 3 enforced in app).
CREATE TABLE IF NOT EXISTS learning.career_targets (
  id             uuid        PRIMARY KEY,
  user_id        uuid        NOT NULL,
  role_id        uuid        NOT NULL,
  active         boolean     NOT NULL DEFAULT true,
  activated_at   timestamptz NOT NULL DEFAULT now(),
  deactivated_at timestamptz
);
CREATE INDEX IF NOT EXISTS career_targets_user_active_idx
  ON learning.career_targets (user_id, active);

-- Prevent duplicate active role targets for the same user.
CREATE UNIQUE INDEX IF NOT EXISTS career_targets_user_role_active_uidx
  ON learning.career_targets (user_id, role_id)
  WHERE active = true;

-- D-10: Personal roadmap overlays (student add/hide topics, mentor suggestions)
-- without mutating immutable published roadmap versions.
CREATE TABLE IF NOT EXISTS learning.roadmap_overlays (
  id           uuid        PRIMARY KEY,
  user_id      uuid        NOT NULL,
  roadmap_id   uuid        NOT NULL,
  action       text        NOT NULL CHECK (action IN ('add_topic','hide_topic')),
  topic_id     uuid,
  custom_title text,
  suggested_by uuid,
  status       text        NOT NULL DEFAULT 'accepted' CHECK (status IN ('pending','accepted','rejected')),
  created_at   timestamptz NOT NULL DEFAULT now(),
  resolved_at  timestamptz
);
CREATE INDEX IF NOT EXISTS roadmap_overlays_user_roadmap_idx
  ON learning.roadmap_overlays (user_id, roadmap_id, created_at DESC);

-- +goose Down
SELECT 1;
