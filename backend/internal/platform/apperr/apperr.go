// Package apperr classifies errors for the HTTP mapper.
// Domain packages keep their own sentinels. Adapters translate driver errors
// into these kinds so handlers never inspect Postgres codes.
package apperr

// Kind is the transport class of an error. httpx maps each kind to a status.
type Kind int

// Kind values map to HTTP status classes in httpx.WriteError.
const (
	KindInternal Kind = iota
	KindValidation
	KindUnauthorized
	KindForbidden
	KindNotFound
	KindConflict
	KindPreconditionFailed
	KindRateLimited
	KindUnavailable
	KindNotImplemented
	KindGone
)

// Error is a safe, classified failure. Message may be shown to clients.
// Err is the cause and must not be written to the response.
type Error struct {
	Kind    Kind
	Code    string
	Message string
	Fields  map[string]string
	Err     error
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return e.Code + ": " + e.Message
}

// Unwrap returns the cause.
func (e *Error) Unwrap() error { return e.Err }

// Wrap builds an error of the given kind. cause may be nil.
func Wrap(kind Kind, code, msg string, cause error) *Error {
	return &Error{Kind: kind, Code: code, Message: msg, Err: cause}
}

// Validation is a 400 validation_failed error. fields maps a field name to a safe message.
func Validation(fields map[string]string) *Error {
	return &Error{Kind: KindValidation, Code: "validation_failed", Message: "Invalid request", Fields: fields}
}

// BadRequest is a malformed request that is not a field map.
func BadRequest(msg string) *Error {
	return Wrap(KindValidation, "bad_request", msg, nil)
}

// Conflict is a 409 with a stable code such as slot_taken.
func Conflict(code, msg string) *Error {
	return Wrap(KindConflict, code, msg, nil)
}

// NotFound is a 404.
func NotFound(msg string) *Error {
	return Wrap(KindNotFound, "not_found", msg, nil)
}

// NotImplemented is a 501. Use it for contract routes whose use case is later.
func NotImplemented(msg string) *Error {
	return Wrap(KindNotImplemented, "not_implemented", msg, nil)
}
