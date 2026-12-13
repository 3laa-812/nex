package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	catalogdb "github.com/3laa-812/nex/backend/internal/modules/catalog/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ExpiredRoadmap is one published roadmap past review_expires_at.
type ExpiredRoadmap struct {
	ID              uuid.UUID
	Slug            string
	ReviewExpiresAt time.Time
}

// PublishedSnapshot is the immutable payload of one visible roadmap.
type PublishedSnapshot struct {
	RoadmapID uuid.UUID
	Slug      string
	Stages    []domain.Stage
}

// ListReviewExpired returns one keyset page of roadmaps past their review date.
func (r *Roadmaps) ListReviewExpired(ctx context.Context, tx db.Tx, afterID *uuid.UUID, limit int32) ([]ExpiredRoadmap, error) {
	rows, err := q(tx).ListReviewExpiredRoadmaps(ctx, catalogdb.ListReviewExpiredRoadmapsParams{
		AfterID: afterID,
		Lim:     limit,
	})
	if err != nil {
		return nil, fmt.Errorf("catalog: list review-expired roadmaps: %w", err)
	}
	out := make([]ExpiredRoadmap, 0, len(rows))
	for _, row := range rows {
		expires := row.ReviewExpiresAt
		if !expires.Valid {
			continue
		}
		out = append(out, ExpiredRoadmap{
			ID:              row.ID,
			Slug:            row.Slug,
			ReviewExpiresAt: expires.Time.UTC(),
		})
	}
	return out, nil
}

// ListPublishedSnapshots returns one keyset page of published snapshots.
func (r *Roadmaps) ListPublishedSnapshots(ctx context.Context, tx db.Tx, afterID *uuid.UUID, limit int32) ([]PublishedSnapshot, error) {
	rows, err := q(tx).ListPublishedRoadmapSnapshots(ctx, catalogdb.ListPublishedRoadmapSnapshotsParams{
		AfterID: afterID,
		Lim:     limit,
	})
	if err != nil {
		return nil, fmt.Errorf("catalog: list published snapshots: %w", err)
	}
	out := make([]PublishedSnapshot, 0, len(rows))
	for _, row := range rows {
		var snapshot domain.Snapshot
		if err := decodeJSON(row.Snapshot, &snapshot); err != nil {
			return nil, err
		}
		out = append(out, PublishedSnapshot{
			RoadmapID: row.RoadmapID,
			Slug:      row.RoadmapSlug,
			Stages:    snapshot.Stages,
		})
	}
	return out, nil
}
