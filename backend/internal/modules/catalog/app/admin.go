package app

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// RoadmapInput is the admin-editable part of a roadmap working copy.
type RoadmapInput struct {
	TrackID     uuid.UUID
	Slug        string
	Title       domain.LocalizedText
	Summary     domain.LocalizedText
	AdvisorMeta domain.AdvisorMeta
	Stages      []domain.Stage
}

// RubricInput is the admin-editable part of a rubric version.
type RubricInput struct {
	Slug     string
	Title    domain.LocalizedText
	Criteria []domain.Criterion
}

// adminCursor is the decoded keyset position of an admin list: newest first,
// so the next page starts below (updatedAt, id).
type adminCursor struct {
	UpdatedAt time.Time `json:"updatedAt"`
	ID        uuid.UUID `json:"id"`
}

// ListRoadmapsAdmin returns one page of working copies, newest first.
func (s *Service) ListRoadmapsAdmin(ctx context.Context, status *domain.RoadmapStatus, q PageQuery) (Page[domain.Summary], error) {
	if status != nil && !status.Valid() {
		return Page[domain.Summary]{}, Translate(domain.ErrStatusInvalid)
	}
	after, err := decodeAdminCursor(q.Cursor)
	if err != nil {
		return Page[domain.Summary]{}, err
	}
	limit := httpx.NormalizeLimit(q.Limit)
	var rows []domain.Summary
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rows, err = s.adminRoadmaps.ListAdmin(ctx, tx, status, cursorTime(after), cursorID(after), int32(limit+1)) //nolint:gosec // limit is bounded by NormalizeLimit
		return err
	})
	if err != nil {
		return Page[domain.Summary]{}, Translate(err)
	}
	return adminPage(rows, limit, func(it domain.Summary) adminCursor {
		return adminCursor{UpdatedAt: it.UpdatedAt, ID: it.ID}
	})
}

// GetRoadmapAdmin returns one working copy with its stages and topics.
func (s *Service) GetRoadmapAdmin(ctx context.Context, id uuid.UUID) (domain.Roadmap, error) {
	var out domain.Roadmap
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.adminRoadmaps.Get(ctx, tx, id)
		return err
	})
	return out, Translate(err)
}

// CreateRoadmap writes a new draft and returns it.
func (s *Service) CreateRoadmap(ctx context.Context, in RoadmapInput) (domain.Roadmap, error) {
	rm := s.roadmapFrom(in, s.ids.New())
	if err := rm.Validate(); err != nil {
		return domain.Roadmap{}, Translate(err)
	}
	if err := validateStages(rm.Stages); err != nil {
		return domain.Roadmap{}, Translate(err)
	}
	var out domain.Roadmap
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.adminRoadmaps.Create(ctx, tx, rm)
		return err
	})
	return out, Translate(err)
}

// UpdateRoadmap replaces the stages and topics of a working copy. A published
// roadmap that is edited goes back to draft; its snapshot stays as it is.
func (s *Service) UpdateRoadmap(ctx context.Context, id uuid.UUID, in RoadmapInput, expectedVersion int) (domain.Roadmap, error) {
	if expectedVersion < 1 {
		return domain.Roadmap{}, apperr.BadRequest("If-Match must be the ETag from the last read")
	}
	rm := s.roadmapFrom(in, id)
	if err := rm.Validate(); err != nil {
		return domain.Roadmap{}, Translate(err)
	}
	if err := validateStages(rm.Stages); err != nil {
		return domain.Roadmap{}, Translate(err)
	}
	var out domain.Roadmap
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.adminRoadmaps.Replace(ctx, tx, rm, expectedVersion)
		return err
	})
	return out, Translate(err)
}

// SubmitReview moves a draft to review and records the reviewing mentor. The
// reviewer must be a mentor with a published mentor profile; the identity
// module answers that through the ReviewerDirectory port.
func (s *Service) SubmitReview(ctx context.Context, id, reviewer uuid.UUID) (domain.Roadmap, error) {
	if s.reviewers == nil {
		return domain.Roadmap{}, apperr.Wrap(apperr.KindInternal, "internal_error", "catalog: reviewer directory is not wired", nil)
	}
	ok, err := s.reviewers.HasPublishedMentorProfile(ctx, reviewer)
	if err != nil {
		return domain.Roadmap{}, Translate(err)
	}
	if !ok {
		return domain.Roadmap{}, apperr.Wrap(apperr.KindValidation, "reviewer_invalid",
			"the reviewer is not a mentor with a published mentor profile", nil)
	}

	var out domain.Roadmap
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rm, err := s.adminRoadmaps.Get(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := rm.Submit(reviewer, s.clock.Now()); err != nil {
			return err
		}
		out, err = s.adminRoadmaps.Submit(ctx, tx, id, rm.Version, reviewer)
		return err
	})
	if err != nil {
		return domain.Roadmap{}, Translate(err)
	}
	return out, nil
}

