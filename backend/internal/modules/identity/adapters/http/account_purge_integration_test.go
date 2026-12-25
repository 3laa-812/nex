//go:build integration

package http

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/platform/api"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
	"net/http/httptest"
)

func newPurgeTestServer(t *testing.T) (*httptest.Server, *identityapp.Service, *pgxpool.Pool) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	txRunner := db.NewRunner(pool)
	store := identitypg.New()
	mailer := &testMailer{}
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
		Tx:          txRunner,
		Users:       store.Users,
		Roles:       store.Roles,
		Tokens:      store.Tokens,
		Profiles:    store.Profiles,
		Apps:        store.Applications,
		Credentials: store.Credentials,
		Mailer:      mailer,
		Events:      identitypg.NewEventAppender(),
		Signer:      signer,
		Provider:    testProvider{},
		Audit:       identitypg.NewAuditor(),
		WSTickets:   testTickets{},
		Clock:       clock.System{},
		IDs:         ids.V7{},
		Config:      identityapp.Config{AppURL: "https://app.nex.test"},
	})
	require.NoError(t, err)
	svc.SetExportStore(store.Exports)

	handler := New(nil, svc)
	srv := api.NewServer(nil, nil, nil, nil)
	srv.SetIdentity(handler)

	r := chi.NewRouter()
	authMW := auth.Middleware(verifier)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isPublicTestPath(r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}
			authMW(next).ServeHTTP(w, r)
		})
	})
	srv.Mount(r)
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts, svc, pool
}

func TestAccountPurgeEndToEndIntegration(t *testing.T) {
	ts, svc, pool := newPurgeTestServer(t)
	client := ts.Client()

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:purge-me@example.com:Purge Me",
	}, "", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))

	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/me/deletion", nil, tp.AccessToken, nil)
	require.Equal(t, http.StatusAccepted, resp.StatusCode)

	// Remember the account id; purge anonymizes the email, so it cannot be
	// looked up by the original address afterwards.
	var userID uuid.UUID
	err := pool.QueryRow(context.Background(), "SELECT id FROM identity.users WHERE email = $1", "purge-me@example.com").Scan(&userID)
	require.NoError(t, err)

	// Move the account past the 30-day grace period.
	_, err = pool.Exec(context.Background(), "UPDATE identity.users SET deleted_at = now() - interval '31 days' WHERE email = $1", "purge-me@example.com")
	require.NoError(t, err)

	count, err := svc.PurgeDueAccounts(context.Background(), 10)
	require.NoError(t, err)
	require.GreaterOrEqual(t, count, 1)

	// The account is now purged in identity. The email is anonymized, so look
	// it up by id and check the purge marker instead of a status string.
	var purgedAt *time.Time
	err = pool.QueryRow(context.Background(), "SELECT deletion_purged_at FROM identity.users WHERE id = $1", userID).Scan(&purgedAt)
	require.NoError(t, err)
	require.NotNil(t, purgedAt)

	// PurgeDueAccounts emitted a user.purge outbox event for module consumers.
	var eventType string
	err = pool.QueryRow(context.Background(), "SELECT type FROM platform.outbox WHERE type = $1 ORDER BY id DESC LIMIT 1", "user.purge").Scan(&eventType)
	require.NoError(t, err)
	require.Equal(t, "user.purge", eventType)
}
