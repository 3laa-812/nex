-- +goose Up
-- Onboarding asks where the student is now and which role they aim at. A
-- graduate has no study year, so the year of graduation carries that answer.
ALTER TABLE identity.student_profiles
  ADD COLUMN graduation_year smallint CHECK (graduation_year BETWEEN 2000 AND 2100),
  -- No cross-schema FK: the catalog module owns catalog.job_roles and modules
  -- never reference another module's schema (repo AGENTS.md rule 6). The
  -- handler validates the id against the catalog on write.
  ADD COLUMN target_role_id   uuid;

-- +goose Down
ALTER TABLE identity.student_profiles
  DROP COLUMN target_role_id,
  DROP COLUMN graduation_year;
