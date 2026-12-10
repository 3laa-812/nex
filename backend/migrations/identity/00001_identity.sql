-- +goose Up
-- Identity module (M2-T1, backend design §3, domain rules §2).
-- One schema per module: identity owns users, their sign-in identities, roles,
-- refresh-token families and the two profile tables. No other module reads
-- these tables; they go through the identity app port.
--
-- The schema is also created by the platform bootstrap; the statement is
-- repeated here so this folder can be read on its own by sqlc.
CREATE SCHEMA IF NOT EXISTS identity;

CREATE TABLE identity.users (
  id              uuid        PRIMARY KEY,
  email           citext      NOT NULL UNIQUE,
  display_name    text        NOT NULL,
  -- Public profile slug. Nullable until the student picks one.
  handle          citext      UNIQUE,
  -- When the handle was last set. The 30-day change window is measured from
  -- here (domain rules §2 [ASSUMPTION]); NULL means never set.
  handle_changed_at timestamptz,
  locale          text        NOT NULL DEFAULT 'ar' CHECK (locale IN ('ar','en')),
  timezone        text        NOT NULL DEFAULT 'Africa/Cairo',
  avatar_media_id uuid,
  status          text        NOT NULL DEFAULT 'active' CHECK (status IN ('active','suspended','deleted')),
  created_at      timestamptz NOT NULL DEFAULT now(),
  updated_at      timestamptz NOT NULL DEFAULT now(),
  deleted_at      timestamptz,
  -- The handle rules of domain §2 enforced where they cannot be bypassed:
  -- 3-30 characters, lowercase letters, digits and hyphens, no leading or
  -- trailing hyphen. The reserved list lives in the domain, not here.
  CONSTRAINT users_handle_check CHECK (
    handle IS NULL OR handle::text ~ '^[a-z0-9][a-z0-9-]{1,28}[a-z0-9]$'
  ),
  CONSTRAINT users_display_name_check CHECK (length(btrim(display_name)) BETWEEN 1 AND 80)
);

-- Serves the account purge sweep (status = 'deleted' past the grace period).
CREATE INDEX users_status_deleted_idx ON identity.users (status, deleted_at) WHERE status = 'deleted';

CREATE TRIGGER users_touch_updated_at
BEFORE UPDATE ON identity.users
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

-- A sign-in identity: one row per (provider, subject). Google's subject is the
-- stable "sub" claim; the email provider backs magic-link sign-in.
CREATE TABLE identity.auth_identities (
  provider   text        NOT NULL CHECK (provider IN ('google','email')),
  subject    text        NOT NULL,
  user_id    uuid        NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (provider, subject)
);

-- Serves "which identities does this user have" (account linking, deletion).
CREATE INDEX auth_identities_user_idx ON identity.auth_identities (user_id);

-- Roles are additive: a user may be a student and a mentor at once. Authorisation
-- checks read this table through the identity port, never from the JWT alone.
CREATE TABLE identity.user_roles (
  user_id    uuid        NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
  role       text        NOT NULL CHECK (role IN ('student','mentor','reviewer','employer','org_admin','admin')),
  granted_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, role)
);

-- Serves the admin role listing (who holds a role).
CREATE INDEX user_roles_role_idx ON identity.user_roles (role);

-- Refresh tokens are stored hashed and rotated on every use. A token belongs to
-- a family; presenting a used token revokes the whole family (reuse detection).
CREATE TABLE identity.refresh_tokens (
  id         uuid        PRIMARY KEY,
  user_id    uuid        NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
  family_id  uuid        NOT NULL,
  token_hash bytea       NOT NULL UNIQUE,
  expires_at timestamptz NOT NULL,
  used_at    timestamptz,
  revoked_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  user_agent text,
  CONSTRAINT refresh_tokens_expiry_check CHECK (expires_at > created_at)
);

-- Serves reuse detection and family revocation.
CREATE INDEX refresh_tokens_family_idx ON identity.refresh_tokens (family_id);
-- Serves "revoke every session of this user" on logout-all and suspension.
CREATE INDEX refresh_tokens_user_idx ON identity.refresh_tokens (user_id) WHERE revoked_at IS NULL;

