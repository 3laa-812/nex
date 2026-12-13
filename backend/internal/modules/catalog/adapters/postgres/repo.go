// Package postgres implements the catalog module's repositories with sqlc
// queries. It translates driver errors into domain errors so the app layer
// never inspects SQLSTATE codes.
//
// Every repository is stateless: each method takes the caller's transaction, so
// one instance serves every use case and no connection is held between calls.
// Reads that build one response (stages and their topics) run in one query
// each and are joined in Go.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	catalogdb "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store bundles the module's repositories. Wiring builds one and hands each
// port to the use cases that need it.
type Store struct {
	Tracks   *Tracks
	Skills   *Skills
	Roles    *Roles
	Roadmaps *Roadmaps
	Rubrics  *Rubrics
}

// New returns a Store of stateless repositories.
func New() *Store {
	return &Store{
		Tracks:   &Tracks{},
		Skills:   &Skills{},
		Roles:    &Roles{},
		Roadmaps: &Roadmaps{},
		Rubrics:  &Rubrics{},
	}
}

// q binds the generated queries to the caller's transaction.
func q(tx db.Tx) *catalogdb.Queries { return catalogdb.New(tx) }

// Cursor is a keyset position in a list, newest first.
type Cursor struct {
	UpdatedAt time.Time
	ID        uuid.UUID
}

// ---- jsonb and time mapping ----

func encodeText(t domain.LocalizedText) (json.RawMessage, error) {
	raw, err := json.Marshal(t)
	if err != nil {
		return nil, fmt.Errorf("catalog: encode text: %w", err)
	}
	return raw, nil
}

func decodeText(raw json.RawMessage) (domain.LocalizedText, error) {
	var t domain.LocalizedText
	if len(raw) == 0 {
		return t, nil
	}
	if err := json.Unmarshal(raw, &t); err != nil {
		return domain.LocalizedText{}, fmt.Errorf("catalog: decode text: %w", err)
	}
	return t, nil
}

func encodeJSON[T any](v T, fallback string) (json.RawMessage, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("catalog: encode jsonb: %w", err)
	}
	if len(raw) == 0 || string(raw) == "null" {
		return json.RawMessage(fallback), nil
	}
	return raw, nil
}

func decodeJSON[T any](raw json.RawMessage, out *T) error {
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("catalog: decode jsonb: %w", err)
	}
	return nil
}

