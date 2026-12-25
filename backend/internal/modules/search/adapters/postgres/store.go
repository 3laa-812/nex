// Package postgres is the search persistence adapter.
//
//nolint:revive
package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/3laa-812/nex/backend/internal/modules/search/domain"
)

// Store implements the search app repository.
type Store struct {
	pool *pgxpool.Pool
}

// New creates a Store.
func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) UpsertMentorDoc(ctx context.Context, d domain.MentorDoc) error {
	level := d.Level
	var levelPtr *string
	if level != nil {
		v := *level
		levelPtr = &v
	}
	var rating *float64
	if d.RatingAvg != nil {
		r := *d.RatingAvg
		rating = &r
	}
	_, err := s.pool.Exec(ctx, `
INSERT INTO search.mentor_docs (mentor_id, name, name_norm, headline_norm, topics_norm, kind, level, track_ids, languages, verification_level, rating_avg, rating_count, next_available_at, status, doc_version, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,now())
ON CONFLICT (mentor_id) DO UPDATE SET
  name = EXCLUDED.name,
  name_norm = EXCLUDED.name_norm,
  headline_norm = EXCLUDED.headline_norm,
  topics_norm = EXCLUDED.topics_norm,
  kind = EXCLUDED.kind,
  level = EXCLUDED.level,
  track_ids = EXCLUDED.track_ids,
  languages = EXCLUDED.languages,
  verification_level = EXCLUDED.verification_level,
  rating_avg = EXCLUDED.rating_avg,
  rating_count = EXCLUDED.rating_count,
  next_available_at = EXCLUDED.next_available_at,
  status = EXCLUDED.status,
  doc_version = EXCLUDED.doc_version,
  updated_at = now()
WHERE search.mentor_docs.doc_version < EXCLUDED.doc_version`,
		d.MentorID, d.Name, d.NameNorm, d.HeadlineNorm, d.TopicsNorm, d.Kind, levelPtr, d.TrackIDs, d.Languages, d.VerificationLevel, rating, d.RatingCount, d.NextAvailableAt, d.Status, d.DocVersion)
	if err != nil {
		return fmt.Errorf("search: upsert mentor doc: %w", err)
	}
	return nil
}

func (s *Store) UpsertMissionDoc(ctx context.Context, d domain.MissionDoc) error {
	_, err := s.pool.Exec(ctx, `
INSERT INTO search.mission_docs (mission_id, title_norm, brief_norm, track_id, status, doc_version, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,now())
ON CONFLICT (mission_id) DO UPDATE SET
  title_norm = EXCLUDED.title_norm,
  brief_norm = EXCLUDED.brief_norm,
  track_id = EXCLUDED.track_id,
  status = EXCLUDED.status,
  doc_version = EXCLUDED.doc_version,
  updated_at = now()
WHERE search.mission_docs.doc_version < EXCLUDED.doc_version`,
		d.MissionID, d.TitleNorm, d.BriefNorm, d.TrackID, d.Status, d.DocVersion)
	if err != nil {
		return fmt.Errorf("search: upsert mission doc: %w", err)
	}
	return nil
}

func (s *Store) UpsertRoomDoc(ctx context.Context, d domain.RoomDoc) error {
	_, err := s.pool.Exec(ctx, `
INSERT INTO search.room_docs (room_id, title_norm, subject_norm, status, doc_version, updated_at)
VALUES ($1,$2,$3,$4,$5,now())
ON CONFLICT (room_id) DO UPDATE SET
  title_norm = EXCLUDED.title_norm,
  subject_norm = EXCLUDED.subject_norm,
  status = EXCLUDED.status,
  doc_version = EXCLUDED.doc_version,
  updated_at = now()
WHERE search.room_docs.doc_version < EXCLUDED.doc_version`,
		d.RoomID, d.TitleNorm, d.SubjectNorm, d.Status, d.DocVersion)
	if err != nil {
		return fmt.Errorf("search: upsert room doc: %w", err)
	}
	return nil
}

func (s *Store) UpsertRoadmapDoc(ctx context.Context, d domain.RoadmapDoc) error {
	_, err := s.pool.Exec(ctx, `
INSERT INTO search.roadmap_docs (roadmap_id, title_norm, summary_norm, track_id, status, doc_version, updated_at)
VALUES ($1,$2,$3,$4,$5,$6,now())
ON CONFLICT (roadmap_id) DO UPDATE SET
  title_norm = EXCLUDED.title_norm,
  summary_norm = EXCLUDED.summary_norm,
  track_id = EXCLUDED.track_id,
  status = EXCLUDED.status,
  doc_version = EXCLUDED.doc_version,
  updated_at = now()
WHERE search.roadmap_docs.doc_version < EXCLUDED.doc_version`,
		d.RoadmapID, d.TitleNorm, d.SummaryNorm, d.TrackID, d.Status, d.DocVersion)
	if err != nil {
		return fmt.Errorf("search: upsert roadmap doc: %w", err)
	}
	return nil
}

