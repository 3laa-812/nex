// Package httpx holds HTTP plumbing shared by api and ws: RFC 9457 problem
// responses, middleware, JSON helpers and the server lifecycle.
package httpx

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

// FieldError is one entry in a problem's errors array.
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
}

// Problem is an application/problem+json body (RFC 9457). Code is the
// stable machine-readable error code the frontend translates; Detail is
// human text and is never parsed by clients.
type Problem struct {
	Type      string       `json:"type,omitempty"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Code      string       `json:"code"`
	Detail    string       `json:"detail,omitempty"`
	RequestID string       `json:"request_id,omitempty"`
	Errors    []FieldError `json:"errors,omitempty"`
}

// WriteProblem writes p with the right content type and the request id.
func WriteProblem(w http.ResponseWriter, r *http.Request, p Problem) {
	if p.RequestID == "" {
		p.RequestID = middleware.GetReqID(r.Context())
	}
	if p.Title == "" {
		p.Title = http.StatusText(p.Status)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// WriteJSON writes v as JSON. Private responses are no-store by default;
// public cacheable handlers set their own Cache-Control first.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	if w.Header().Get("Cache-Control") == "" {
		w.Header().Set("Cache-Control", "no-store")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Common problems. Module-specific codes (slot_taken, room_full,
// idempotency_key_reuse, ...) live with the module that raises them.
var (
	ProblemNotFound = Problem{Status: http.StatusNotFound, Code: "not_found"}
	ProblemInternal = Problem{Status: http.StatusInternalServerError, Code: "internal_error"}
)
