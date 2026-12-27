-- +goose Up
-- D-39 & D-40: Per-mission configurable attempt limit (NULL = unlimited) and optional deadline.
ALTER TABLE mission.missions
  ADD COLUMN IF NOT EXISTS max_attempts integer CHECK (max_attempts IS NULL OR max_attempts >= 1),
  ADD COLUMN IF NOT EXISTS deadline_at  timestamptz;

-- D-43: Pin each submission attempt to the exact published Mission and Rubric versions
-- active when the attempt started.
ALTER TABLE mission.submissions
  ADD COLUMN IF NOT EXISTS mission_version integer NOT NULL DEFAULT 1 CHECK (mission_version >= 1),
  ADD COLUMN IF NOT EXISTS rubric_version  integer NOT NULL DEFAULT 1 CHECK (rubric_version >= 1);

-- +goose Down
SELECT 1;
