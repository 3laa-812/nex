package httpx

import (
	"net/http"
	"slices"
	"strings"
)

// CORS allows the listed origins only. In production the browser talks to the
// Next.js BFF on the same site, so this mainly serves local development and
// direct API clients (FE design: BFF via /api/*).
func CORS(allowed []string) func(http.Handler) http.Handler {
	allowHeaders := strings.Join([]string{
		"Authorization", "Content-Type", "Idempotency-Key", "If-Match", "X-Request-Id",
	}, ", ")
	expose := strings.Join([]string{"ETag", "Retry-After", "Idempotent-Replayed", "X-Request-Id"}, ", ")
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin != "" && slices.Contains(allowed, origin) {
				h := w.Header()
				h.Set("Access-Control-Allow-Origin", origin)
				h.Set("Access-Control-Allow-Credentials", "true")
				h.Set("Access-Control-Expose-Headers", expose)
				h.Add("Vary", "Origin")
				if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
					h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
					h.Set("Access-Control-Allow-Headers", allowHeaders)
					h.Set("Access-Control-Max-Age", "600")
					w.WriteHeader(http.StatusNoContent)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
