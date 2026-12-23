// Package app is the sim use cases.
package app

import (
	"errors"

	"github.com/3laa-812/nex/backend/internal/modules/sim/domain"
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
	case errors.Is(err, domain.ErrSimulationNotFound), errors.Is(err, domain.ErrRunNotFound), errors.Is(err, domain.ErrStepNotFound):
		return apperr.NotFound("the resource does not exist")
	case errors.Is(err, domain.ErrRunNotActive), errors.Is(err, domain.ErrRunNotCompleted), errors.Is(err, domain.ErrTerminalNotReached):
		return apperr.Conflict("run_state_invalid", err.Error())
	case errors.Is(err, domain.ErrStepOutOfOrder), errors.Is(err, domain.ErrInvalidChoice), errors.Is(err, domain.ErrScriptInvalid):
		return apperr.BadRequest(err.Error())
	default:
		// Reflection validation errors and other request-shape failures.
		if isValidationError(err) {
			return apperr.BadRequest(err.Error())
		}
		return apperr.Wrap(apperr.KindInternal, "internal_error", "sim request failed", err)
	}
}

func isValidationError(err error) bool {
	switch err.Error() {
	case "runId is required", "enjoyed must be between 1 and 5", "stress must be between 1 and 5":
		return true
	}
	return false
}
