// Package app provides admin support.
package app

import (
	"errors"

	"github.com/3laa-812/nex/backend/internal/modules/admin/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// Translate is part of the admin module.
func Translate(err error) error {
	switch {
	case errors.Is(err, domain.ErrReportNotFound):
		return apperr.Wrap(apperr.KindNotFound, "report_not_found", "report not found", err)
	case errors.Is(err, domain.ErrFlagNotFound):
		return apperr.Wrap(apperr.KindNotFound, "flag_not_found", "flag not found", err)
	default:
		return err
	}
}
