package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// MaxJSONBody is the largest JSON body DecodeJSON will read.
const MaxJSONBody = 1 << 20

// DecodeJSON reads a single JSON value from r into dst.
// Unknown fields are ignored. An empty, malformed, or oversized body is an apperr.
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return apperr.BadRequest("request body is required")
	}
	defer func() { _ = r.Body.Close() }()

	limited := io.LimitReader(r.Body, MaxJSONBody+1)
	raw, err := io.ReadAll(limited)
	if err != nil {
		return apperr.BadRequest("malformed json")
	}
	if len(raw) > MaxJSONBody {
		return apperr.Wrap(apperr.KindValidation, "payload_too_large", "request body is too large", nil)
	}
	if len(raw) == 0 {
		return apperr.BadRequest("request body is required")
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		var syntax *json.SyntaxError
		var typ *json.UnmarshalTypeError
		if errors.As(err, &syntax) || errors.As(err, &typ) {
			return apperr.BadRequest("malformed json")
		}
		return apperr.BadRequest("malformed json")
	}
	return nil
}
