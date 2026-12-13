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
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "sim request failed", err)
	}
}
