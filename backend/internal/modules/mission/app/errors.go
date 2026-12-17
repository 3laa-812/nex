package app

import (
	"errors"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// Translate maps domain errors to transport errors.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	switch {
	case errors.Is(err, domain.ErrNotFound), errors.Is(err, domain.ErrTeamNotFound):
		return apperr.NotFound("the resource does not exist")
	case errors.Is(err, domain.ErrSubmissionNotFound):
		return apperr.NotFound("the submission does not exist")
	case errors.Is(err, domain.ErrSubmissionForbidden):
		return apperr.Wrap(apperr.KindForbidden, "forbidden", "this submission belongs to another student", err)
	case errors.Is(err, domain.ErrKindInvalid), errors.Is(err, domain.ErrNotTeamMission):
		return apperr.BadRequest("invalid mission")
	case errors.Is(err, domain.ErrSummaryTooLong), errors.Is(err, domain.ErrRepoURLInvalid),
		errors.Is(err, domain.ErrCommitSHAInvalid), errors.Is(err, domain.ErrDeliverableMissing),
		errors.Is(err, domain.ErrMediaInvalid):
		return apperr.Wrap(apperr.KindValidation, "invalid_submission", "the submission does not meet the mission rules", err)
	case errors.Is(err, domain.ErrSubmissionTooLarge):
		return apperr.Wrap(apperr.KindValidation, "payload_too_large", "the submission files are over the 100 MB cap", err)
	case errors.Is(err, domain.ErrNotEnrolled):
		return apperr.Conflict("not_enrolled", "Enroll in the mission first.")
	case errors.Is(err, domain.ErrAttemptLimit), errors.Is(err, domain.ErrResubmitState):
		return apperr.Conflict("invalid_state", "The submission cannot be resubmitted.")
	case errors.Is(err, domain.ErrProcessLogClosed):
		return apperr.Conflict("log_closed", "The submission is verified; its process log is closed.")
	case errors.Is(err, domain.ErrProcessLogKindInvalid), errors.Is(err, domain.ErrProcessLogTextInvalid):
		return apperr.Wrap(apperr.KindValidation, "invalid_process_log", "the process log entry does not meet the rules", err)
	case errors.Is(err, domain.ErrTeamFull):
		return apperr.Conflict("team_full", "This team is full.")
	case errors.Is(err, domain.ErrRosterFrozen), errors.Is(err, domain.ErrNotTeamMember):
		return apperr.Conflict("invalid_state", "The team roster cannot change.")
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "mission request failed", err)
	}
}
