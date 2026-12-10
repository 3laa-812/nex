package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Middleware authenticates the Bearer token and stores the principal in the
// request context. It answers 401 with a stable code when the token is
// missing, expired or invalid.
func Middleware(v TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := bearerToken(r)
			if !ok {
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusUnauthorized,
					Code:   "unauthenticated",
					Detail: "Sign in first.",
				})
				return
			}
			p, err := v.Verify(raw)
			if err != nil {
				code := "token_invalid"
				if isExpired(err) {
					code = "token_expired"
				}
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusUnauthorized,
					Code:   code,
					Detail: "The access token is not valid.",
				})
				return
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
}

// RequireRoles allows the request only when the principal holds one of roles.
// Mount it after Middleware.
func RequireRoles(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := PrincipalFrom(r.Context())
			if !ok {
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusUnauthorized,
					Code:   "unauthenticated",
					Detail: "Sign in first.",
				})
				return
			}
			if !p.HasAny(roles...) {
				httpx.WriteProblem(w, r, httpx.Problem{
					Status: http.StatusForbidden,
					Code:   "role_required",
					Detail: "This action needs a different role.",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	const prefix = "bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(header[len(prefix):]), true
}

func isExpired(err error) bool { return errors.Is(err, ErrTokenExpired) }
