package app

import (
	"errors"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// Translate maps verify domain errors to transport errors.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	switch {
	case errors.Is(err, domain.ErrWeeklyCapInvalid):
		return apperr.Validation(map[string]string{"weeklyCap": "must be between 0 and 50"})
	case errors.Is(err, domain.ErrAssignmentExists):
		return apperr.Conflict("already_assigned", "This submission already has an active reviewer.")
	case errors.Is(err, domain.ErrSubmissionNotReady):
		return apperr.Conflict("invalid_state", "The submission is not waiting for review.")
	case errors.Is(err, domain.ErrSubmissionNotFound):
		return apperr.NotFound("the submission does not exist")
	case errors.Is(err, domain.ErrRubricNotFound):
		return apperr.NotFound("the rubric does not exist")
	case errors.Is(err, domain.ErrRubricMismatch):
		return apperr.Validation(map[string]string{"rubricId": "must match the mission rubric"})
	case errors.Is(err, domain.ErrRubricNotPublished):
		return apperr.Conflict("rubric_not_published", "The mission rubric is not published.")
	case errors.Is(err, domain.ErrInvalidScores):
		return apperr.Validation(map[string]string{"scores": "score every rubric criterion once from 0 to 3"})
	case errors.Is(err, domain.ErrVerdictInvalid):
		return apperr.Validation(map[string]string{"verdict": "must be verified or needs_revision"})
	case errors.Is(err, domain.ErrVerdictMismatch):
		return apperr.Validation(map[string]string{"verdict": "must match the computed verdict"})
	case errors.Is(err, domain.ErrFeedbackRequired):
		return apperr.Validation(map[string]string{"feedback": "is required for needs_revision"})
	case errors.Is(err, domain.ErrFeedbackTooLong):
		return apperr.Validation(map[string]string{"feedback": "must be at most 4000 characters"})
	case errors.Is(err, domain.ErrNotAssigned):
		return apperr.Wrap(apperr.KindForbidden, "forbidden", "You are not assigned to this submission.", err)
	case errors.Is(err, domain.ErrAlreadyReviewed):
		return apperr.Conflict("already_reviewed", "You already reviewed this submission.")
	case errors.Is(err, domain.ErrInvalidReviewState):
		return apperr.Conflict("invalid_state", "The submission is not waiting for review.")
	case errors.Is(err, domain.ErrAssignmentNotFound):
		return apperr.NotFound("the assignment does not exist")
	case errors.Is(err, domain.ErrAssignmentStateInvalid):
		return apperr.Validation(map[string]string{"state": "must be assigned, completed, expired or declined"})
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "verify request failed", err)
	}
}
