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
	case errors.Is(err, domain.ErrKindInvalid), errors.Is(err, domain.ErrNotTeamMission):
		return apperr.BadRequest("invalid mission")
	case errors.Is(err, domain.ErrTeamFull):
		return apperr.Conflict("team_full", "This team is full.")
	case errors.Is(err, domain.ErrRosterFrozen), errors.Is(err, domain.ErrNotTeamMember):
		return apperr.Conflict("invalid_state", "The team roster cannot change.")
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "mission request failed", err)
	}
}
