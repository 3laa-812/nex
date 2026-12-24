-- +goose Up
CREATE SCHEMA IF NOT EXISTS search;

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
  doc_version    int  NOT NULL,
  updated_at     timestamptz NOT NULL DEFAULT now(),
  tsv tsvector GENERATED ALWAYS AS (
    to_tsvector('simple', coalesce(name_norm,'') || ' ' || coalesce(headline_norm,'') || ' ' || coalesce(topics_norm,''))
  ) STORED
);
CREATE INDEX mentor_docs_tsv_idx   ON search.mentor_docs USING gin (tsv);
CREATE INDEX mentor_docs_trgm_idx  ON search.mentor_docs USING gin (name_norm gin_trgm_ops);
CREATE INDEX mentor_docs_tracks_idx ON search.mentor_docs USING gin (track_ids);
CREATE INDEX mentor_docs_filter_idx ON search.mentor_docs (status, kind);

CREATE TABLE search.roadmap_docs (
  roadmap_id     uuid PRIMARY KEY,
  title_norm     text NOT NULL,
  summary_norm   text NOT NULL DEFAULT '',
  track_id       uuid NOT NULL,
  status         text NOT NULL,
  doc_version    int  NOT NULL,
  updated_at     timestamptz NOT NULL DEFAULT now(),
  tsv tsvector GENERATED ALWAYS AS (
    to_tsvector('simple', coalesce(title_norm,'') || ' ' || coalesce(summary_norm,''))
  ) STORED
);
CREATE INDEX roadmap_docs_tsv_idx ON search.roadmap_docs USING gin (tsv);
CREATE INDEX roadmap_docs_track_idx ON search.roadmap_docs (track_id);

CREATE TABLE search.mission_docs (
  mission_id     uuid PRIMARY KEY,
  title_norm     text NOT NULL,
  brief_norm     text NOT NULL DEFAULT '',
  track_id       uuid,
  status         text NOT NULL,
  doc_version    int  NOT NULL,
  updated_at     timestamptz NOT NULL DEFAULT now(),
  tsv tsvector GENERATED ALWAYS AS (
    to_tsvector('simple', coalesce(title_norm,'') || ' ' || coalesce(brief_norm,''))
  ) STORED
);
CREATE INDEX mission_docs_tsv_idx ON search.mission_docs USING gin (tsv);

CREATE TABLE search.room_docs (
  room_id        uuid PRIMARY KEY,
  title_norm     text NOT NULL,
  subject_norm   text NOT NULL DEFAULT '',
  status         text NOT NULL,
  doc_version    int  NOT NULL,
  updated_at     timestamptz NOT NULL DEFAULT now(),
  tsv tsvector GENERATED ALWAYS AS (
    to_tsvector('simple', coalesce(title_norm,'') || ' ' || coalesce(subject_norm,''))
  ) STORED
);
CREATE INDEX room_docs_tsv_idx ON search.room_docs USING gin (tsv);