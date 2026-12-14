-- +goose Up
CREATE SCHEMA IF NOT EXISTS mission;

CREATE TABLE mission.missions (
  id           uuid        PRIMARY KEY,
  slug         text        NOT NULL UNIQUE,
  track_id     uuid        REFERENCES catalog.tracks(id),
  title        jsonb       NOT NULL,
  brief        jsonb       NOT NULL,
  kind         text        NOT NULL CHECK (kind IN ('individual','team')),
  team_min     smallint    NOT NULL DEFAULT 1,
  team_max     smallint    NOT NULL DEFAULT 1 CHECK (team_max >= team_min),
  difficulty   smallint    NOT NULL CHECK (difficulty BETWEEN 1 AND 3),
  est_hours    smallint    NOT NULL,
  skill_ids    uuid[]      NOT NULL,
  rubric_id    uuid        NOT NULL,
  deliverables jsonb       NOT NULL DEFAULT '[]'::jsonb,
  source       text        NOT NULL DEFAULT 'internal' CHECK (source IN ('internal','mentor','company')),
  status       text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','review','published','archived')),
  version      integer     NOT NULL DEFAULT 1,
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX missions_published_idx ON mission.missions (status, difficulty, id);
CREATE INDEX missions_track_idx ON mission.missions (track_id, status);
CREATE INDEX missions_skills_idx ON mission.missions USING gin (skill_ids);

CREATE TABLE mission.teams (
  id           uuid        PRIMARY KEY,
  mission_id   uuid        NOT NULL REFERENCES mission.missions(id),
  name         text        NOT NULL,
  created_by   uuid        NOT NULL,
  max_members  smallint    NOT NULL CHECK (max_members >= 1),
  member_count smallint    NOT NULL DEFAULT 0 CHECK (member_count <= max_members),
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mission.team_members (
  team_id    uuid        NOT NULL REFERENCES mission.teams(id),
  student_id uuid        NOT NULL,
  role       text        NOT NULL DEFAULT 'member',
  joined_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (team_id, student_id)
);

CREATE TABLE mission.enrollments (
  id         uuid        PRIMARY KEY,
  mission_id uuid        NOT NULL REFERENCES mission.missions(id),
  student_id uuid        NOT NULL,
  team_id    uuid        REFERENCES mission.teams(id),
  state      text        NOT NULL DEFAULT 'active' CHECK (state IN ('active','submitted','completed','withdrawn')),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (mission_id, student_id)
);

CREATE TABLE mission.submissions (
  id             uuid        PRIMARY KEY,
  mission_id     uuid        NOT NULL REFERENCES mission.missions(id),
  team_id        uuid        REFERENCES mission.teams(id),
  submitted_by   uuid        NOT NULL,
  state          text        NOT NULL CHECK (state IN ('draft','submitted','in_review','verified','needs_revision')),
  summary        text,
  repo_url       text,
  commit_sha     text,
  snapshot_key   text,
  attempt        smallint    NOT NULL DEFAULT 1,
  version        integer     NOT NULL DEFAULT 1,
  created_at     timestamptz NOT NULL DEFAULT now(),
  submitted_at   timestamptz
);
CREATE INDEX submissions_mission_state_idx ON mission.submissions (mission_id, state);
CREATE INDEX submissions_user_idx ON mission.submissions (submitted_by, created_at DESC);

CREATE TABLE mission.submission_artifacts (
  submission_id  uuid NOT NULL REFERENCES mission.submissions(id),
  media_id       uuid NOT NULL,
  deliverable_key text NOT NULL,
  PRIMARY KEY (submission_id, media_id)
);

CREATE TABLE mission.process_log (
  id            uuid        NOT NULL,
  submission_id uuid        NOT NULL,
  author_id     uuid        NOT NULL,
  client_id     uuid        NOT NULL,
  kind          text        NOT NULL CHECK (kind IN ('decision','attempt','blocker','note','tradeoff')),
  body          jsonb       NOT NULL,
  created_at    timestamptz NOT NULL,
  received_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);
CREATE TABLE mission.process_log_default PARTITION OF mission.process_log DEFAULT;
CREATE INDEX process_log_submission_idx ON mission.process_log (submission_id, created_at);
CREATE INDEX process_log_client_idx ON mission.process_log (author_id, client_id);
