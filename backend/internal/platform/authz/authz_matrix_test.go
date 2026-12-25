//go:build !integration

package authz

import (
	"os"
	"sort"
	"strings"
	"testing"
)

func TestOpenAPIPublicSurface(t *testing.T) {
	data, err := os.ReadFile("../../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	public := map[string]struct{}{}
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
			public[current] = struct{}{}
		}
	}
	// Known public endpoints. Update this list intentionally when the
	// public surface changes.
	allowed := []string{
		"/healthz",
		"/readyz",
		"/v1/ping",
		"/.well-known/jwks.json",
		"/v1/auth/exchange",
		"/v1/auth/refresh",
		"/v1/auth/email/register",
		"/v1/auth/email/verify",
		"/v1/auth/email/login",
		"/v1/auth/email/resend",
		"/v1/auth/password/forgot",
		"/v1/auth/password/reset",
		"/v1/auth/account/restore",
		"/v1/job-roles",
		"/v1/profiles/{handle}",
		"/v1/roadmaps",
		"/v1/roadmaps/{id}",
		"/v1/search/mentors",
		"/v1/search/roadmaps",
		"/v1/search/rooms",
		"/v1/skills",
		"/v1/tracks",
	}
	allowSet := map[string]struct{}{}
	for _, p := range allowed {
		allowSet[p] = struct{}{}
	}
	for p := range public {
		if _, ok := allowSet[p]; !ok {
			t.Errorf("unexpected public endpoint: %s", p)
		}
		if strings.Contains(p, "/admin/") {
			t.Errorf("admin endpoint must not be public: %s", p)
		}
	}
	for p := range allowSet {
		if _, ok := public[p]; !ok {
			t.Errorf("expected public endpoint missing: %s", p)
		}
	}
	// Deterministic failure output.
	var got []string
	for p := range public {
		got = append(got, p)
	}
	sort.Strings(got)
	t.Logf("public endpoints: %v", got)
}
