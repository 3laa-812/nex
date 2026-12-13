-- +goose Up
CREATE SCHEMA IF NOT EXISTS sim;

CREATE TABLE sim.simulations (
  id         uuid        PRIMARY KEY,
  slug       text        NOT NULL UNIQUE,
  track_id   uuid        REFERENCES catalog.tracks(id),
  title      jsonb       NOT NULL,
  summary    jsonb       NOT NULL DEFAULT '{}'::jsonb,
  status     text        NOT NULL DEFAULT 'draft',
  version    integer     NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sim.simulation_steps (
  id             uuid        PRIMARY KEY,
  simulation_id  uuid        NOT NULL REFERENCES sim.simulations(id) ON DELETE CASCADE,
  position       integer     NOT NULL,
  prompt         jsonb       NOT NULL,
  options        jsonb       NOT NULL DEFAULT '[]'::jsonb,
  skill_weights  jsonb       NOT NULL DEFAULT '{}'::jsonb,
  created_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (simulation_id, position)
);

CREATE TABLE sim.simulation_runs (
  id             uuid        PRIMARY KEY,
  user_id        uuid        NOT NULL,
  simulation_id  uuid        NOT NULL REFERENCES sim.simulations(id),
  status         text        NOT NULL DEFAULT 'in_progress',
  score          integer     NOT NULL DEFAULT 0,
  started_at     timestamptz NOT NULL DEFAULT now(),
  completed_at   timestamptz,
  UNIQUE (user_id, simulation_id, started_at)
);

CREATE TABLE sim.simulation_run_steps (
  id             uuid        PRIMARY KEY,
  run_id         uuid        NOT NULL REFERENCES sim.simulation_runs(id) ON DELETE CASCADE,
  step_id        uuid        NOT NULL REFERENCES sim.simulation_steps(id),
  client_step_id text        NOT NULL,
  choice         text,
  result         jsonb       NOT NULL DEFAULT '{}'::jsonb,
  created_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (run_id, client_step_id)
);

CREATE TABLE sim.reflections (
  id         uuid        PRIMARY KEY,
  run_id     uuid        NOT NULL REFERENCES sim.simulation_runs(id) ON DELETE CASCADE,
  content    text        NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX sim_runs_user_idx ON sim.simulation_runs (user_id);
CREATE INDEX sim_steps_sim_idx ON sim.simulation_steps (simulation_id);
