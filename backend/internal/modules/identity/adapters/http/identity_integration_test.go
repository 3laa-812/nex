//go:build integration

package http

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/api"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type testProvider struct{}

func (testProvider) Verify(_ context.Context, proof string) (identityapp.VerifiedIdentity, error) {
	parts := strings.SplitN(proof, ":", 3)
	email, name := "", ""
	if len(parts) > 1 {
		email = parts[1]
	}
	if len(parts) > 2 {
		name = parts[2]
	}
	return identityapp.VerifiedIdentity{
		Provider:      domain.ProviderEmail,
		Subject:       proof,
		Email:         email,
		EmailVerified: true,
		Name:          name,
	}, nil
}

// testTickets mints a fixed ticket, so the HTTP shape is tested without Redis.
type testTickets struct{}

func (testTickets) Issue(_ context.Context, _ uuid.UUID) (string, time.Time, error) {
	return "test-ticket", time.Now().UTC().Add(time.Minute), nil
}

func newTestServer(t *testing.T) (*httptest.Server, *identityapp.Service) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	txRunner := db.NewRunner(pool)
	store := identitypg.New()
	pub, priv, err := auth.GenerateKey()
	require.NoError(t, err)
	signer, err := auth.NewSigner(auth.SignerConfig{
		PrivateKey: priv,
		KID:        "test",
		Issuer:     "nex",
		Audience:   "nex-app",
		TTL:        15 * time.Minute,
	}, clock.System{}, ids.V7{})
	require.NoError(t, err)
	verifier, err := auth.NewVerifier(auth.VerifierConfig{
		PublicKeys: map[string]ed25519.PublicKey{"test": pub},
		Issuer:     "nex",
		Audience:   "nex-app",
	})
	require.NoError(t, err)

	svc, err := identityapp.New(identityapp.Deps{
		Tx:        txRunner,
		Users:     store.Users,
		Roles:     store.Roles,
		Tokens:    store.Tokens,
		Profiles:  store.Profiles,
		Apps:      store.Applications,
		Events:    identitypg.NewEventAppender(),
		Signer:    signer,
		Provider:  testProvider{},
		Audit:     identitypg.NewAuditor(),
		WSTickets: testTickets{},
		Clock:     clock.System{},
		IDs:       ids.V7{},
	})
	require.NoError(t, err)

	handler := New(nil, svc)
	srv := api.NewServer(nil, nil, nil, nil)
	srv.SetIdentity(handler)

	r := chi.NewRouter()
	authMW := auth.Middleware(verifier)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/auth/exchange" || r.URL.Path == "/v1/auth/refresh" {
				next.ServeHTTP(w, r)
				return
			}
			authMW(next).ServeHTTP(w, r)
		})
	})
	srv.Mount(r)
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts, svc
}

func doJSON(t *testing.T, client *http.Client, method, url string, body any, token string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req, err := http.NewRequest(method, url, &buf)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp, b
}

func TestIdentityExchangeRefreshLogout(t *testing.T) {
	ts, _ := newTestServer(t)
	client := ts.Client()

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:alice@example.com:Alice",
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	var tp struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))
	require.NotEmpty(t, tp.AccessToken)
	require.NotEmpty(t, tp.RefreshToken)

	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/me", nil, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	require.Contains(t, string(body), "alice@example.com")

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/refresh", map[string]string{
		"refreshToken": tp.RefreshToken,
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	var tp2 struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp2))
	require.NotEmpty(t, tp2.AccessToken)
	require.NotEqual(t, tp.RefreshToken, tp2.RefreshToken)

	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/logout", map[string]string{
		"refreshToken": tp2.RefreshToken,
	}, tp2.AccessToken, nil)
	require.Equal(t, 204, resp.StatusCode)
}

func TestIdentityProfileETag(t *testing.T) {
	ts, _ := newTestServer(t)
	client := ts.Client()

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:bob@example.com:Bob",
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))

	resp, _ = doJSON(t, client, "GET", ts.URL+"/v1/me/student-profile", nil, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	etag := resp.Header.Get("ETag")
	require.NotEmpty(t, etag)

	reqBody := map[string]any{
		"university": "Cairo University",
		"studyYear":  2,
		"goal":       "job",
	}
	r2, _ := doJSON(t, client, "PUT", ts.URL+"/v1/me/student-profile", reqBody, tp.AccessToken, map[string]string{"If-Match": etag})
	require.Equal(t, 200, r2.StatusCode)
	require.NotEmpty(t, r2.Header.Get("ETag"))

	r3, _ := doJSON(t, client, "PUT", ts.URL+"/v1/me/student-profile", reqBody, tp.AccessToken, map[string]string{"If-Match": etag})
	require.Equal(t, 412, r3.StatusCode)
}