func toTimestamp(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func fromTimestamp(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time.UTC()
	return &t
}

// smallInt narrows a domain int to the int32 column type. Versions, positions
// and minutes are small positive numbers.
func smallInt(v int) int32 {
	return int32(v) // #nosec G115 -- a catalog counter never reaches 2^31
}

func mapUnique(err error) error {
	if db.IsCode(err, db.CodeUniqueViolation) {
		return domain.ErrSlugTaken
	}
	return err
}

// ---- domain mapping ----

func toTrack(row catalogdb.ListPublishedTracksRow) (domain.Track, error) {
	name, err := decodeText(row.Name)
	if err != nil {
		return domain.Track{}, err
	}
	return domain.Track{
		ID:       row.ID,
		Slug:     row.Slug,
		Name:     name,
		Family:   domain.TrackFamily(row.Family),
		Status:   domain.PublicationPublished,
		Position: int(row.Position),
	}, nil
}

func toSkill(row catalogdb.CatalogSkill) (domain.Skill, error) {
	name, err := decodeText(row.Name)
	if err != nil {
		return domain.Skill{}, err
	}
	description, err := decodeText(row.Description)
	if err != nil {
		return domain.Skill{}, err
	}
	return domain.Skill{
		ID:          row.ID,
		TrackID:     row.TrackID,
		Slug:        row.Slug,
		Name:        name,
		Description: description,
	}, nil
}

func toRoadmap(row catalogdb.CatalogRoadmap) (domain.Roadmap, error) {
	title, err := decodeText(row.Title)
	if err != nil {
		return domain.Roadmap{}, err
	}
	summary, err := decodeText(row.Summary)
	if err != nil {
		return domain.Roadmap{}, err
	}
	var meta domain.AdvisorMeta
	if err := decodeJSON(row.AdvisorMeta, &meta); err != nil {
		return domain.Roadmap{}, err
	}
	return domain.Roadmap{
		ID:              row.ID,
		TrackID:         row.TrackID,
		Slug:            row.Slug,
		Title:           title,
		Summary:         summary,
		AdvisorMeta:     meta,
		Status:          domain.RoadmapStatus(row.Status),
		CurrentVersion:  int(row.CurrentVersion),
		Version:         int(row.Version),
		ReviewedBy:      row.ReviewedBy,
		ReviewedAt:      fromTimestamp(row.ReviewedAt),
		ReviewExpiresAt: fromTimestamp(row.ReviewExpiresAt),
		UpdatedAt:       row.UpdatedAt.UTC(),
	}, nil
}

// stages joins the stage rows to their topic rows. Both lists arrive ordered.
func stages(stageRows []catalogdb.CatalogRoadmapStage, topicRows []catalogdb.CatalogRoadmapTopic) ([]domain.Stage, error) {
	out := make([]domain.Stage, 0, len(stageRows))
	index := make(map[uuid.UUID]int, len(stageRows))
	for _, row := range stageRows {
		title, err := decodeText(row.Title)
		if err != nil {
			return nil, err
		}
		index[row.ID] = len(out)
		out = append(out, domain.Stage{
			ID:       row.ID,
			Position: int(row.Position),
			Title:    title,
			Topics:   []domain.Topic{},
		})
	}
	for _, row := range topicRows {
		topic, err := toTopic(row)
		if err != nil {
			return nil, err
		}
		if i, ok := index[row.StageID]; ok {
			out[i].Topics = append(out[i].Topics, topic)
		}
	}
	return out, nil
}

func toTopic(row catalogdb.CatalogRoadmapTopic) (domain.Topic, error) {
	title, err := decodeText(row.Title)
	if err != nil {
		return domain.Topic{}, err
	}
	description, err := decodeText(row.Description)
	if err != nil {
		return domain.Topic{}, err
	}
	outcome, err := decodeText(row.Outcome)
	if err != nil {
		return domain.Topic{}, err
	}
	resources := []domain.Resource{}
	if err := decodeJSON(row.Resources, &resources); err != nil {
		return domain.Topic{}, err
	}
	var minutes *int
	if row.EstMinutes != nil {
		m := int(*row.EstMinutes)
		minutes = &m
	}
	return domain.Topic{
		ID:          row.ID,
		Position:    int(row.Position),
		Title:       title,
		Description: description,
		Outcome:     outcome,
		EstMinutes:  minutes,
		SkillIDs:    row.SkillIds,
		Resources:   resources,
	}, nil
}

func toRubric(row catalogdb.CatalogRubric) (domain.Rubric, error) {
	title, err := decodeText(row.Title)
	if err != nil {
		return domain.Rubric{}, err
	}
	criteria := make([]domain.Criterion, 0)
	if err := decodeJSON(row.Criteria, &criteria); err != nil {
		return domain.Rubric{}, err
	}
	return domain.Rubric{
		ID:        row.ID,
		Slug:      row.Slug,
		Version:   int(row.Version),
		Title:     title,
		Status:    domain.RubricStatus(row.Status),
		Criteria:  criteria,
		UpdatedAt: row.UpdatedAt.UTC(),
	}, nil
}

// noRows finds out why a guarded UPDATE matched no row: a missing roadmap, the
// wrong state, or a stale version.
func (r *Roadmaps) noRows(ctx context.Context, tx db.Tx, id uuid.UUID, want domain.RoadmapStatus) error {
	row, err := q(tx).GetRoadmap(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrRoadmapNotFound
	}
	if err != nil {
		return fmt.Errorf("catalog: read roadmap: %w", err)
	}
	if row.Status != string(want) {
		return domain.ErrInvalidState
	}
	return domain.ErrVersionConflict
}
