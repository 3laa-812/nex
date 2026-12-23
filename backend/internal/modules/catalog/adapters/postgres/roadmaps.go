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

// Roadmaps stores roadmap working copies and their published snapshots.
type Roadmaps struct{}

// Get returns one working copy with its stages and topics.
func (r *Roadmaps) Get(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Roadmap, error) {
	row, err := q(tx).GetRoadmap(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Roadmap{}, domain.ErrRoadmapNotFound
	}
	if err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: get roadmap: %w", err)
	}
	rm, err := toRoadmap(row)
	if err != nil {
		return domain.Roadmap{}, err
	}
	rm.Stages, err = r.stages(ctx, tx, id)
	if err != nil {
		return domain.Roadmap{}, err
	}
	return rm, nil
}

// ListAdvisorRoadmaps returns published roadmaps with advisor metadata.
func (r *Roadmaps) ListAdvisorRoadmaps(ctx context.Context, tx db.Tx) ([]domain.AdvisorCandidate, error) {
	rows, err := q(tx).ListAdvisorRoadmaps(ctx)
	if err != nil {
		return nil, fmt.Errorf("catalog: list advisor roadmaps: %w", err)
	}
	out := make([]domain.AdvisorCandidate, 0, len(rows))
	for _, row := range rows {
		title, err := decodeText(row.Title)
		if err != nil {
			return nil, err
		}
		var meta domain.AdvisorMeta
		if err := decodeJSON(row.AdvisorMeta, &meta); err != nil {
			return nil, err
		}
		out = append(out, domain.AdvisorCandidate{
			ID: row.ID, TrackID: row.TrackID, Slug: row.Slug, Title: title, AdvisorMeta: meta,
		})
	}
	return out, nil
}

// ListAdmin returns one page of working copies, newest first.
func (r *Roadmaps) ListAdmin(ctx context.Context, tx db.Tx, status *domain.RoadmapStatus, afterUpdatedAt *time.Time, afterID *uuid.UUID, limit int32) ([]domain.Summary, error) {
	params := catalogdb.ListAdminRoadmapsParams{Lim: limit}
	if status != nil {
		s := string(*status)
		params.Status = &s
	}
	if afterUpdatedAt != nil {
		params.AfterUpdatedAt = toTimestamp(afterUpdatedAt)
		params.AfterID = afterID
	}
	rows, err := q(tx).ListAdminRoadmaps(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("catalog: list roadmaps: %w", err)
	}
	out := make([]domain.Summary, 0, len(rows))
	for _, row := range rows {
		title, err := decodeText(row.Title)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.Summary{
			ID:             row.ID,
			TrackID:        row.TrackID,
			Slug:           row.Slug,
			Title:          title,
			Status:         domain.RoadmapStatus(row.Status),
			CurrentVersion: int(row.CurrentVersion),
			Version:        int(row.Version),
			UpdatedAt:      row.UpdatedAt.UTC(),
		})
	}
	return out, nil
}

// Create inserts a draft roadmap with its stages and topics.
func (r *Roadmaps) Create(ctx context.Context, tx db.Tx, rm domain.Roadmap) (domain.Roadmap, error) {
	title, err := encodeText(rm.Title)
	if err != nil {
		return domain.Roadmap{}, err
	}
	summary, err := encodeJSON(rm.Summary, "{}")
	if err != nil {
		return domain.Roadmap{}, err
	}
	meta, err := encodeJSON(rm.AdvisorMeta, "{}")
	if err != nil {
		return domain.Roadmap{}, err
	}
	row, err := q(tx).InsertRoadmap(ctx, catalogdb.InsertRoadmapParams{
		ID:          rm.ID,
		TrackID:     rm.TrackID,
		Slug:        rm.Slug,
		Title:       title,
		Summary:     summary,
		AdvisorMeta: meta,
	})
	if err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: insert roadmap: %w", mapUnique(err))
	}
	created, err := toRoadmap(row)
	if err != nil {
		return domain.Roadmap{}, err
	}
	if err := r.writeStages(ctx, tx, rm); err != nil {
		return domain.Roadmap{}, err
	}
	created.Stages = rm.Stages
	return created, nil
}

