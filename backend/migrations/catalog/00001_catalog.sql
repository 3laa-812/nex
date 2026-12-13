-- +goose Up
-- Catalog module (M3-T1, backend design §4, domain rules §3).
-- One schema per module: catalog owns tracks, skills, target roles, roadmap
-- working copies and their immutable published snapshots, and rubrics. No
-- other module reads these tables; they go through the catalog app port.
--
-- The schema is also created by the platform bootstrap; the statement is
-- repeated here so this folder can be read on its own by sqlc.
CREATE SCHEMA IF NOT EXISTS catalog;

CREATE TABLE catalog.tracks (
  id       uuid PRIMARY KEY,
  slug     text NOT NULL UNIQUE,
  name     jsonb NOT NULL,
  family   text NOT NULL CHECK (family IN ('software','engineering_other')),
  status   text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','archived')),
  position int  NOT NULL DEFAULT 0
);
CREATE INDEX tracks_status_position_idx ON catalog.tracks (status, position, id);

CREATE TABLE catalog.skills (
  id          uuid PRIMARY KEY,
  track_id    uuid NOT NULL REFERENCES catalog.tracks(id),
  slug        text NOT NULL UNIQUE,
  name        jsonb NOT NULL,
  description jsonb NOT NULL DEFAULT '{}'
);
CREATE INDEX skills_track_slug_idx ON catalog.skills (track_id, slug);

CREATE TABLE catalog.job_roles (                  -- target roles, e.g. Junior Backend Developer
  id       uuid PRIMARY KEY,
  track_id uuid NOT NULL REFERENCES catalog.tracks(id),
  slug     text NOT NULL UNIQUE,
  name     jsonb NOT NULL,
  level    text NOT NULL CHECK (level IN ('junior','mid'))
);
CREATE INDEX job_roles_track_slug_idx ON catalog.job_roles (track_id, slug);

CREATE TABLE catalog.role_skills (
  role_id        uuid NOT NULL REFERENCES catalog.job_roles(id),
  skill_id       uuid NOT NULL REFERENCES catalog.skills(id),
  required_level smallint NOT NULL CHECK (required_level BETWEEN 1 AND 4),
  weight         smallint NOT NULL DEFAULT 1 CHECK (weight BETWEEN 1 AND 5),
  PRIMARY KEY (role_id, skill_id)
);

CREATE TABLE catalog.job_requirements (            -- sourced requirement snapshots, always with source and date
  id          uuid PRIMARY KEY,
  role_id     uuid NOT NULL REFERENCES catalog.job_roles(id),
  source      text NOT NULL CHECK (source IN ('mentor','partner_company','public_posting','internal')),
  source_ref  text,
  captured_at timestamptz NOT NULL,
  expires_at  timestamptz,
  data        jsonb NOT NULL
);
CREATE INDEX job_requirements_role_idx ON catalog.job_requirements (role_id, captured_at DESC);

-- A roadmap row is the working copy. Clients never read it: they read the
-- immutable snapshot in roadmap_versions for current_version.
CREATE TABLE catalog.roadmaps (
  id                uuid PRIMARY KEY,
  track_id          uuid NOT NULL REFERENCES catalog.tracks(id),
  slug              text NOT NULL UNIQUE,
  title             jsonb NOT NULL,
  summary           jsonb NOT NULL DEFAULT '{}',
  status            text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','review','published','archived')),
  current_version   int  NOT NULL DEFAULT 0,          -- last published version, 0 = never
  reviewed_by       uuid,
  reviewed_at       timestamptz,
  review_expires_at timestamptz,
  advisor_meta      jsonb NOT NULL DEFAULT '{}',      -- level, goals, hours fit used by the advisor
  version           int NOT NULL DEFAULT 1,
  updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX roadmaps_status_updated_idx ON catalog.roadmaps (status, updated_at DESC, id DESC);

CREATE TRIGGER roadmaps_touch_updated_at
BEFORE UPDATE ON catalog.roadmaps
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

CREATE TABLE catalog.roadmap_stages (
  id         uuid PRIMARY KEY,
  roadmap_id uuid NOT NULL REFERENCES catalog.roadmaps(id) ON DELETE CASCADE,
  position   int  NOT NULL,
  title      jsonb NOT NULL,
  UNIQUE (roadmap_id, position)
);

CREATE TABLE catalog.roadmap_topics (
  id          uuid PRIMARY KEY,                     -- stable across versions
  stage_id    uuid NOT NULL REFERENCES catalog.roadmap_stages(id) ON DELETE CASCADE,
  position    int  NOT NULL,
  title       jsonb NOT NULL,
  description jsonb NOT NULL DEFAULT '{}',
  resources   jsonb NOT NULL DEFAULT '[]',
  outcome     jsonb NOT NULL DEFAULT '{}',
  est_minutes int,
  skill_ids   uuid[] NOT NULL DEFAULT '{}',
  UNIQUE (stage_id, position)
);
CREATE INDEX roadmap_topics_skill_ids_idx ON catalog.roadmap_topics USING gin (skill_ids);

CREATE TABLE catalog.roadmap_versions (            -- immutable published snapshots served to clients
  roadmap_id   uuid NOT NULL REFERENCES catalog.roadmaps(id),
  version      int  NOT NULL,
  snapshot     jsonb NOT NULL,
  published_at timestamptz NOT NULL,
  published_by uuid NOT NULL,
  PRIMARY KEY (roadmap_id, version)
);

CREATE TABLE catalog.roadmap_flags (               -- student feedback: "hard", "outdated"
  id         uuid PRIMARY KEY,
  topic_id   uuid NOT NULL,
  student_id uuid NOT NULL,
  kind       text NOT NULL CHECK (kind IN ('hard','outdated','broken_link')),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (topic_id, student_id, kind)
);

CREATE TABLE catalog.rubrics (                     -- one rubric per mission; each criterion maps to a skill
  id       uuid PRIMARY KEY,
  slug     text NOT NULL,
  version  int  NOT NULL,
  title    jsonb NOT NULL,
  criteria jsonb NOT NULL,                          -- [{key, label, skillId, weight 1..5, levels:[{score 0..3, description}]}]
  status   text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','archived')),
  updated_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (slug, version)
);
CREATE INDEX rubrics_status_updated_idx ON catalog.rubrics (status, updated_at DESC, id DESC);

CREATE TRIGGER rubrics_touch_updated_at
BEFORE UPDATE ON catalog.rubrics
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
