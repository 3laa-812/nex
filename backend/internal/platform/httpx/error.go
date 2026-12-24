package httpx

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// WriteError maps err to a problem response. Unknown errors become 500
// internal_error. The cause text is not written to the client or the log.
func WriteError(log *slog.Logger, w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		if log != nil {
			log.ErrorContext(r.Context(), "unclassified error", "type", fmt.Sprintf("%T", err))
		}
		WriteProblem(w, r, Problem{
			Status: http.StatusInternalServerError,
			Code:   "internal_error",
			Detail: http.StatusText(http.StatusInternalServerError),
		})
		return
	}
	WriteProblem(w, r, Problem{
		Status: statusOf(ae),
		Code:   ae.Code,
		Detail: ae.Message,
		Errors: fieldErrors(ae.Fields),
	})
}

func statusOf(e *apperr.Error) int {
	if e.Code == "payload_too_large" {
		return http.StatusRequestEntityTooLarge
	}
	switch e.Kind {
	case apperr.KindValidation:
		return http.StatusBadRequest
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	case apperr.KindPreconditionFailed:
		return http.StatusPreconditionFailed
	case apperr.KindGone:
		return http.StatusGone
	case apperr.KindRateLimited:
		return http.StatusTooManyRequests
	case apperr.KindUnavailable:
		return http.StatusServiceUnavailable
	case apperr.KindNotImplemented:
		return http.StatusNotImplemented
	default:
		return http.StatusInternalServerError
	}
}

func fieldErrors(fields map[string]string) []FieldError {
	if len(fields) == 0 {
		return nil
	}
	out := make([]FieldError, 0, len(fields))
	for field, msg := range fields {
		out = append(out, FieldError{Field: field, Code: "invalid", Message: msg})
	}
	return out
}
