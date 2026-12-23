# 03 — Database

PostgreSQL 17 or newer. This file defines the conventions and the full MVP schema, migration by migration. It follows the system design (section 5 and 17) with a few MVP simplifications marked **MVP note**.

## 1. Conventions

| Topic | Rule |
| --- | --- |
| Schemas | One schema per module: `platform`, `identity`, `catalog`, `learning`, `sim`, `mission`, `verify`, `evidence`, `mentoring`, `rooms`, `notify`, `search`, `admin` |
| Isolation | No foreign keys across schemas. A foreign key inside one schema is fine. Cross-module references are plain `uuid` columns validated in the application |
| Ids | `uuid` primary keys, UUIDv7 generated in Go (`id.Generator`). Event and queue ids use `bigint` sequences where ordering matters |
| Time | `timestamptz`, always UTC. `created_at timestamptz NOT NULL DEFAULT now()`, `updated_at` maintained by the application |
| Money | `bigint` minor units plus `char(3)` currency. Never `numeric` or float for money |
| States | `text` plus `CHECK (... IN (...))`, never a Postgres enum |
| Localised content | `jsonb` object `{"ar": "...", "en": "..."}` for names and descriptions that are authored content. User-entered text stays `text` |
| JSONB | Only for varying payloads (rubric scores, simulation decisions, event payloads). Never for columns we filter or join on |
| Versioning | Editable aggregates have `version int NOT NULL DEFAULT 1`, incremented on every update |
| Soft delete | Only for accounts (`deleted_at`), purged after the grace period. Other tables use state columns or hard deletes through retention jobs |
| Naming | `snake_case`, plural table names, `<table>_<columns>_idx` for indexes, `<table>_<column>_check` for checks |
| Partitioning | Append-only, time-bound tables are partitioned by range on their time column from day one, each with a `DEFAULT` partition as a safety net |
| Migrations | goose, one directory per module (`migrations/<module>/`), one version table per module (`<module>_migrations`), forward-only (no `Down`), expand and contract |
| Privileges | Application role: DML only, no DDL. `evidence.evidence_items`: no `UPDATE` or `DELETE` privilege |

### Partitioned tables

Primary keys and unique constraints on a partitioned table must include the partition key. Uniqueness that cannot include it is guaranteed by its source (a per-user or per-room sequence) and documented per table. The worker job `platform.partitions.ensure` creates partitions at least three months ahead (days ahead for daily tables). Rows landing in a `DEFAULT` partition raise an alert.

### Migration order

`platform` first (extensions and schemas), then the rest in any order, because modules do not reference each other's tables. `cmd/migrate` runs: `platform, identity, catalog, learning, sim, mission, verify, evidence, mentoring, rooms, notify, search, admin`, then River's own migrations.

## 2. platform

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS citext;

CREATE SCHEMA IF NOT EXISTS platform;  CREATE SCHEMA IF NOT EXISTS identity;
CREATE SCHEMA IF NOT EXISTS catalog;   CREATE SCHEMA IF NOT EXISTS learning;
CREATE SCHEMA IF NOT EXISTS sim;       CREATE SCHEMA IF NOT EXISTS mission;
CREATE SCHEMA IF NOT EXISTS verify;    CREATE SCHEMA IF NOT EXISTS evidence;
CREATE SCHEMA IF NOT EXISTS mentoring; CREATE SCHEMA IF NOT EXISTS rooms;
CREATE SCHEMA IF NOT EXISTS notify;    CREATE SCHEMA IF NOT EXISTS search;
CREATE SCHEMA IF NOT EXISTS admin;

-- Outbox: one row per domain event, written in the same transaction as the change.
CREATE SEQUENCE platform.outbox_id_seq;
CREATE TABLE platform.outbox (
  id             bigint      NOT NULL DEFAULT nextval('platform.outbox_id_seq'),
  event_id       uuid        NOT NULL,
  aggregate      text        NOT NULL,
  aggregate_id   uuid        NOT NULL,
  agg_version    int         NOT NULL DEFAULT 1,
  type           text        NOT NULL,
  schema_version smallint    NOT NULL DEFAULT 1,
  payload        jsonb       NOT NULL,
  created_at     timestamptz NOT NULL DEFAULT now(),
  published_at   timestamptz,
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);
CREATE TABLE platform.outbox_default PARTITION OF platform.outbox DEFAULT;
CREATE INDEX outbox_unpublished_idx ON platform.outbox (id) WHERE published_at IS NULL;

-- Idempotency keys for non-idempotent POSTs.
-- MVP note: plain table with an hourly batched delete (48 h retention). Partition by day if volume exceeds a few million rows per day.
CREATE TABLE platform.idempotency_keys (
  user_id         uuid        NOT NULL,
  key             text        NOT NULL,
  route           text        NOT NULL,
  request_hash    bytea       NOT NULL,
  state           text        NOT NULL CHECK (state IN ('in_progress','completed')),
  response_status int,
  response_body   jsonb,
  locked_until    timestamptz,
  created_at      timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, key)
);
CREATE INDEX idempotency_keys_created_idx ON platform.idempotency_keys (created_at);

