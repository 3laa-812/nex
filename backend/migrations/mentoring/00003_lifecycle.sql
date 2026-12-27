-- +goose Up
-- D-19: Mutual-consent rescheduling requests. Original booking remains confirmed
-- until the other participant accepts and slot availability is re-checked atomically.
CREATE TABLE IF NOT EXISTS mentoring.reschedule_requests (
  id             uuid        PRIMARY KEY,
  booking_id     uuid        NOT NULL REFERENCES mentoring.bookings(id),
  requested_by   uuid        NOT NULL,
  proposed_start timestamptz NOT NULL,
  proposed_end   timestamptz NOT NULL,
  state          text        NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','accepted','rejected','expired')),
  decided_by     uuid,
  decided_at     timestamptz,
  created_at     timestamptz NOT NULL DEFAULT now(),
  CHECK (proposed_end > proposed_start)
);
CREATE INDEX IF NOT EXISTS reschedule_requests_booking_idx
  ON mentoring.reschedule_requests (booking_id, state, created_at DESC);

-- D-26 & D-38: Either participant confirms completion; 24h objection window
-- before automatic finalization or admin dispute resolution.
CREATE TABLE IF NOT EXISTS mentoring.completion_proposals (
  booking_id       uuid        PRIMARY KEY REFERENCES mentoring.bookings(id),
  confirmed_by     uuid        NOT NULL,
  confirmed_at     timestamptz NOT NULL DEFAULT now(),
  auto_finalize_at timestamptz NOT NULL,
  objection_by     uuid,
  objection_at     timestamptz,
  objection_note   text,
  finalized_at     timestamptz,
  resolved_by      uuid,
  resolution_note  text
);
CREATE INDEX IF NOT EXISTS completion_proposals_finalize_idx
  ON mentoring.completion_proposals (auto_finalize_at)
  WHERE finalized_at IS NULL AND objection_at IS NULL;

-- D-25 & D-47: Either participant may report a no-show within 24h after start.
CREATE TABLE IF NOT EXISTS mentoring.no_show_reports (
  id          uuid        PRIMARY KEY,
  booking_id  uuid        NOT NULL REFERENCES mentoring.bookings(id),
  reported_by uuid        NOT NULL,
  absent_user uuid        NOT NULL,
  reason      text,
  state       text        NOT NULL DEFAULT 'open' CHECK (state IN ('open','reviewed','dismissed')),
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (booking_id, reported_by)
);

-- D-08: Single private participant-only mentor reply to a student rating.
CREATE TABLE IF NOT EXISTS mentoring.rating_replies (
  booking_id  uuid        PRIMARY KEY REFERENCES mentoring.bookings(id),
  mentor_id   uuid        NOT NULL,
  body        text        NOT NULL CHECK (char_length(btrim(body)) BETWEEN 1 AND 1000),
  hidden      boolean     NOT NULL DEFAULT false,
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
SELECT 1;
