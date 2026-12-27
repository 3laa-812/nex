package idempotency

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// maxBodyBytes caps what the middleware buffers to hash and replay.
const maxBodyBytes = 1 << 20

// Middleware enforces Idempotency-Key on the routes it wraps. Mount it after
// the auth middleware, so the principal is present.
//
// Behaviour (backend design §6):
//   - missing or malformed key: 400
//   - same key, different body: 422 idempotency_key_reuse
//   - same key, completed: replay the stored status and body
//   - same key, still running: 409 request_in_progress with Retry-After
//   - same key, lock expired: take over and run once
func Middleware(store *Store, log *slog.Logger) func(http.Handler) http.Handler {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
			if key == "" {
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusBadRequest,
					Code:   "idempotency_key_required",
					Detail: "This route needs an Idempotency-Key header.",
				})
				return
			}
			if _, err := uuid.Parse(key); err != nil {
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusBadRequest,
					Code:   "idempotency_key_invalid",
					Detail: "Idempotency-Key must be a UUID.",
				})
				return
			}

			principal, ok := auth.PrincipalFrom(r.Context())
			if !ok {
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusUnauthorized,
					Code:   "unauthenticated",
					Detail: "Sign in first.",
				})
				return
			}

			body, err := readBody(r)
			if err != nil {
				httpx.WriteError(log, w, r, err)
				return
			}

			route := routePattern(r)
			hash := requestHash(r.Method, route, principal.UserID, body)

			decision, err := store.Reserve(r.Context(), principal.UserID, key, route, hash)
			if err != nil {
				httpx.WriteError(log, w, r, err)
				return
			}

			switch decision.Kind {
			case KindReuse:
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusUnprocessableEntity,
					Code:   "idempotency_key_reuse",
					Detail: "This Idempotency-Key was used with a different request.",
				})
				return
			case KindInProgress:
				w.Header().Set("Retry-After", strconv.Itoa(int(decision.RetryAfter.Seconds())+1))
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusConflict,
					Code:   "request_in_progress",
					Detail: "The first attempt is still running. Retry later.",
				})
				return
			case KindReplay:
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Idempotent-Replayed", "true")
				w.WriteHeader(decision.Status)
				if len(decision.Body) > 0 {
					_, _ = w.Write(decision.Body)
				}
				return
			}

			// KindProceed: attach the key so critical handlers can commit it inside
			// their own DB transaction (D-18), then run the handler.
			idemKey := &Key{
				UserID:      principal.UserID,
				Key:         key,
				Route:       route,
				RequestHash: hash,
			}
			r = r.WithContext(WithKey(r.Context(), idemKey))

			buf := &buffered{header: make(http.Header)}
			next.ServeHTTP(buf, r)

			status := buf.statusCode()
			if !idemKey.Committed() {
				if status >= http.StatusInternalServerError {
					// Nothing worth replaying: let the client retry immediately.
					if err := store.Release(r.Context(), principal.UserID, key); err != nil {
						log.ErrorContext(r.Context(), "idempotency: release failed", "err", err)
					}
				} else if err := store.Complete(r.Context(), principal.UserID, key, status, buf.body.Bytes()); err != nil {
					log.ErrorContext(r.Context(), "idempotency: complete failed", "err", err)
				}
			}
			buf.flushTo(w)
		})
	}
}

func readBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	defer func() { _ = r.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBodyBytes+1))
	if err != nil {
		return nil, apperr.BadRequest("malformed body")
	}
	if len(body) > maxBodyBytes {
		return nil, apperr.Wrap(apperr.KindValidation, "payload_too_large", "request body is too large", nil)
	}
	// The handler needs the body too.
	r.Body = io.NopCloser(bytes.NewReader(body))
	return body, nil
}

func routePattern(r *http.Request) string {
	if rc := chi.RouteContext(r.Context()); rc != nil {
		if p := rc.RoutePattern(); p != "" {
			return p
		}
	}
	return r.URL.Path
}

// requestHash covers the method, the route, the user and the body. A retry of
// the same request hashes the same; a different payload does not.
func requestHash(method, route string, userID uuid.UUID, body []byte) []byte {
	h := sha256.New()
	h.Write([]byte(method))
	h.Write([]byte{0})
	h.Write([]byte(route))
	h.Write([]byte{0})
	h.Write([]byte(userID.String()))
	h.Write([]byte{0})
	h.Write(body)
	return h.Sum(nil)
}

// HashHex is the log-safe form of a request hash.
func HashHex(hash []byte) string { return hex.EncodeToString(hash) }

// buffered keeps a handler's response so it can be stored and sent after.
type buffered struct {
	header http.Header
	body   bytes.Buffer
	status int
}

func (b *buffered) Header() http.Header { return b.header }

func (b *buffered) WriteHeader(status int) {
	if b.status == 0 {
		b.status = status
	}
}

func (b *buffered) Write(p []byte) (int, error) {
	if b.status == 0 {
		b.status = http.StatusOK
	}
	return b.body.Write(p)
}

func (b *buffered) statusCode() int {
	if b.status == 0 {
		return http.StatusOK
	}
	return b.status
}

func (b *buffered) flushTo(w http.ResponseWriter) {
	dst := w.Header()
	for k, values := range b.header {
		dst[k] = values
	}
	w.WriteHeader(b.statusCode())
	if b.body.Len() > 0 {
		_, _ = w.Write(b.body.Bytes())
	}
}