-- Consumer idempotency (when a consumer has no natural idempotency).
CREATE TABLE platform.processed_events (
  consumer     text        NOT NULL,
  event_id     uuid        NOT NULL,
  processed_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (consumer, event_id)
);

-- Feature flags (in-house, evaluated in memory).
CREATE TABLE platform.flags (
  key         text PRIMARY KEY,
  kind        text NOT NULL CHECK (kind IN ('release','ops','experiment')),
  enabled     boolean NOT NULL DEFAULT false,
  rollout_bps int  NOT NULL DEFAULT 0 CHECK (rollout_bps BETWEEN 0 AND 10000),
  rules       jsonb NOT NULL DEFAULT '[]',
  owner       text NOT NULL,
  expires_at  date,
  version     int  NOT NULL DEFAULT 1,
  updated_at  timestamptz NOT NULL DEFAULT now()
);

-- Append-only audit log (admin actions, employer access later).
CREATE TABLE platform.audit_log (
  id          uuid        NOT NULL,
  actor_id    uuid,
  action      text        NOT NULL,
  target_type text,
  target_id   uuid,
  meta        jsonb       NOT NULL DEFAULT '{}',
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);
CREATE TABLE platform.audit_log_default PARTITION OF platform.audit_log DEFAULT;

-- Uploaded files (private by default).
CREATE TABLE platform.media_objects (
  id           uuid PRIMARY KEY,
  owner_id     uuid        NOT NULL,
  kind         text        NOT NULL CHECK (kind IN ('avatar','mission_artifact','attachment')),
  object_key   text        NOT NULL UNIQUE,
  content_type text        NOT NULL,
  size_bytes   bigint      NOT NULL CHECK (size_bytes > 0),
  sha256       bytea,
  state        text        NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','available','rejected','deleted')),
  created_at   timestamptz NOT NULL DEFAULT now(),
  available_at timestamptz
);
CREATE INDEX media_objects_owner_idx ON platform.media_objects (owner_id, created_at DESC);
CREATE INDEX media_objects_pending_idx ON platform.media_objects (created_at) WHERE state = 'pending';
```

## 3. identity

```sql
CREATE TABLE identity.users (
  id           uuid PRIMARY KEY,
  email        citext NOT NULL UNIQUE,
  display_name text   NOT NULL,
  handle       citext UNIQUE,                       -- public profile slug, nullable until chosen
  locale       text   NOT NULL DEFAULT 'ar' CHECK (locale IN ('ar','en')),
  timezone     text   NOT NULL DEFAULT 'Africa/Cairo',
  avatar_media_id uuid,
  status       text   NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','deleted')),
  created_at   timestamptz NOT NULL DEFAULT now(),
  updated_at   timestamptz NOT NULL DEFAULT now(),
  deleted_at   timestamptz
);

CREATE TABLE identity.auth_identities (
  provider text NOT NULL CHECK (provider IN ('google','email')),
  subject  text NOT NULL,
  user_id  uuid NOT NULL REFERENCES identity.users(id),
  PRIMARY KEY (provider, subject)
);
CREATE INDEX auth_identities_user_idx ON identity.auth_identities (user_id);

CREATE TABLE identity.user_roles (
  user_id uuid NOT NULL REFERENCES identity.users(id),
  role    text NOT NULL CHECK (role IN ('student','mentor','reviewer','employer','org_admin','admin')),
  granted_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, role)
);

CREATE TABLE identity.refresh_tokens (
  id         uuid PRIMARY KEY,
  user_id    uuid  NOT NULL REFERENCES identity.users(id),
  family_id  uuid  NOT NULL,
  token_hash bytea NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  user_agent text
);
CREATE INDEX refresh_tokens_family_idx ON identity.refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_idx   ON identity.refresh_tokens (user_id);

