-- +goose Up
CREATE SCHEMA IF NOT EXISTS rooms;

CREATE TABLE rooms.rooms (
  id           uuid PRIMARY KEY,
  owner_id     uuid NOT NULL,
  kind         text NOT NULL CHECK (kind IN ('focus','study','mission','mock_interview')),
  title        text NOT NULL,
  subject      jsonb NOT NULL DEFAULT '{}',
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

-- Partitioned weekly in production; the default partition keeps writes working
-- until the partition job exists (M10-T2).
CREATE TABLE rooms.messages (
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

-- +goose Down
DROP TABLE rooms.session_goals;
DROP TABLE rooms.sessions;
DROP TABLE rooms.messages;
DROP TABLE rooms.room_seq;
DROP TABLE rooms.members;
DROP TABLE rooms.rooms;
DROP SCHEMA rooms;
