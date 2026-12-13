// Package app is the learning use cases.
package app

import (
	"errors"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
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
	case errors.Is(err, domain.ErrProgressNotFound), errors.Is(err, domain.ErrRoleNotFound):
		return apperr.NotFound("the resource does not exist")
	case errors.Is(err, domain.ErrVersionConflict):
		return apperr.Wrap(apperr.KindPreconditionFailed, "version_conflict", "the resource changed since the last read", nil)
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "learning request failed", err)
	}
}
