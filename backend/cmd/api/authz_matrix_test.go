package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

func openAPIPublicPaths(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	public := map[string]bool{}
	var current string
	inPaths := false
	for _, line := range strings.Split(string(data), "\n") {
		if line == "paths:" {
			inPaths = true
			continue
		}
		if line == "components:" {
			inPaths = false
			continue
		}
		if !inPaths {
			continue
		}
		if strings.HasPrefix(line, "  /") {
			current = strings.TrimSuffix(strings.TrimSpace(line), ":")
			continue
		}
		if strings.Contains(line, "security: []") && current != "" {
			public[current] = true
		}
	}
	return public
}

func concretePath(p string) string {
	// Replace path params with a single segment for runtime checks.
	for strings.Contains(p, "{") {
		start := strings.Index(p, "{")
		end := strings.Index(p, "}")
		if end < start {
			break
		}
		p = p[:start] + "x" + p[end+1:]
	}
	return p
}

func TestPublicPathMatchesOpenAPI(t *testing.T) {
	public := openAPIPublicPaths(t)
	for path, isOpen := range public {
		cp := concretePath(path)
		if got := isPublicPath(cp); got != isOpen {
			t.Errorf("path %s (concrete %s): isPublicPath=%v, openapi public=%v", path, cp, got, isOpen)
		}
	}
	// Protected admin paths must never be public.
	for _, p := range []string{"/v1/admin/users", "/v1/admin/flags"} {
		if isPublicPath(p) {
			t.Errorf("admin path marked public: %s", p)
		}
	}
}

func TestRequireRolesReturns401WhenUnauthenticated(t *testing.T) {
	mw := auth.RequireRoles("admin")
	rr := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/admin/x", nil)
	mw(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		t.Fatal("handler should not run")
	})).ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rr.Code)
	}
}