// Replace writes a full working copy, guarded by expectedVersion. Editing a
// published roadmap returns it to draft and the stored snapshot is untouched.
func (r *Roadmaps) Replace(ctx context.Context, tx db.Tx, rm domain.Roadmap, expectedVersion int) (domain.Roadmap, error) {
	title, err := encodeText(rm.Title)
	if err != nil {
		return domain.Roadmap{}, err
	}
	summary, err := encodeJSON(rm.Summary, "{}")
	if err != nil {
		return domain.Roadmap{}, err
	}
	meta, err := encodeJSON(rm.AdvisorMeta, "{}")
	if err != nil {
		return domain.Roadmap{}, err
	}
	row, err := q(tx).UpdateRoadmap(ctx, catalogdb.UpdateRoadmapParams{
		TrackID:         rm.TrackID,
		Slug:            rm.Slug,
		Title:           title,
		Summary:         summary,
		AdvisorMeta:     meta,
		ID:              rm.ID,
		ExpectedVersion: smallInt(expectedVersion),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Roadmap{}, r.stale(ctx, tx, rm.ID)
	}
	if err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: update roadmap: %w", mapUnique(err))
	}
	stored, err := toRoadmap(row)
	if err != nil {
		return domain.Roadmap{}, err
	}
	if err := q(tx).DeleteRoadmapStages(ctx, rm.ID); err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: delete roadmap stages: %w", err)
	}
	if err := r.writeStages(ctx, tx, rm); err != nil {
		return domain.Roadmap{}, err
	}
	stored.Stages = rm.Stages
	return stored, nil
}

// Submit records the reviewing mentor and moves a draft to review.
func (r *Roadmaps) Submit(ctx context.Context, tx db.Tx, id uuid.UUID, expectedVersion int, reviewer uuid.UUID) (domain.Roadmap, error) {
	row, err := q(tx).SubmitRoadmap(ctx, catalogdb.SubmitRoadmapParams{
		ReviewedBy:      &reviewer,
		ID:              id,
		ExpectedVersion: smallInt(expectedVersion),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Roadmap{}, r.noRows(ctx, tx, id, domain.RoadmapDraft)
	}
	if err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: submit roadmap: %w", err)
	}
	rm, err := toRoadmap(row)
	if err != nil {
		return domain.Roadmap{}, err
	}
	rm.Stages, err = r.stages(ctx, tx, id)
	if err != nil {
		return domain.Roadmap{}, err
	}
	return rm, nil
}

// Publish moves a reviewed roadmap to published and writes the immutable
// snapshot of its stages in the same transaction.
func (r *Roadmaps) Publish(ctx context.Context, tx db.Tx, id uuid.UUID, expectedVersion int, publisher uuid.UUID, now time.Time) (domain.Roadmap, error) {
	stages, err := r.stages(ctx, tx, id)
	if err != nil {
		return domain.Roadmap{}, err
	}
	row, err := q(tx).PublishRoadmap(ctx, catalogdb.PublishRoadmapParams{
		ID:              id,
		ExpectedVersion: smallInt(expectedVersion),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Roadmap{}, r.noRows(ctx, tx, id, domain.RoadmapReview)
	}
	if err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: publish roadmap: %w", err)
	}
	rm, err := toRoadmap(row)
	if err != nil {
		return domain.Roadmap{}, err
	}
	rm.Stages = stages
	snapshot, err := json.Marshal(domain.Snapshot{Title: rm.Title, Summary: rm.Summary, Stages: stages})
	if err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: encode snapshot: %w", err)
	}
	if err := q(tx).InsertRoadmapVersion(ctx, catalogdb.InsertRoadmapVersionParams{
		RoadmapID:   id,
		Version:     row.CurrentVersion,
		Snapshot:    snapshot,
		PublishedAt: now.UTC(),
		PublishedBy: publisher,
	}); err != nil {
		return domain.Roadmap{}, fmt.Errorf("catalog: insert roadmap version: %w", err)
	}
	return rm, nil
}

// ListPublished returns one page of published roadmap summaries.
func (r *Roadmaps) ListPublished(ctx context.Context, tx db.Tx, trackID *uuid.UUID, afterSlug *string, limit int32) ([]domain.PublishedSummary, error) {
	rows, err := q(tx).ListPublishedRoadmaps(ctx, catalogdb.ListPublishedRoadmapsParams{
		TrackID:   trackID,
		AfterSlug: afterSlug,
		Lim:       limit,
	})
	if err != nil {
		return nil, fmt.Errorf("catalog: list published roadmaps: %w", err)
	}
	out := make([]domain.PublishedSummary, 0, len(rows))
	for _, row := range rows {
		title, err := decodeText(row.Title)
		if err != nil {
			return nil, err
		}
		summary, err := decodeText(row.Summary)
		if err != nil {
			return nil, err
		}
		out = append(out, domain.PublishedSummary{
			ID:              row.ID,
			TrackID:         row.TrackID,
			Slug:            row.Slug,
			Title:           title,
			Summary:         summary,
			Version:         int(row.CurrentVersion),
			ReviewExpiresAt: fromTimestamp(row.ReviewExpiresAt),
			UpdatedAt:       row.UpdatedAt.UTC(),
		})
	}
	return out, nil
}

