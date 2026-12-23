-- +goose Up
-- mentoring schema (03-database §10): availability rules, time off, bookings
-- with the exclusion constraints that make overlapping slots impossible,
-- plus session notes, action items and feedback.

CREATE SCHEMA IF NOT EXISTS mentoring;

CREATE TABLE mentoring.availability_rules (
  id           uuid        PRIMARY KEY,
  mentor_id    uuid        NOT NULL,
  weekday      smallint    NOT NULL CHECK (weekday BETWEEN 0 AND 6),
  start_time   time        NOT NULL,
  end_time     time        NOT NULL CHECK (end_time > start_time),
  tz           text        NOT NULL,
  slot_minutes smallint    NOT NULL DEFAULT 45 CHECK (slot_minutes BETWEEN 15 AND 120),
  active       boolean     NOT NULL DEFAULT true
);

-- Serves the active-rule lookup per mentor.
CREATE INDEX availability_rules_mentor_idx
  ON mentoring.availability_rules (mentor_id) WHERE active;

CREATE TABLE mentoring.time_off (
  id        uuid        PRIMARY KEY,
  mentor_id uuid        NOT NULL,
  during    tstzrange   NOT NULL
);

-- Serves time-off overlap checks against a booking range.
CREATE INDEX time_off_mentor_idx
  ON mentoring.time_off USING gist (mentor_id, during);

CREATE TABLE mentoring.bookings (
  id              uuid        PRIMARY KEY,
  mentor_id       uuid        NOT NULL,
  student_id      uuid        NOT NULL,
  during          tstzrange   NOT NULL,
  kind            text        NOT NULL CHECK (kind IN ('roadmap_review','cv_review','project_review','mock_interview','academic_help','qna')),
  topic           text,
  intake          jsonb       NOT NULL DEFAULT '{}',
  brief           jsonb,
  state           text        NOT NULL CHECK (state IN ('held','confirmed','completed','cancelled','no_show','expired')),
  hold_expires_at timestamptz,
  meeting_url     text,
  price_minor     bigint      NOT NULL DEFAULT 0,
  currency        char(3)     NOT NULL DEFAULT 'EGP',
  cancelled_by    uuid,
  version         int         NOT NULL DEFAULT 1,
  created_at      timestamptz NOT NULL DEFAULT now(),
  EXCLUDE USING gist (mentor_id  WITH =, during WITH &&) WHERE (state IN ('held','confirmed')),
  EXCLUDE USING gist (student_id WITH =, during WITH &&) WHERE (state IN ('held','confirmed'))
);

-- Serves the student's booking list and state filter.
CREATE INDEX bookings_student_idx ON mentoring.bookings (student_id, state, (lower(during)));
-- Serves the mentor's booking list and state filter.
CREATE INDEX bookings_mentor_idx  ON mentoring.bookings (mentor_id, state, (lower(during)));
-- Serves the hold-expiry job.
CREATE INDEX bookings_holds_idx   ON mentoring.bookings (hold_expires_at) WHERE state = 'held';

CREATE TABLE mentoring.session_notes (
  booking_id     uuid PRIMARY KEY REFERENCES mentoring.bookings(id),
  mentor_summary text,
  student_notes  text,
  version        int  NOT NULL DEFAULT 1,
  updated_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE mentoring.action_items (
  id           uuid        PRIMARY KEY,
  booking_id   uuid        NOT NULL REFERENCES mentoring.bookings(id),
  student_id   uuid        NOT NULL,
  mentor_id    uuid        NOT NULL,
  title        text        NOT NULL,
  due_at       timestamptz,
  topic_id     uuid,
  state        text        NOT NULL DEFAULT 'open' CHECK (state IN ('open','done','dropped')),
  completed_at timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);

-- Serves the student's open action items.
CREATE INDEX action_items_student_idx ON mentoring.action_items (student_id, state, due_at);

CREATE TABLE mentoring.session_feedback (
  booking_id   uuid    NOT NULL REFERENCES mentoring.bookings(id),
  author_id    uuid    NOT NULL,
  rating       smallint NOT NULL CHECK (rating BETWEEN 1 AND 5),
  would_rebook boolean,
  comment      text,
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (booking_id, author_id)
);

-- +goose Down
SELECT 1;