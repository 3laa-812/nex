-- +goose Up
-- M5 script metadata, branching, terminal steps and the reflection contract
-- from docs/BE/03-database.md section 6.

ALTER TABLE sim.simulations
  ADD COLUMN IF NOT EXISTS situation    text     NOT NULL DEFAULT 'debugging',
  ADD COLUMN IF NOT EXISTS difficulty   smallint NOT NULL DEFAULT 1 CHECK (difficulty BETWEEN 1 AND 3),
  ADD COLUMN IF NOT EXISTS duration_min smallint NOT NULL DEFAULT 30,
  ADD COLUMN IF NOT EXISTS skill_ids    uuid[]   NOT NULL DEFAULT '{}';

ALTER TABLE sim.simulation_steps
  ADD COLUMN IF NOT EXISTS terminal boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS next     jsonb   NOT NULL DEFAULT '{}'::jsonb;

ALTER TABLE sim.simulation_runs
  ADD COLUMN IF NOT EXISTS sim_version integer NOT NULL DEFAULT 1;

DROP TABLE IF EXISTS sim.reflections;
CREATE TABLE sim.reflections (
  run_id    uuid     PRIMARY KEY REFERENCES sim.simulation_runs(id) ON DELETE CASCADE,
  enjoyed   smallint NOT NULL CHECK (enjoyed BETWEEN 1 AND 5),
  stress    smallint NOT NULL CHECK (stress BETWEEN 1 AND 5),
  repeat_it boolean  NOT NULL,
  note      text,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS sim.career_fit_reports (
  student_id    uuid     PRIMARY KEY,
  based_on_runs integer  NOT NULL,
  result        jsonb    NOT NULL,
  computed_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS sim_runs_user_idx ON sim.simulation_runs (user_id, started_at DESC);

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