func TestIdentityBootstrapAndHandle(t *testing.T) {
	ts, _ := newTestServer(t)
	client := ts.Client()

	_, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:carol@example.com:Carol",
	}, "", nil)
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))

	resp, body := doJSON(t, client, "GET", ts.URL+"/v1/me/bootstrap", nil, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	var boot struct {
		User           map[string]any `json:"user"`
		OnboardingDone bool           `json:"onboardingDone"`
		UnreadCount    int            `json:"unreadCount"`
		SyncCursor     int64          `json:"syncCursor"`
	}
	require.NoError(t, json.Unmarshal(body, &boot))
	require.False(t, boot.OnboardingDone, "a new student still owes onboarding")
	require.NotNil(t, boot.User["flags"])

	resp, body = doJSON(t, client, "PATCH", ts.URL+"/v1/me", map[string]any{
		"displayName": "Carol B",
		"handle":      "carol-b",
	}, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	require.Contains(t, string(body), "carol-b")

	// The 30-day window: a second change inside it is refused.
	resp, body = doJSON(t, client, "PATCH", ts.URL+"/v1/me", map[string]any{
		"handle": "carol-c",
	}, tp.AccessToken, nil)
	require.Equal(t, 409, resp.StatusCode)
	require.Contains(t, string(body), "handle_locked")

	// Finishing onboarding flips the bootstrap flag.
	resp, _ = doJSON(t, client, "PUT", ts.URL+"/v1/me/student-profile", map[string]any{
		"university":     "Cairo University",
		"studyYear":      3,
		"goal":           "job",
		"onboardingDone": true,
	}, tp.AccessToken, map[string]string{"If-Match": `"0"`})
	require.Equal(t, 200, resp.StatusCode)

	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/me/bootstrap", nil, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &boot))
	require.True(t, boot.OnboardingDone)
}

func TestIdentityWsTicket(t *testing.T) {
	ts, _ := newTestServer(t)
	client := ts.Client()

	_, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:dave@example.com:Dave",
	}, "", nil)
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/ws/ticket", nil, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	var ticket struct {
		Ticket    string `json:"ticket"`
		ExpiresAt string `json:"expiresAt"`
	}
	require.NoError(t, json.Unmarshal(body, &ticket))
	require.Equal(t, "test-ticket", ticket.Ticket)
	require.NotEmpty(t, ticket.ExpiresAt)

	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/ws/ticket", nil, "", nil)
	require.Equal(t, 401, resp.StatusCode)
}

func TestIdentityMentorApplicationCursor(t *testing.T) {
	ts, _ := newTestServer(t)
	client := ts.Client()

	for i := 0; i < 2; i++ {
		email := fmt.Sprintf("mentor%d@example.com", i)
		resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
			"idToken": "email:" + email + ":Mentor",
		}, "", nil)
		require.Equal(t, 200, resp.StatusCode)
		var tp struct {
			AccessToken string `json:"accessToken"`
		}
		require.NoError(t, json.Unmarshal(body, &tp))

		_, _ = doJSON(t, client, "POST", ts.URL+"/v1/mentor-applications", map[string]any{
			"kind":            "career",
			"headline":        "Experienced mentor",
			"level":           "senior",
			"yearsExperience": 5,
		}, tp.AccessToken, map[string]string{"Idempotency-Key": uuid.New().String()})
	}

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:admin@example.com:Admin",
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))

	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/admin/mentor-applications?limit=1", nil, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	var page1 struct {
		Items      []map[string]any `json:"items"`
		NextCursor *string          `json:"nextCursor"`
	}
	require.NoError(t, json.Unmarshal(body, &page1))
	require.Len(t, page1.Items, 1)
	require.NotNil(t, page1.NextCursor)

	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/admin/mentor-applications?limit=1&cursor="+*page1.NextCursor, nil, tp.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	var page2 struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &page2))
	require.Len(t, page2.Items, 1)
	require.NotEqual(t, page1.Items[0]["id"], page2.Items[0]["id"])
}