// PublishRoadmap enforces the publish preconditions, writes the immutable
// snapshot and emits roadmap.published in the same transaction.
func (s *Service) PublishRoadmap(ctx context.Context, id, publisher uuid.UUID) (domain.Roadmap, error) {
	now := s.clock.Now()
	var out domain.Roadmap
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rm, err := s.adminRoadmaps.Get(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := rm.Publish(now); err != nil {
			return err
		}
		out, err = s.adminRoadmaps.Publish(ctx, tx, id, rm.Version, publisher, now)
		if err != nil {
			return err
		}
		return s.appendPublished(ctx, tx, out, now)
	})
	if err != nil {
		return domain.Roadmap{}, Translate(err)
	}
	s.invalidateRoadmap(id)
	return out, nil
}

// appendPublished writes the roadmap.published event.
func (s *Service) appendPublished(ctx context.Context, tx db.Tx, rm domain.Roadmap, now time.Time) error {
	if s.events == nil {
		return nil
	}
	data, err := json.Marshal(map[string]any{
		"roadmapId":       rm.ID,
		"trackId":         rm.TrackID,
		"slug":            rm.Slug,
		"version":         rm.CurrentVersion,
		"reviewExpiresAt": rm.ReviewExpiresAt,
	})
	if err != nil {
		return Translate(apperr.Wrap(apperr.KindInternal, "internal_error", "encode roadmap.published", err))
	}
	return s.events.Append(ctx, tx, Event{
		ID:          s.ids.New(),
		Type:        "roadmap.published",
		Version:     1,
		OccurredAt:  now,
		Aggregate:   "roadmap",
		AggregateID: rm.ID,
		AggVersion:  rm.CurrentVersion,
		Data:        data,
	})
}

// ListRubrics returns one page of rubric versions, newest first.
func (s *Service) ListRubrics(ctx context.Context, status *domain.RubricStatus, q PageQuery) (Page[domain.Rubric], error) {
	if status != nil && !status.Valid() {
		return Page[domain.Rubric]{}, Translate(domain.ErrStatusInvalid)
	}
	after, err := decodeAdminCursor(q.Cursor)
	if err != nil {
		return Page[domain.Rubric]{}, err
	}
	limit := httpx.NormalizeLimit(q.Limit)
	var rows []domain.Rubric
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		rows, err = s.rubrics.List(ctx, tx, status, cursorTime(after), cursorID(after), int32(limit+1)) //nolint:gosec // limit is bounded by NormalizeLimit
		return err
	})
	if err != nil {
		return Page[domain.Rubric]{}, Translate(err)
	}
	return adminPage(rows, limit, func(it domain.Rubric) adminCursor {
		return adminCursor{UpdatedAt: it.UpdatedAt, ID: it.ID}
	})
}

// GetRubric returns one rubric version.
func (s *Service) GetRubric(ctx context.Context, id uuid.UUID) (domain.Rubric, error) {
	var out domain.Rubric
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.rubrics.Get(ctx, tx, id)
		return err
	})
	return out, Translate(err)
}

// CreateRubric writes a new draft rubric as the next version of its slug.
func (s *Service) CreateRubric(ctx context.Context, in RubricInput) (domain.Rubric, error) {
	rubric := domain.Rubric{
		ID:       s.ids.New(),
		Slug:     domain.NormalizeSlug(in.Slug),
		Title:    in.Title,
		Criteria: in.Criteria,
		Status:   domain.RubricDraft,
	}
	if err := rubric.Validate(); err != nil {
		return domain.Rubric{}, Translate(err)
	}
	var out domain.Rubric
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.rubricWriter.Create(ctx, tx, rubric)
		return err
	})
	return out, Translate(err)
}