func (s *Store) SearchMentors(ctx context.Context, q string, trackID *uuid.UUID, kind, status string, limit int) ([]domain.MentorDoc, error) {
	args := []any{}
	where := []string{}
	if q != "" {
		where = append(where, "tsv @@ plainto_tsquery('simple', $"+fmt.Sprint(len(args)+1)+")")
		args = append(args, q)
	}
	if trackID != nil {
		where = append(where, "track_ids @> $"+fmt.Sprint(len(args)+1)+"::uuid[]")
		args = append(args, []uuid.UUID{*trackID})
	}
	if kind != "" {
		where = append(where, "kind = $"+fmt.Sprint(len(args)+1))
		args = append(args, kind)
	}
	if status != "" {
		where = append(where, "status = $"+fmt.Sprint(len(args)+1))
		args = append(args, status)
	}
	sqlq := `SELECT mentor_id, name, name_norm, headline_norm, topics_norm, kind, level, track_ids, languages, verification_level, rating_avg, rating_count, next_available_at, status, doc_version, updated_at FROM search.mentor_docs`
	if len(where) > 0 {
		sqlq += " WHERE " + join(where, " AND ")
	}
	sqlq += " ORDER BY (CASE WHEN $" + fmt.Sprint(len(args)+1) + " = '' THEN 0 ELSE ts_rank(tsv, plainto_tsquery('simple', $" + fmt.Sprint(len(args)+1) + ")) END) DESC, rating_avg DESC NULLS LAST, updated_at DESC, mentor_id DESC LIMIT $" + fmt.Sprint(len(args)+2)
	args = append(args, q)
	args = append(args, limit)
	rows, err := s.pool.Query(ctx, sqlq, args...)
	if err != nil {
		return nil, fmt.Errorf("search: query mentors: %w", err)
	}
	defer rows.Close()
	var out []domain.MentorDoc
	for rows.Next() {
		var d domain.MentorDoc
		var level *string
		var rating *float64
		var tracks []uuid.UUID
		var langs []string
		if err := rows.Scan(&d.MentorID, &d.Name, &d.NameNorm, &d.HeadlineNorm, &d.TopicsNorm, &d.Kind, &level, &tracks, &langs, &d.VerificationLevel, &rating, &d.RatingCount, &d.NextAvailableAt, &d.Status, &d.DocVersion, &d.UpdatedAt); err != nil {
			return nil, err
		}
		d.Level = level
		d.RatingAvg = rating
		d.TrackIDs = tracks
		d.Languages = langs
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) SearchRoadmaps(ctx context.Context, q string, trackID *uuid.UUID, status string, limit int) ([]domain.RoadmapDoc, error) {
	args := []any{}
	where := []string{}
	if q != "" {
		where = append(where, "tsv @@ plainto_tsquery('simple', $"+fmt.Sprint(len(args)+1)+")")
		args = append(args, q)
	}
	if trackID != nil {
		where = append(where, "track_id = $"+fmt.Sprint(len(args)+1))
		args = append(args, *trackID)
	}
	if status != "" {
		where = append(where, "status = $"+fmt.Sprint(len(args)+1))
		args = append(args, status)
	}
	sqlq := `SELECT roadmap_id, title_norm, summary_norm, track_id, status, doc_version, updated_at FROM search.roadmap_docs`
	if len(where) > 0 {
		sqlq += " WHERE " + join(where, " AND ")
	}
	sqlq += " ORDER BY (CASE WHEN $" + fmt.Sprint(len(args)+1) + " = '' THEN 0 ELSE ts_rank(tsv, plainto_tsquery('simple', $" + fmt.Sprint(len(args)+1) + ")) END) DESC, updated_at DESC LIMIT $" + fmt.Sprint(len(args)+2)
	args = append(args, q)
	args = append(args, limit)
	rows, err := s.pool.Query(ctx, sqlq, args...)
	if err != nil {
		return nil, fmt.Errorf("search: query roadmaps: %w", err)
	}
	defer rows.Close()
	var out []domain.RoadmapDoc
	for rows.Next() {
		var d domain.RoadmapDoc
		if err := rows.Scan(&d.RoadmapID, &d.TitleNorm, &d.SummaryNorm, &d.TrackID, &d.Status, &d.DocVersion, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) SearchRooms(ctx context.Context, q string, status string, limit int) ([]domain.RoomDoc, error) {
	args := []any{}
	where := []string{}
	if q != "" {
		where = append(where, "tsv @@ plainto_tsquery('simple', $"+fmt.Sprint(len(args)+1)+")")
		args = append(args, q)
	}
	if status != "" {
		where = append(where, "status = $"+fmt.Sprint(len(args)+1))
		args = append(args, status)
	}
	sqlq := `SELECT room_id, title_norm, subject_norm, status, doc_version, updated_at FROM search.room_docs`
	if len(where) > 0 {
		sqlq += " WHERE " + join(where, " AND ")
	}
	sqlq += " ORDER BY (CASE WHEN $" + fmt.Sprint(len(args)+1) + " = '' THEN 0 ELSE ts_rank(tsv, plainto_tsquery('simple', $" + fmt.Sprint(len(args)+1) + ")) END) DESC, updated_at DESC LIMIT $" + fmt.Sprint(len(args)+2)
	args = append(args, q)
	args = append(args, limit)
	rows, err := s.pool.Query(ctx, sqlq, args...)
	if err != nil {
		return nil, fmt.Errorf("search: query rooms: %w", err)
	}
	defer rows.Close()
	var out []domain.RoomDoc
	for rows.Next() {
		var d domain.RoomDoc
		if err := rows.Scan(&d.RoomID, &d.TitleNorm, &d.SubjectNorm, &d.Status, &d.DocVersion, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func join(parts []string, sep string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += sep
		}
		out += p
	}
	return out
}
