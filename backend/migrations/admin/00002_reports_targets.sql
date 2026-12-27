-- +goose Up
-- D-42: Expand report target types to cover public profiles, evidence,
-- mentor replies, and published CMS content (roadmaps, rubrics, missions, simulations).
ALTER TABLE admin.reports DROP CONSTRAINT IF EXISTS reports_target_type_check;
ALTER TABLE admin.reports
  ADD CONSTRAINT reports_target_type_check CHECK (
    target_type IN (
      'user', 'room', 'message', 'review', 'submission',
      'profile', 'evidence', 'mentor_reply',
      'roadmap', 'rubric', 'mission', 'simulation'
    )
  );

CREATE TABLE IF NOT EXISTS admin.report_actions (
  id          uuid        PRIMARY KEY,
  report_id   uuid        NOT NULL REFERENCES admin.reports(id),
  actor_id    uuid        NOT NULL,
  action      text        NOT NULL CHECK (action IN ('review','dismiss','suspend_user','close_room','hide_content','unhide_content')),
  note        text,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS report_actions_report_idx ON admin.report_actions (report_id, created_at);

-- +goose Down
SELECT 1;
