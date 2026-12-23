-- +goose Up
-- Profile visibility settings (05-domain-rules §8, M7-T4). One row per
-- student: visibility (private by default) and the skill ids they chose to
-- hide from the public proof profile. Mutable: it is a preference, not proof.
CREATE TABLE evidence.profile_settings (
  student_id      uuid        PRIMARY KEY,
  visibility      text        NOT NULL DEFAULT 'private'
                  CHECK (visibility IN ('private','link','public')),
  hidden_skill_ids uuid[]     NOT NULL DEFAULT '{}',
  updated_at      timestamptz NOT NULL DEFAULT now()
);

CREATE TRIGGER profile_settings_touch_updated_at
BEFORE UPDATE ON evidence.profile_settings
FOR EACH ROW EXECUTE FUNCTION platform.touch_updated_at();

-- +goose Down
SELECT 1;