-- name: GetStudentProfile :one
SELECT user_id, university, faculty, study_year, goal, weekly_hours, bio, links,
       track_interest, onboarding_done, version, updated_at, graduation_year, target_role_id
FROM identity.student_profiles
WHERE user_id = sqlc.arg('user_id');

-- name: UpsertStudentProfile :one
-- PUT semantics with optimistic concurrency: the write only lands when the
-- caller's version is current, so a stale editor cannot overwrite a newer one.
-- The first write (no row yet) is accepted with version 0.
INSERT INTO identity.student_profiles (
  user_id, university, faculty, study_year, graduation_year, goal, target_role_id,
  weekly_hours, bio, links, track_interest, onboarding_done
) VALUES (
  sqlc.arg('user_id'),
  sqlc.narg('university'),
  sqlc.narg('faculty'),
  sqlc.narg('study_year'),
  sqlc.narg('graduation_year'),
  sqlc.narg('goal'),
  sqlc.narg('target_role_id'),
  sqlc.narg('weekly_hours'),
  sqlc.narg('bio'),
  sqlc.arg('links'),
  sqlc.arg('track_interest'),
  sqlc.arg('onboarding_done')
)
ON CONFLICT (user_id) DO UPDATE SET
  university      = EXCLUDED.university,
  faculty         = EXCLUDED.faculty,
  study_year      = EXCLUDED.study_year,
  graduation_year = EXCLUDED.graduation_year,
  goal            = EXCLUDED.goal,
  target_role_id  = EXCLUDED.target_role_id,
  weekly_hours    = EXCLUDED.weekly_hours,
  bio             = EXCLUDED.bio,
  links           = EXCLUDED.links,
  track_interest  = EXCLUDED.track_interest,
  onboarding_done = EXCLUDED.onboarding_done,
  version         = identity.student_profiles.version + 1
WHERE identity.student_profiles.version = sqlc.arg('expected_version')
RETURNING user_id, university, faculty, study_year, goal, weekly_hours, bio, links,
          track_interest, onboarding_done, version, updated_at, graduation_year, target_role_id;

-- name: GetMentorProfile :one
SELECT user_id, kind, headline, bio, years_experience, level, company, hide_company,
       track_ids, topics, languages, verification_level, status, max_sessions_per_week,
       version, updated_at
FROM identity.mentor_profiles
WHERE user_id = sqlc.arg('user_id');

-- name: UpsertMentorProfile :one
-- Same optimistic concurrency as the student profile. Status and verification
-- level are not writable here: only an admin decision changes them.
INSERT INTO identity.mentor_profiles (
  user_id, kind, headline, bio, years_experience, level, company, hide_company,
  track_ids, topics, languages, max_sessions_per_week
) VALUES (
  sqlc.arg('user_id'),
  sqlc.arg('kind'),
  sqlc.arg('headline'),
  sqlc.narg('bio'),
  sqlc.narg('years_experience'),
  sqlc.narg('level'),
  sqlc.narg('company'),
  sqlc.arg('hide_company'),
  sqlc.arg('track_ids'),
  sqlc.arg('topics'),
  sqlc.arg('languages'),
  sqlc.arg('max_sessions_per_week')
)
ON CONFLICT (user_id) DO UPDATE SET
  kind                  = EXCLUDED.kind,
  headline              = EXCLUDED.headline,
  bio                   = EXCLUDED.bio,
  years_experience      = EXCLUDED.years_experience,
  level                 = EXCLUDED.level,
  company               = EXCLUDED.company,
  hide_company          = EXCLUDED.hide_company,
  track_ids             = EXCLUDED.track_ids,
  topics                = EXCLUDED.topics,
  languages             = EXCLUDED.languages,
  max_sessions_per_week = EXCLUDED.max_sessions_per_week,
  version               = identity.mentor_profiles.version + 1
WHERE identity.mentor_profiles.version = sqlc.arg('expected_version')
RETURNING user_id, kind, headline, bio, years_experience, level, company, hide_company,
          track_ids, topics, languages, verification_level, status, max_sessions_per_week,
          version, updated_at;

-- name: SetMentorProfileStatus :exec
-- Admin decision. Guarded to the pending state so a second decision cannot
-- overwrite the first.
UPDATE identity.mentor_profiles
SET status  = sqlc.arg('status'),
    version = version + 1
WHERE user_id = sqlc.arg('user_id') AND status = 'pending';
