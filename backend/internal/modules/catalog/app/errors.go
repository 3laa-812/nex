package app

import (
	"errors"
	"strings"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// Translate maps domain errors to transport errors. Handlers never inspect
// domain sentinels.
func Translate(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	var blocked *domain.PublishBlockedError
	if errors.As(err, &blocked) {
		return apperr.Wrap(apperr.KindConflict, "publish_blocked", checkDetail(blocked.Checks), nil)
	}
	switch {
	case errors.Is(err, domain.ErrRoadmapNotFound), errors.Is(err, domain.ErrRubricNotFound):
		return apperr.NotFound("the resource does not exist")
	case errors.Is(err, domain.ErrSlugInvalid):
		return apperr.Wrap(apperr.KindValidation, "slug_invalid", "slug is invalid", nil)
	case errors.Is(err, domain.ErrTextMissing), errors.Is(err, domain.ErrTextTooLong):
		return apperr.Wrap(apperr.KindValidation, "text_invalid", err.Error(), nil)
	case errors.Is(err, domain.ErrTrackInvalid):
		return apperr.Wrap(apperr.KindValidation, "track_invalid", "unknown track", nil)
	case errors.Is(err, domain.ErrStatusInvalid):
		return apperr.Wrap(apperr.KindValidation, "status_invalid", "unknown status", nil)
	case errors.Is(err, domain.ErrResourceURLInvalid):
		return apperr.Wrap(apperr.KindValidation, "resource_url_invalid", err.Error(), nil)
	case errors.Is(err, domain.ErrRubricInvalid):
		return apperr.Wrap(apperr.KindValidation, "rubric_invalid", err.Error(), nil)
	case errors.Is(err, domain.ErrReviewerRequired):
		return apperr.Wrap(apperr.KindValidation, "reviewer_required", err.Error(), nil)
	case errors.Is(err, domain.ErrSlugTaken):
		return apperr.Conflict("slug_taken", "the slug is already in use")
	case errors.Is(err, domain.ErrVersionConflict):
		return apperr.Wrap(apperr.KindPreconditionFailed, "version_conflict", "the resource changed since the last read", nil)
	case errors.Is(err, domain.ErrInvalidState):
		return apperr.Conflict("invalid_state", "the resource is not in a state that allows this")
	case errors.Is(err, domain.ErrRubricImmutable):
		return apperr.Conflict("invalid_state", "a published rubric never changes")
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "catalog request failed", err)
	}
}

// checkDetail renders the failing publish checks as stable codes, so a client
// can switch on them; the messages follow after a colon.
func checkDetail(checks domain.Checks) string {
	codes := make([]string, 0, len(checks))
	messages := make([]string, 0, len(checks))
	for _, check := range checks {
		codes = append(codes, check.Code)
		messages = append(messages, check.Message)
	}
	out := strings.Join(codes, ",")
	if len(messages) > 0 {
		out += ": " + strings.Join(messages, "; ")
	}
	return out
}
