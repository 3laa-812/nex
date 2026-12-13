package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	catalogdb "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Rubrics stores rubric versions. A published version never changes.
type Rubrics struct{}

// Get returns one rubric version.
func (r *Rubrics) Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Rubric, error) {
	row, err := q(tx).GetRubric(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Rubric{}, domain.ErrRubricNotFound
	}
	if err != nil {
		return domain.Rubric{}, fmt.Errorf("catalog: get rubric: %w", err)
	}
	return toRubric(row)
}

// List returns one page of rubric versions, newest first.
func (r *Rubrics) List(ctx context.Context, tx db.Tx, status *domain.RubricStatus, afterUpdatedAt *time.Time, afterID *uuid.UUID, limit int32) ([]domain.Rubric, error) {
	params := catalogdb.ListRubricsParams{Lim: limit}
	if status != nil {
		s := string(*status)
		params.Status = &s
	}
	if afterUpdatedAt != nil {
		params.AfterUpdatedAt = toTimestamp(afterUpdatedAt)
		params.AfterID = afterID
	}
	rows, err := q(tx).ListRubrics(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("catalog: list rubrics: %w", err)
	}
	out := make([]domain.Rubric, 0, len(rows))
	for _, row := range rows {
		rubric, err := toRubric(row)
		if err != nil {
			return nil, err
		}
		out = append(out, rubric)
	}
	return out, nil
}

// NextVersion returns the next version number for a slug.
func (r *Rubrics) NextVersion(ctx context.Context, tx db.Tx, slug string) (int, error) {
	next, err := q(tx).NextRubricVersion(ctx, slug)
	if err != nil {
		return 0, fmt.Errorf("catalog: next rubric version: %w", err)
	}
	return int(next), nil
}

// Create inserts a draft rubric as the next version of its slug.
func (r *Rubrics) Create(ctx context.Context, tx db.Tx, rubric domain.Rubric) (domain.Rubric, error) {
	version, err := r.NextVersion(ctx, tx, rubric.Slug)
	if err != nil {
		return domain.Rubric{}, err
	}
	title, err := encodeText(rubric.Title)
	if err != nil {
		return domain.Rubric{}, err
	}
	criteria, err := criteriaJSON(rubric.Criteria)
	if err != nil {
		return domain.Rubric{}, err
	}
	row, err := q(tx).InsertRubric(ctx, catalogdb.InsertRubricParams{
		ID:       rubric.ID,
		Slug:     rubric.Slug,
		Version:  smallInt(version),
		Title:    title,
		Criteria: criteria,
	})
	if err != nil {
		return domain.Rubric{}, fmt.Errorf("catalog: insert rubric: %w", mapUnique(err))
	}
	return toRubric(row)
}

// Update replaces a draft rubric. A published rubric is immutable, and a stale
// expectedUpdatedAt is a version conflict.
func (r *Rubrics) Update(ctx context.Context, tx db.Tx, rubric domain.Rubric, expectedUpdatedAt time.Time) (domain.Rubric, error) {
	title, err := encodeText(rubric.Title)
	if err != nil {
		return domain.Rubric{}, err
	}
	criteria, err := criteriaJSON(rubric.Criteria)
	if err != nil {
		return domain.Rubric{}, err
	}
	row, err := q(tx).UpdateRubric(ctx, catalogdb.UpdateRubricParams{
		Title:             title,
		Criteria:          criteria,
		ID:                rubric.ID,
		ExpectedUpdatedAt: expectedUpdatedAt.UTC(),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Rubric{}, r.whyNoUpdate(ctx, tx, rubric.ID)
	}
	if err != nil {
		return domain.Rubric{}, fmt.Errorf("catalog: update rubric: %w", err)
	}
	return toRubric(row)
}

// Publish flips a draft rubric to published.
func (r *Rubrics) Publish(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Rubric, error) {
	row, err := q(tx).PublishRubric(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Rubric{}, r.whyNoUpdate(ctx, tx, id)
	}
	if err != nil {
		return domain.Rubric{}, fmt.Errorf("catalog: publish rubric: %w", err)
	}
	return toRubric(row)
}

// whyNoUpdate tells a missing rubric from a published one.
func (r *Rubrics) whyNoUpdate(ctx context.Context, tx db.Tx, id uuid.UUID) error {
	row, err := q(tx).GetRubric(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrRubricNotFound
	}
	if err != nil {
		return fmt.Errorf("catalog: read rubric: %w", err)
	}
	if row.Status != string(domain.RubricDraft) {
		return domain.ErrRubricImmutable
	}
	return domain.ErrVersionConflict
}

// criteriaJSON encodes the criteria array, keeping the API field names.
func criteriaJSON(criteria []domain.Criterion) (json.RawMessage, error) {
	if criteria == nil {
		criteria = []domain.Criterion{}
	}
	return encodeJSON(criteria, "[]")
}
