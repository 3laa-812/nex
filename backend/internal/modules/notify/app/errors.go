package app

import (
	"errors"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// Translate maps notify domain errors to API errors.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return apperr.NotFound("not found")
	case errors.Is(err, domain.ErrSyncExpired):
		return apperr.Wrap(apperr.KindGone, "sync_expired", "sync cursor is older than the retention window; reload a snapshot", nil)
	case errors.Is(err, domain.ErrVersionGap):
		return apperr.Conflict("version_conflict", "base version does not match")
	case errors.Is(err, domain.ErrInvalidInput):
		return apperr.BadRequest(err.Error())
	default:
		return err
	}
}