// UpdateRubric replaces a draft rubric. A published rubric never changes.
func (s *Service) UpdateRubric(ctx context.Context, id uuid.UUID, in RubricInput, expectedUpdatedAt time.Time) (domain.Rubric, error) {
	if expectedUpdatedAt.IsZero() {
		return domain.Rubric{}, apperr.BadRequest("If-Match must be the ETag from the last read")
	}
	rubric := domain.Rubric{
		ID:       id,
		Slug:     domain.NormalizeSlug(in.Slug),
		Title:    in.Title,
		Criteria: in.Criteria,
		Status:   domain.RubricDraft,
	}
	if err := rubric.Validate(); err != nil {
		return domain.Rubric{}, Translate(err)
	}
	var out domain.Rubric
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.rubricWriter.Update(ctx, tx, rubric, expectedUpdatedAt)
		return err
	})
	return out, Translate(err)
}

// PublishRubric enforces the publish preconditions and publishes a draft.
func (s *Service) PublishRubric(ctx context.Context, id uuid.UUID) (domain.Rubric, error) {
	now := s.clock.Now()
	var out domain.Rubric
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rubric, err := s.rubrics.Get(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := rubric.Publish(now); err != nil {
			return err
		}
		out, err = s.rubricWriter.Publish(ctx, tx, id)
		return err
	})
	return out, Translate(err)
}

// ---- helpers ----

// roadmapFrom builds a domain roadmap from the input and fills the ids the
// client omitted.
func (s *Service) roadmapFrom(in RoadmapInput, id uuid.UUID) domain.Roadmap {
	rm := domain.Roadmap{
		ID:          id,
		TrackID:     in.TrackID,
		Slug:        domain.NormalizeSlug(in.Slug),
		Title:       in.Title,
		Summary:     in.Summary,
		AdvisorMeta: in.AdvisorMeta,
		Stages:      make([]domain.Stage, 0, len(in.Stages)),
	}
	for _, stage := range in.Stages {
		if stage.ID == uuid.Nil {
			stage.ID = s.ids.New()
		}
		stage.Topics = append([]domain.Topic(nil), stage.Topics...)
		for i := range stage.Topics {
			if stage.Topics[i].ID == uuid.Nil {
				stage.Topics[i].ID = s.ids.New()
			}
		}
		rm.Stages = append(rm.Stages, stage)
	}
	return rm
}

// validateStages checks the authored text and links of every stage and topic.
// Publish checks are stricter and run at publish time.
func validateStages(stages []domain.Stage) error {
	for _, stage := range stages {
		if err := stage.Title.Validate(domain.MaxTitleLength); err != nil {
			return err
		}
		for _, topic := range stage.Topics {
			if err := topic.Title.Validate(domain.MaxTitleLength); err != nil {
				return err
			}
			if !topic.Description.Empty() {
				if err := topic.Description.Validate(domain.MaxDescriptionLength); err != nil {
					return err
				}
			}
			if !topic.Outcome.Empty() {
				if err := topic.Outcome.Validate(domain.MaxOutcomeLength); err != nil {
					return err
				}
			}
			for _, resource := range topic.Resources {
				if err := resource.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// decodeAdminCursor reads the opaque cursor of an admin list. An empty cursor
// returns nil, which means the first page.
func decodeAdminCursor(raw string) (*adminCursor, error) {
	if raw == "" {
		return nil, nil
	}
	var key adminCursor
	if err := httpx.DecodeCursor(raw, &key); err != nil {
		return nil, err
	}
	return &key, nil
}

func cursorTime(c *adminCursor) *time.Time {
	if c == nil {
		return nil
	}
	return &c.UpdatedAt
}

func cursorID(c *adminCursor) *uuid.UUID {
	if c == nil {
		return nil
	}
	return &c.ID
}

// adminPage trims the extra row asked for one-more detection and sets the
// cursor of the last item of a full page.
func adminPage[T any](rows []T, limit int, keyOf func(T) adminCursor) (Page[T], error) {
	page := Page[T]{Items: rows}
	if len(rows) > limit {
		page.Items = rows[:limit]
		cursor, err := httpx.EncodeCursor(keyOf(page.Items[len(page.Items)-1]))
		if err != nil {
			return Page[T]{}, Translate(err)
		}
		page.NextCursor = &cursor
	}
	return page, nil
}
