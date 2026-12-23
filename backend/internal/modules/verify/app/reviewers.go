package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// UpdateReviewerSettings validates and stores the caller's reviewer settings
// (PUT /v1/me/reviewer-settings). The new weekly cap also applies to the
// current week's capacity row without breaking assigned <= max_reviews.
func (s *Service) UpdateReviewerSettings(ctx context.Context, userID uuid.UUID, weeklyCap int, skillIDs []uuid.UUID) (domain.Reviewer, error) {
	if userID == uuid.Nil {
		return domain.Reviewer{}, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if s.tx == nil || s.store == nil {
		return domain.Reviewer{}, apperr.Wrap(apperr.KindInternal, "internal_error", "verify is not configured", nil)
	}
	if err := domain.ValidateSettings(weeklyCap); err != nil {
		return domain.Reviewer{}, apperr.Wrap(apperr.KindValidation, "validation_failed", err.Error(), err)
	}
	skills := domain.DeduplicateIDs(skillIDs)
	var out domain.Reviewer
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		reviewer, err := s.store.UpsertReviewerSettings(ctx, tx, domain.Reviewer{
			UserID:    userID,
			SkillIDs:  skills,
			WeeklyCap: weeklyCap,
			Active:    true,
			Kind:      domain.KindMentor,
		})
		if err != nil {
			return err
		}
		weekStart := domain.WeekStart(s.now())
		if err := s.store.UpsertCapacityForReviewer(ctx, tx, userID, weekStart, weeklyCap); err != nil {
			return err
		}
		out = reviewer
		return nil
	})
	if err != nil {
		return domain.Reviewer{}, Translate(err)
	}
	return out, nil
}

// RolloverCapacity creates the current week's capacity rows for every active
// reviewer from their weekly_cap. The scheduled job runs weekly; assignment
// also calls EnsureCapacityForWeek lazily, so a missed rollover cannot block
// assignment.
func (s *Service) RolloverCapacity(ctx context.Context) (int64, error) {
	if s.tx == nil || s.store == nil {
		return 0, apperr.Wrap(apperr.KindInternal, "internal_error", "verify is not configured", nil)
	}
	var rows int64
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		n, err := s.store.EnsureCapacityForWeek(ctx, tx, domain.WeekStart(s.now()))
		if err != nil {
			return err
		}
		rows = n
		return nil
	})
	if err != nil {
		return 0, Translate(err)
	}
	return rows, nil
}