CREATE TABLE identity.student_profiles (
  user_id      uuid PRIMARY KEY REFERENCES identity.users(id),
  university   text,
  faculty      text,
  study_year   smallint CHECK (study_year BETWEEN 1 AND 7),
  goal         text CHECK (goal IN ('internship','job','freelance','graduation_project','explore')),
  weekly_hours smallint CHECK (weekly_hours BETWEEN 1 AND 80),
  bio          text,
  links        jsonb NOT NULL DEFAULT '[]',
  track_interest uuid[] NOT NULL DEFAULT '{}',
  onboarding_done boolean NOT NULL DEFAULT false,
  version      int NOT NULL DEFAULT 1,
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE identity.mentor_profiles (
  user_id        uuid PRIMARY KEY REFERENCES identity.users(id),
  kind           text NOT NULL CHECK (kind IN ('academic_assistant','academic_doctor','academic_top_student','career')),
  headline       text NOT NULL,
  bio            text,
  years_experience smallint,
  level          text CHECK (level IN ('mid','senior')),
  company        text,
  hide_company   boolean NOT NULL DEFAULT false,
  track_ids      uuid[] NOT NULL DEFAULT '{}',
  topics         text[] NOT NULL DEFAULT '{}',
  languages      text[] NOT NULL DEFAULT '{ar}',
  verification_level text NOT NULL DEFAULT 'email' CHECK (verification_level IN ('email','university','professional')),
  status         text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','suspended')),
  max_sessions_per_week smallint NOT NULL DEFAULT 5 CHECK (max_sessions_per_week BETWEEN 1 AND 40),
  version        int NOT NULL DEFAULT 1,
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX mentor_profiles_status_idx ON identity.mentor_profiles (status);

CREATE TABLE identity.mentor_applications (
  id          uuid PRIMARY KEY,
  user_id     uuid NOT NULL REFERENCES identity.users(id),
  payload     jsonb NOT NULL,                 -- submitted evidence: links, course ids, proof
  state       text NOT NULL DEFAULT 'submitted' CHECK (state IN ('submitted','approved','rejected')),
  reviewed_by uuid,
  reviewed_at timestamptz,
  reason      text,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX mentor_applications_state_idx ON identity.mentor_applications (state, created_at);
```

## 4. catalog

```sql
CREATE TABLE catalog.tracks (
  id     uuid PRIMARY KEY,
  slug   text NOT NULL UNIQUE,
  name   jsonb NOT NULL,
  family text NOT NULL CHECK (family IN ('software','engineering_other')),
  status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','published','archived')),
  position int NOT NULL DEFAULT 0
);

CREATE TABLE catalog.skills (
  id          uuid PRIMARY KEY,
  track_id    uuid NOT NULL REFERENCES catalog.tracks(id),
  slug        text NOT NULL UNIQUE,
  name        jsonb NOT NULL,
  description jsonb NOT NULL DEFAULT '{}'
);

CREATE TABLE catalog.job_roles (                  -- target roles, e.g. Junior Backend Developer
  id       uuid PRIMARY KEY,
  track_id uuid NOT NULL REFERENCES catalog.tracks(id),
  slug     text NOT NULL UNIQUE,
  name     jsonb NOT NULL,
  level    text NOT NULL CHECK (level IN ('junior','mid'))
);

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

CREATE TABLE catalog.roadmaps (
  id              uuid PRIMARY KEY,
  track_id        uuid NOT NULL REFERENCES catalog.tracks(id),
  slug            text NOT NULL UNIQUE,
  title           jsonb NOT NULL,
  summary         jsonb NOT NULL DEFAULT '{}',
  status          text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','review','published','archived')),
  current_version int  NOT NULL DEFAULT 0,          -- last published version, 0 = never
  reviewed_by     uuid,
  reviewed_at     timestamptz,
  review_expires_at timestamptz,
  advisor_meta    jsonb NOT NULL DEFAULT '{}',      -- level, goals, hours fit used by the advisor
  version         int NOT NULL DEFAULT 1,
  updated_at      timestamptz NOT NULL DEFAULT now()
);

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
  UNIQUE (slug, version)
);
```

## 5. learning

```sql
CREATE TABLE learning.student_roadmaps (
  id              uuid PRIMARY KEY,
  student_id      uuid NOT NULL,
  roadmap_id      uuid NOT NULL,
  roadmap_version int  NOT NULL,
  status          text NOT NULL DEFAULT 'active' CHECK (status IN ('active','paused','completed')),
  target_date     date,
  created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX student_roadmaps_active_uidx ON learning.student_roadmaps (student_id, roadmap_id) WHERE status = 'active';

CREATE TABLE learning.student_topic_progress (
  student_id uuid NOT NULL,
  topic_id   uuid NOT NULL,
  roadmap_id uuid NOT NULL,
  status     text NOT NULL CHECK (status IN ('todo','doing','done')),
  version    int  NOT NULL DEFAULT 1,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (student_id, topic_id)
);
CREATE INDEX student_topic_progress_roadmap_idx ON learning.student_topic_progress (student_id, roadmap_id);

CREATE TABLE learning.topic_notes (                -- append-only; client_id makes offline replays idempotent
  id         uuid PRIMARY KEY,
  student_id uuid NOT NULL,
  topic_id   uuid NOT NULL,
  body       text NOT NULL,
  client_id  uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (student_id, client_id)
);
CREATE INDEX topic_notes_topic_idx ON learning.topic_notes (student_id, topic_id, created_at);

CREATE TABLE learning.advisor_answers (
  student_id uuid PRIMARY KEY,
  answers    jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE learning.activity_days (              -- one row per student per local day with a qualifying action
  student_id uuid NOT NULL,
  day        date NOT NULL,
  kinds      text[] NOT NULL DEFAULT '{}',
  PRIMARY KEY (student_id, day)
);

CREATE TABLE learning.streak_state (               -- projection derived from activity_days
  student_id   uuid PRIMARY KEY,
  current_days int  NOT NULL DEFAULT 0,
  longest_days int  NOT NULL DEFAULT 0,
  last_day     date,
  freezes_left smallint NOT NULL DEFAULT 2,
  freezes_reset_at date,
  updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE learning.gap_reports (                -- projection: rebuilt from evidence events and role requirements
  student_id  uuid NOT NULL,
  role_id     uuid NOT NULL,
  items       jsonb NOT NULL,                      -- [{skillId, status, requiredLevel, evidenceLevel, confidence}]
  computed_at timestamptz NOT NULL,
  PRIMARY KEY (student_id, role_id)
);

CREATE TABLE learning.student_skill_state (        -- local copy of evidence summary used to build gap reports
  student_id uuid NOT NULL,
  skill_id   uuid NOT NULL,
  level      smallint NOT NULL,
  confidence text NOT NULL CHECK (confidence IN ('high','medium','low')),
  updated_at timestamptz NOT NULL,
  PRIMARY KEY (student_id, skill_id)
);
```

## 6. sim

```sql
CREATE TABLE sim.simulations (
  id           uuid PRIMARY KEY,
  track_id     uuid NOT NULL,
  slug         text NOT NULL UNIQUE,
  title        jsonb NOT NULL,
  summary      jsonb NOT NULL DEFAULT '{}',
  situation    text NOT NULL CHECK (situation IN ('debugging','production_incident','code_review','ambiguous_requirements','estimation','stakeholder_communication','team_coordination')),
  difficulty   smallint NOT NULL CHECK (difficulty BETWEEN 1 AND 3),
  duration_min smallint NOT NULL,
  skill_ids    uuid[] NOT NULL DEFAULT '{}',
  script       jsonb NOT NULL,                     -- steps, branching decisions, fake artifacts
  status       text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','review','published','archived')),
  version      int NOT NULL DEFAULT 1
);

CREATE TABLE sim.runs (
  id            uuid PRIMARY KEY,
  student_id    uuid NOT NULL,
  simulation_id uuid NOT NULL REFERENCES sim.simulations(id),
  sim_version   int  NOT NULL,
  state         text NOT NULL DEFAULT 'in_progress' CHECK (state IN ('in_progress','completed','abandoned')),
  started_at    timestamptz NOT NULL DEFAULT now(),
  completed_at  timestamptz
);
CREATE INDEX runs_student_idx ON sim.runs (student_id, started_at DESC);

CREATE TABLE sim.run_steps (
  run_id     uuid NOT NULL REFERENCES sim.runs(id),
  step_key   text NOT NULL,                        -- client generated and stable: makes replays idempotent
  decision   jsonb NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (run_id, step_key)
);

CREATE TABLE sim.reflections (
  run_id    uuid PRIMARY KEY REFERENCES sim.runs(id),
  enjoyed   smallint NOT NULL CHECK (enjoyed BETWEEN 1 AND 5),
  stress    smallint NOT NULL CHECK (stress BETWEEN 1 AND 5),
  repeat_it boolean  NOT NULL,
  note      text
);

CREATE TABLE sim.career_fit_reports (
  student_id uuid PRIMARY KEY,
  based_on_runs int NOT NULL,
  result     jsonb NOT NULL,
  computed_at timestamptz NOT NULL
);
```

## 7. mission

```sql
CREATE TABLE mission.missions (
  id          uuid PRIMARY KEY,
  slug        text NOT NULL UNIQUE,
  title       jsonb NOT NULL,
  brief       jsonb NOT NULL,
  kind        text NOT NULL CHECK (kind IN ('individual','team')),
  team_min    smallint NOT NULL DEFAULT 1,
  team_max    smallint NOT NULL DEFAULT 1 CHECK (team_max >= team_min),
  difficulty  smallint NOT NULL CHECK (difficulty BETWEEN 1 AND 3),
  est_hours   smallint NOT NULL,
  skill_ids   uuid[] NOT NULL,
  rubric_id   uuid NOT NULL,                        -- published rubric (catalog), validated by the application
  deliverables jsonb NOT NULL DEFAULT '[]',        -- [{key, type: repo|document|demo|file, required}]
  source      text NOT NULL DEFAULT 'internal' CHECK (source IN ('internal','mentor','company')),
  status      text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft','review','published','archived')),
  version     int  NOT NULL DEFAULT 1
);

CREATE TABLE mission.teams (
  id          uuid PRIMARY KEY,
  mission_id  uuid NOT NULL REFERENCES mission.missions(id),
  name        text NOT NULL,
  created_by  uuid NOT NULL,
  max_members smallint NOT NULL CHECK (max_members >= 1),
  member_count smallint NOT NULL DEFAULT 0 CHECK (member_count <= max_members),
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mission.team_members (
  team_id    uuid NOT NULL REFERENCES mission.teams(id),
  student_id uuid NOT NULL,
  role       text NOT NULL DEFAULT 'member',
  joined_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (team_id, student_id)
);

CREATE TABLE mission.enrollments (
  id         uuid PRIMARY KEY,
  mission_id uuid NOT NULL REFERENCES mission.missions(id),
  student_id uuid NOT NULL,
  team_id    uuid REFERENCES mission.teams(id),
  state      text NOT NULL DEFAULT 'active' CHECK (state IN ('active','submitted','completed','withdrawn')),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (mission_id, student_id)
);

CREATE TABLE mission.submissions (
  id            uuid PRIMARY KEY,
  mission_id    uuid NOT NULL REFERENCES mission.missions(id),
  team_id       uuid REFERENCES mission.teams(id),
  submitted_by  uuid NOT NULL,
  state         text NOT NULL CHECK (state IN ('draft','submitted','in_review','verified','needs_revision')),
  summary       text,
  repo_url      text,
  commit_sha    text,
  snapshot_key  text,                               -- storage key of the commit snapshot
  attempt       smallint NOT NULL DEFAULT 1,
  version       int  NOT NULL DEFAULT 1,
  created_at    timestamptz NOT NULL DEFAULT now(),
  submitted_at  timestamptz
);
CREATE INDEX submissions_mission_state_idx ON mission.submissions (mission_id, state);
CREATE INDEX submissions_user_idx ON mission.submissions (submitted_by, created_at DESC);

CREATE TABLE mission.submission_artifacts (
  submission_id uuid NOT NULL REFERENCES mission.submissions(id),
  media_id      uuid NOT NULL,
  deliverable_key text NOT NULL,
  PRIMARY KEY (submission_id, media_id)
);

CREATE TABLE mission.process_log (                 -- append-only, partitioned monthly
  id            uuid NOT NULL,
  submission_id uuid NOT NULL,
  author_id     uuid NOT NULL,
  client_id     uuid NOT NULL,                      -- idempotency for offline replay
  kind          text NOT NULL CHECK (kind IN ('decision','attempt','blocker','note','tradeoff')),
  body          jsonb NOT NULL,
  created_at    timestamptz NOT NULL,
  received_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);
CREATE TABLE mission.process_log_default PARTITION OF mission.process_log DEFAULT;
CREATE INDEX process_log_submission_idx ON mission.process_log (submission_id, created_at);
CREATE INDEX process_log_client_idx ON mission.process_log (author_id, client_id);
```

## 8. verify

```sql
CREATE TABLE verify.reviewers (
  user_id     uuid PRIMARY KEY,
  skill_ids   uuid[] NOT NULL DEFAULT '{}',
  weekly_cap  smallint NOT NULL DEFAULT 5 CHECK (weekly_cap BETWEEN 0 AND 50),
  active      boolean NOT NULL DEFAULT true,
  kind        text NOT NULL DEFAULT 'mentor' CHECK (kind IN ('mentor','peer','company'))
);

CREATE TABLE verify.reviewer_capacity (
  reviewer_id uuid NOT NULL,
  week_start  date NOT NULL,
  max_reviews int  NOT NULL,
  assigned    int  NOT NULL DEFAULT 0 CHECK (assigned >= 0 AND assigned <= max_reviews),
  PRIMARY KEY (reviewer_id, week_start)
);

CREATE TABLE verify.assignments (
  id            uuid PRIMARY KEY,
  submission_id uuid NOT NULL,
  reviewer_id   uuid NOT NULL,
  reviewer_kind text NOT NULL CHECK (reviewer_kind IN ('mentor','peer','company')),
  state         text NOT NULL DEFAULT 'assigned' CHECK (state IN ('assigned','completed','declined','expired')),
  assigned_at   timestamptz NOT NULL DEFAULT now(),
  due_at        timestamptz NOT NULL,
  UNIQUE (submission_id, reviewer_id)
);
CREATE INDEX assignments_reviewer_idx ON verify.assignments (reviewer_id, state, due_at);

CREATE TABLE verify.reviews (
  id             uuid PRIMARY KEY,
  submission_id  uuid NOT NULL,
  assignment_id  uuid NOT NULL REFERENCES verify.assignments(id),
  reviewer_id    uuid NOT NULL,
  reviewer_kind  text NOT NULL,
  rubric_id      uuid NOT NULL,
  scores         jsonb NOT NULL,                    -- {criterionKey: score 0..3}
  verdict        text NOT NULL CHECK (verdict IN ('verified','needs_revision')),
  feedback       text,
  created_at     timestamptz NOT NULL DEFAULT now(),
  UNIQUE (submission_id, reviewer_id)
);
```

## 9. evidence

```sql
CREATE TABLE evidence.evidence_items (
  id            uuid PRIMARY KEY,
  student_id    uuid NOT NULL,
  skill_id      uuid NOT NULL,
  kind          text NOT NULL CHECK (kind IN ('live_defense','mentor_review','company_review','practical_task','peer_review')),
  review_id     uuid NOT NULL,
  submission_id uuid NOT NULL,
  reviewer_id   uuid NOT NULL,
  level         smallint NOT NULL CHECK (level BETWEEN 1 AND 4),
  occurred_at   timestamptz NOT NULL,
  content_hash  bytea NOT NULL,
  supersedes_id uuid REFERENCES evidence.evidence_items(id)
);
CREATE INDEX evidence_items_student_skill_idx ON evidence.evidence_items (student_id, skill_id, occurred_at DESC);

CREATE FUNCTION evidence.deny_mutation() RETURNS trigger AS $$
BEGIN RAISE EXCEPTION 'evidence_items is append-only'; END $$ LANGUAGE plpgsql;
CREATE TRIGGER evidence_append_only BEFORE UPDATE OR DELETE ON evidence.evidence_items
  FOR EACH ROW EXECUTE FUNCTION evidence.deny_mutation();

CREATE TABLE evidence.skill_confidence (           -- projection: delete and rebuild from evidence_items at any time
  student_id  uuid NOT NULL,
  skill_id    uuid NOT NULL,
  level       smallint NOT NULL CHECK (level BETWEEN 1 AND 4),
  confidence  text NOT NULL CHECK (confidence IN ('high','medium','low')),
  reasons     jsonb NOT NULL,
  computed_at timestamptz NOT NULL,
  PRIMARY KEY (student_id, skill_id)
);

CREATE TABLE evidence.profile_settings (
  student_id       uuid PRIMARY KEY,
  visibility       text NOT NULL DEFAULT 'private' CHECK (visibility IN ('private','link','public')),
  hidden_skill_ids uuid[] NOT NULL DEFAULT '{}',
  updated_at       timestamptz NOT NULL DEFAULT now()
);
```

## 10. mentoring

```sql
CREATE TABLE mentoring.availability_rules (
  id           uuid PRIMARY KEY,
  mentor_id    uuid NOT NULL,
  weekday      smallint NOT NULL CHECK (weekday BETWEEN 0 AND 6),   -- 0 = Sunday
  start_time   time NOT NULL,
  end_time     time NOT NULL CHECK (end_time > start_time),
  tz           text NOT NULL,
  slot_minutes smallint NOT NULL DEFAULT 45 CHECK (slot_minutes BETWEEN 15 AND 120),
  active       boolean NOT NULL DEFAULT true
);
CREATE INDEX availability_rules_mentor_idx ON mentoring.availability_rules (mentor_id) WHERE active;

CREATE TABLE mentoring.time_off (
  id        uuid PRIMARY KEY,
  mentor_id uuid NOT NULL,
  during    tstzrange NOT NULL
);
CREATE INDEX time_off_mentor_idx ON mentoring.time_off USING gist (mentor_id, during);

CREATE TABLE mentoring.bookings (
  id              uuid PRIMARY KEY,
  mentor_id       uuid NOT NULL,
  student_id      uuid NOT NULL,
  during          tstzrange NOT NULL,
  kind            text NOT NULL CHECK (kind IN ('roadmap_review','cv_review','project_review','mock_interview','academic_help','qna')),
  topic           text,
  intake          jsonb NOT NULL DEFAULT '{}',      -- why the student wants the session
  brief           jsonb,                            -- pre-session brief snapshot for the mentor
  state           text NOT NULL CHECK (state IN ('held','confirmed','completed','cancelled','no_show','expired')),
  hold_expires_at timestamptz,
  meeting_url     text,
  price_minor     bigint NOT NULL DEFAULT 0,
  currency        char(3) NOT NULL DEFAULT 'EGP',
  cancelled_by    uuid,
  version         int NOT NULL DEFAULT 1,
  created_at      timestamptz NOT NULL DEFAULT now(),
  EXCLUDE USING gist (mentor_id  WITH =, during WITH &&) WHERE (state IN ('held','confirmed')),
  EXCLUDE USING gist (student_id WITH =, during WITH &&) WHERE (state IN ('held','confirmed'))
);
CREATE INDEX bookings_student_idx ON mentoring.bookings (student_id, state, (lower(during)));
CREATE INDEX bookings_mentor_idx  ON mentoring.bookings (mentor_id, state, (lower(during)));
CREATE INDEX bookings_holds_idx   ON mentoring.bookings (hold_expires_at) WHERE state = 'held';

CREATE TABLE mentoring.session_notes (
  booking_id      uuid PRIMARY KEY REFERENCES mentoring.bookings(id),
  mentor_summary  text,
  student_notes   text,
  version         int NOT NULL DEFAULT 1,
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mentoring.action_items (
  id           uuid PRIMARY KEY,
  booking_id   uuid NOT NULL REFERENCES mentoring.bookings(id),
  student_id   uuid NOT NULL,
  mentor_id    uuid NOT NULL,
  title        text NOT NULL,
  due_at       timestamptz,
  topic_id     uuid,
  state        text NOT NULL DEFAULT 'open' CHECK (state IN ('open','done','dropped')),
  completed_at timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX action_items_student_idx ON mentoring.action_items (student_id, state, due_at);

CREATE TABLE mentoring.session_feedback (
  booking_id uuid NOT NULL REFERENCES mentoring.bookings(id),
  author_id  uuid NOT NULL,
  rating     smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
  would_rebook boolean,
  comment    text,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (booking_id, author_id)
);
```

## 11. rooms

```sql
CREATE TABLE rooms.rooms (
  id           uuid PRIMARY KEY,
  owner_id     uuid NOT NULL,
  kind         text NOT NULL CHECK (kind IN ('focus','study','mission','mock_interview')),
  title        text NOT NULL,
  subject      jsonb NOT NULL DEFAULT '{}',         -- {courseId?, topicId?, missionId?, label}
  visibility   text NOT NULL DEFAULT 'public' CHECK (visibility IN ('public','invite')),
  invite_code  text UNIQUE,
  capacity     int  NOT NULL CHECK (capacity BETWEEN 2 AND 50),
  member_count int  NOT NULL DEFAULT 0 CHECK (member_count >= 0 AND member_count <= capacity),
  status       text NOT NULL DEFAULT 'open' CHECK (status IN ('open','closed')),
  schedule     jsonb NOT NULL DEFAULT '[]',
  version      int  NOT NULL DEFAULT 1,
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE rooms.members (
  room_id   uuid NOT NULL REFERENCES rooms.rooms(id),
  user_id   uuid NOT NULL,
  role      text NOT NULL DEFAULT 'member' CHECK (role IN ('host','member')),
  joined_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (room_id, user_id)
);
CREATE INDEX members_user_idx ON rooms.members (user_id);

CREATE TABLE rooms.room_seq (
  room_id  uuid PRIMARY KEY REFERENCES rooms.rooms(id),
  last_seq bigint NOT NULL DEFAULT 0
);

CREATE TABLE rooms.messages (                      -- partitioned weekly; (room_id, seq) uniqueness comes from room_seq
  room_id    uuid   NOT NULL,
  seq        bigint NOT NULL,
  id         uuid   NOT NULL,
  author_id  uuid   NOT NULL,
  kind       text   NOT NULL CHECK (kind IN ('chat','goal','checkin','system')),
  body       text   NOT NULL,
  client_id  uuid   NOT NULL,
  created_at timestamptz NOT NULL,
  PRIMARY KEY (created_at, room_id, seq)
) PARTITION BY RANGE (created_at);
CREATE TABLE rooms.messages_default PARTITION OF rooms.messages DEFAULT;
CREATE INDEX messages_room_seq_idx    ON rooms.messages (room_id, seq);
CREATE INDEX messages_room_client_idx ON rooms.messages (room_id, client_id);

CREATE TABLE rooms.sessions (
  id           uuid PRIMARY KEY,
  room_id      uuid NOT NULL REFERENCES rooms.rooms(id),
  starts_at    timestamptz NOT NULL,
  duration_min smallint NOT NULL CHECK (duration_min BETWEEN 5 AND 240),
  state        text NOT NULL DEFAULT 'scheduled' CHECK (state IN ('scheduled','running','ended','cancelled')),
  started_at   timestamptz,
  ended_at     timestamptz
);
CREATE INDEX sessions_room_idx ON rooms.sessions (room_id, starts_at);

CREATE TABLE rooms.session_goals (
  session_id uuid NOT NULL REFERENCES rooms.sessions(id),
  user_id    uuid NOT NULL,
  goal       text NOT NULL,
  achieved   boolean,
  PRIMARY KEY (session_id, user_id)
);
```

## 12. notify

```sql
CREATE TABLE notify.user_cursor (
  user_id  uuid PRIMARY KEY,
  next_seq bigint NOT NULL DEFAULT 1
);

CREATE TABLE notify.notifications (                -- partitioned monthly, 90 days retention
  id         uuid        NOT NULL,
  user_id    uuid        NOT NULL,
  seq        bigint      NOT NULL,
  type       text        NOT NULL,
  payload    jsonb       NOT NULL,
  dedupe_key text,
  created_at timestamptz NOT NULL DEFAULT now(),
  read_at    timestamptz,
  PRIMARY KEY (created_at, id)
) PARTITION BY RANGE (created_at);
CREATE TABLE notify.notifications_default PARTITION OF notify.notifications DEFAULT;
CREATE INDEX notifications_user_seq_idx ON notify.notifications (user_id, seq DESC);
CREATE INDEX notifications_dedupe_idx ON notify.notifications (user_id, dedupe_key) WHERE dedupe_key IS NOT NULL;

CREATE TABLE notify.sync_log (                     -- partitioned weekly, 30 days retention; (user_id, seq) uniqueness comes from user_cursor
  user_id    uuid        NOT NULL,
  seq        bigint      NOT NULL,
  entity     text        NOT NULL,
  entity_id  uuid        NOT NULL,
  op         text        NOT NULL CHECK (op IN ('upsert','delete')),
  version    int         NOT NULL,
  changed_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (changed_at, user_id, seq)
) PARTITION BY RANGE (changed_at);
CREATE TABLE notify.sync_log_default PARTITION OF notify.sync_log DEFAULT;
CREATE INDEX sync_log_user_seq_idx ON notify.sync_log (user_id, seq);

CREATE TABLE notify.devices (
  id        uuid PRIMARY KEY,
  user_id   uuid NOT NULL,
  platform  text NOT NULL CHECK (platform IN ('web_push')),
  endpoint  text NOT NULL,
  p256dh    text NOT NULL,
  auth      text NOT NULL,
  last_seen timestamptz NOT NULL DEFAULT now(),
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, endpoint)
);

CREATE TABLE notify.preferences (
  user_id     uuid NOT NULL,
  type        text NOT NULL,
  channel     text NOT NULL CHECK (channel IN ('inapp','push','email')),
  enabled     boolean NOT NULL DEFAULT true,
  quiet_start time,
  quiet_end   time,
  PRIMARY KEY (user_id, type, channel)
);
```

## 13. search (Postgres full-text, fed by events)

The `search` module owns denormalised document tables. It never reads another module's tables. Text is normalised in Go (strip diacritics and tatweel, unify alef and ya forms) before storing, the same way queries are normalised.

```sql
CREATE TABLE search.mentor_docs (
  mentor_id      uuid PRIMARY KEY,
  name_norm      text NOT NULL,
  headline_norm  text NOT NULL DEFAULT '',
  topics_norm    text NOT NULL DEFAULT '',
  kind           text NOT NULL,
  level          text,
  track_ids      uuid[] NOT NULL DEFAULT '{}',
  languages      text[] NOT NULL DEFAULT '{}',
  verification_level text NOT NULL,
  rating_avg     numeric(3,2),
  rating_count   int NOT NULL DEFAULT 0,
  next_available_at timestamptz,
  status         text NOT NULL,
  doc_version    int  NOT NULL,                      -- external version: older events never overwrite newer docs
  updated_at     timestamptz NOT NULL DEFAULT now(),
  tsv tsvector GENERATED ALWAYS AS (
    to_tsvector('simple', coalesce(name_norm,'') || ' ' || coalesce(headline_norm,'') || ' ' || coalesce(topics_norm,''))
  ) STORED
);
CREATE INDEX mentor_docs_tsv_idx   ON search.mentor_docs USING gin (tsv);
CREATE INDEX mentor_docs_trgm_idx  ON search.mentor_docs USING gin (name_norm gin_trgm_ops);
CREATE INDEX mentor_docs_tracks_idx ON search.mentor_docs USING gin (track_ids);
CREATE INDEX mentor_docs_filter_idx ON search.mentor_docs (status, kind);
```

`search.roadmap_docs`, `search.mission_docs` and `search.room_docs` follow the same pattern (id, normalised text columns, filter columns, `doc_version`, generated `tsv`, GIN and trigram indexes).

## 14. admin

```sql
CREATE TABLE admin.reports (
  id          uuid PRIMARY KEY,
  reporter_id uuid NOT NULL,
  target_type text NOT NULL CHECK (target_type IN ('user','room','message','review','submission')),
  target_id   uuid NOT NULL,
  reason      text NOT NULL CHECK (reason IN ('abuse','spam','cheating','inappropriate','other')),
  details     text,
  state       text NOT NULL DEFAULT 'open' CHECK (state IN ('open','reviewing','actioned','dismissed')),
  handled_by  uuid,
  created_at  timestamptz NOT NULL DEFAULT now(),
  handled_at  timestamptz
);
CREATE INDEX reports_state_idx ON admin.reports (state, created_at);
```

## 15. Guarded statements used across the code base

```sql
-- Seat in a room (insert member first, then claim; 0 rows updated means full, roll back)
UPDATE rooms.rooms SET member_count = member_count + 1 WHERE id = $1 AND member_count < capacity;

-- Reviewer capacity
UPDATE verify.reviewer_capacity SET assigned = assigned + 1
 WHERE reviewer_id = $1 AND week_start = $2 AND assigned < max_reviews;

-- Guarded state transition (0 rows updated means someone else moved it)
UPDATE mentoring.bookings SET state = 'confirmed', version = version + 1
 WHERE id = $1 AND state = 'held' AND hold_expires_at > now();

-- Per-user sequence for the sync log
UPDATE notify.user_cursor SET next_seq = next_seq + 1 WHERE user_id = $1 RETURNING next_seq - 1;

-- Per-room sequence for messages
UPDATE rooms.room_seq SET last_seq = last_seq + 1 WHERE room_id = $1 RETURNING last_seq;

-- Job and outbox claim
SELECT ... FROM platform.outbox WHERE published_at IS NULL ORDER BY id LIMIT 500 FOR UPDATE SKIP LOCKED;
```

## 16. Seed data required for development and the pilot

Tracks (Backend, Frontend, Mobile, Data/AI, DevOps, plus the other engineering tracks chosen), skills per track, job roles with required skills, at least one reviewed roadmap per software track, 2 to 3 simulations (Backend and Frontend), 5 to 10 missions with published rubrics, and a test mentor with availability. Seeds are idempotent SQL or Go scripts under `cmd/migrate/seed`, never run in production by default.