// GetPublished returns one published roadmap from its immutable snapshot.
func (r *Roadmaps) GetPublished(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Published, error) {
	row, err := q(tx).GetPublishedRoadmap(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Published{}, domain.ErrRoadmapNotFound
	}
	if err != nil {
		return domain.Published{}, fmt.Errorf("catalog: get published roadmap: %w", err)
	}
	title, err := decodeText(row.Title)
	if err != nil {
		return domain.Published{}, err
	}
	summary, err := decodeText(row.Summary)
	if err != nil {
		return domain.Published{}, err
	}
	var snapshot domain.Snapshot
	if err := decodeJSON(row.Snapshot, &snapshot); err != nil {
		return domain.Published{}, err
	}
	if snapshot.Title.EN != "" || snapshot.Title.AR != "" {
		title = snapshot.Title
	}
	if snapshot.Summary.EN != "" || snapshot.Summary.AR != "" {
		summary = snapshot.Summary
	}
	return domain.Published{
		ID:              row.ID,
		TrackID:         row.TrackID,
		Slug:            row.Slug,
		Title:           title,
		Summary:         summary,
		Version:         int(row.CurrentVersion),
		Stages:          snapshot.Stages,
		PublishedAt:     row.PublishedAt.UTC(),
		ReviewExpiresAt: fromTimestamp(row.ReviewExpiresAt),
	}, nil
}

// stages loads the stage and topic rows of one working copy.
func (r *Roadmaps) stages(ctx context.Context, tx db.Tx, id uuid.UUID) ([]domain.Stage, error) {
	stageRows, err := q(tx).ListRoadmapStages(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("catalog: list roadmap stages: %w", err)
	}
	topicRows, err := q(tx).ListRoadmapTopics(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("catalog: list roadmap topics: %w", err)
	}
	return stages(stageRows, topicRows)
}

// writeStages inserts every stage and topic of rm.
func (r *Roadmaps) writeStages(ctx context.Context, tx db.Tx, rm domain.Roadmap) error {
	for _, stage := range rm.Stages {
		title, err := encodeText(stage.Title)
		if err != nil {
			return err
		}
		if err := q(tx).InsertRoadmapStage(ctx, catalogdb.InsertRoadmapStageParams{
			ID:        stage.ID,
			RoadmapID: rm.ID,
			Position:  smallInt(stage.Position),
			Title:     title,
		}); err != nil {
			return fmt.Errorf("catalog: insert stage: %w", err)
		}
		for _, topic := range stage.Topics {
			if err := insertTopic(ctx, tx, stage.ID, topic); err != nil {
				return err
			}
		}
	}
	return nil
}

func insertTopic(ctx context.Context, tx db.Tx, stageID uuid.UUID, topic domain.Topic) error {
	title, err := encodeText(topic.Title)
	if err != nil {
		return err
	}
	description, err := encodeJSON(topic.Description, "{}")
	if err != nil {
		return err
	}
	outcome, err := encodeJSON(topic.Outcome, "{}")
	if err != nil {
		return err
	}
	resources, err := encodeJSON(topic.Resources, "[]")
	if err != nil {
		return err
	}
	var minutes *int32
	if topic.EstMinutes != nil {
		m := smallInt(*topic.EstMinutes)
		minutes = &m
	}
	if err := q(tx).InsertRoadmapTopic(ctx, catalogdb.InsertRoadmapTopicParams{
		ID:          topic.ID,
		StageID:     stageID,
		Position:    smallInt(topic.Position),
		Title:       title,
		Description: description,
		Resources:   resources,
		Outcome:     outcome,
		EstMinutes:  minutes,
		SkillIds:    topic.SkillIDs,
	}); err != nil {
		return fmt.Errorf("catalog: insert topic: %w", err)
	}
	return nil
}

// stale reports whether a guarded UPDATE failed because the roadmap vanished or
// because another writer moved its version.
func (r *Roadmaps) stale(ctx context.Context, tx db.Tx, id uuid.UUID) error {
	if _, err := q(tx).GetRoadmap(ctx, id); errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrRoadmapNotFound
	}
	return domain.ErrVersionConflict
}
