package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	apidoc "github.com/3laa-812/nex/backend/api"
	platformapi "github.com/3laa-812/nex/backend/internal/platform/api"
)

// TestDocsArePublicAndServeEmbeddedSpec checks that the Swagger UI page and the
// embedded OpenAPI spec need no token, and that /docs/openapi.yaml returns the
// spec compiled into the binary.
func TestDocsArePublicAndServeEmbeddedSpec(t *testing.T) {
	for _, p := range []string{"/docs", "/docs/", "/docs/openapi.yaml"} {
		if !isPublicPath(p) {
			t.Errorf("isPublicPath(%q) = false, want true", p)
		}
	}

	// Mirror the auth gate: a path that is not public gets 401.
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if !isPublicPath(req.URL.Path) {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, req)
		})
	})
	platformapi.MountDocs(r)

	for _, p := range []string{"/docs", "/docs/"} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, p, nil)
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d body = %s", p, rec.Code, rec.Body.String())
		}
		body := rec.Body.String()
		if !strings.Contains(body, "swagger-ui-dist@5.36.0/") {
			t.Errorf("GET %s does not load pinned Swagger UI assets: %s", p, body)
		}
		if strings.Contains(body, "swagger-ui-dist@5/") {
			t.Errorf("GET %s loads an unpinned Swagger UI asset", p)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("GET %s has no Content-Security-Policy header", p)
		}
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/docs/openapi.yaml", nil)
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /docs/openapi.yaml status = %d body = %s", rec.Code, rec.Body.String())
	}
	if got, want := rec.Body.Bytes(), apidoc.OpenAPISpec; string(got) != string(want) {
		t.Fatalf("GET /docs/openapi.yaml did not return the embedded spec (got %d bytes, want %d)", len(got), len(want))
	}
	if !strings.Contains(rec.Body.String(), "openapi:") {
		t.Fatal("embedded spec does not look like an OpenAPI document")
	}
}