CREATE TABLE identity.student_profiles (
  user_id         uuid        PRIMARY KEY REFERENCES identity.users(id) ON DELETE CASCADE,
  university      text,
  faculty         text,
  study_year      smallint    CHECK (study_year BETWEEN 1 AND 7),
  goal            text        CHECK (goal IN ('internship','job','freelance','graduation_project','explore')),
  weekly_hours    smallint    CHECK (weekly_hours BETWEEN 1 AND 80),
  bio             text,
  links           jsonb       NOT NULL DEFAULT '[]',
  track_interest  uuid[]      NOT NULL DEFAULT '{}',
  onboarding_done boolean     NOT NULL DEFAULT false,
  -- ETag source for PUT /v1/me/student-profile (If-Match).
  version         int         NOT NULL DEFAULT 1,
  updated_at      timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT student_profiles_bio_check CHECK (bio IS NULL OR length(bio) <= 1000)
);

CREATE TRIGGER student_profiles_touch_updated_at
BEFORE UPDATE ON identity.student_profiles
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

CREATE TABLE identity.mentor_profiles (
  user_id               uuid        PRIMARY KEY REFERENCES identity.users(id) ON DELETE CASCADE,
  kind                  text        NOT NULL CHECK (kind IN ('academic_assistant','academic_doctor','academic_top_student','career')),
  headline              text        NOT NULL,
  bio                   text,
  years_experience      smallint    CHECK (years_experience BETWEEN 0 AND 60),
  level                 text        CHECK (level IN ('mid','senior')),
  company               text,
  hide_company          boolean     NOT NULL DEFAULT false,
  track_ids             uuid[]      NOT NULL DEFAULT '{}',
  topics                text[]      NOT NULL DEFAULT '{}',
  languages             text[]      NOT NULL DEFAULT '{ar}',
  verification_level    text        NOT NULL DEFAULT 'email' CHECK (verification_level IN ('email','university','professional')),
  status                text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','approved','rejected','suspended')),
  max_sessions_per_week smallint    NOT NULL DEFAULT 5 CHECK (max_sessions_per_week BETWEEN 1 AND 40),
  -- ETag source for PUT /v1/me/mentor-profile (If-Match).
  version               int         NOT NULL DEFAULT 1,
  updated_at            timestamptz NOT NULL DEFAULT now(),
  -- Career mentors must state a level and years; academic mentors are ranked by
  -- their university position instead (domain rules §2).
  CONSTRAINT mentor_profiles_career_check CHECK (
    kind <> 'career' OR (level IS NOT NULL AND years_experience IS NOT NULL)
  ),
  CONSTRAINT mentor_profiles_headline_check CHECK (length(btrim(headline)) BETWEEN 1 AND 120)
);

-- Serves the admin review queue and the public mentor listing.
CREATE INDEX mentor_profiles_status_idx ON identity.mentor_profiles (status);

CREATE TRIGGER mentor_profiles_touch_updated_at
BEFORE UPDATE ON identity.mentor_profiles
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

-- One application per submission; a rejected applicant may apply again, so this
-- is not unique on user_id. payload holds the submitted evidence (proof links,
-- course ids) exactly as sent, so a decision is auditable later.
CREATE TABLE identity.mentor_applications (
  id          uuid        PRIMARY KEY,
  user_id     uuid        NOT NULL REFERENCES identity.users(id) ON DELETE CASCADE,
  payload     jsonb       NOT NULL,
  state       text        NOT NULL DEFAULT 'submitted' CHECK (state IN ('submitted','approved','rejected')),
  reviewed_by uuid        REFERENCES identity.users(id),
  reviewed_at timestamptz,
  reason      text,
  created_at  timestamptz NOT NULL DEFAULT now(),
  -- A decision always names its reviewer and time; a rejection always has a reason.
  CONSTRAINT mentor_applications_decision_check CHECK (
    state = 'submitted' OR (reviewed_by IS NOT NULL AND reviewed_at IS NOT NULL)
  ),
  CONSTRAINT mentor_applications_reason_check CHECK (state <> 'rejected' OR length(btrim(coalesce(reason, ''))) > 0)
);

-- Serves the admin queue: oldest submitted applications first.
CREATE INDEX mentor_applications_state_idx ON identity.mentor_applications (state, created_at);
-- Serves "the applications of this user" (re-apply, status page).
CREATE INDEX mentor_applications_user_idx ON identity.mentor_applications (user_id, created_at DESC);

-- +goose Down
-- Forward-only policy: down migrations are not used in any environment.
SELECT 1;
