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
	"net/url"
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

type sentMail struct {
	to     string
	locale string
	link   string
}

// testMailer captures auth emails so the HTTP tests can read the token from the
// link instead of parsing it from storage.
type testMailer struct {
	verifications []sentMail
	resets        []sentMail
}

func (m *testMailer) SendVerification(_ context.Context, to, locale, link string) error {
	m.verifications = append(m.verifications, sentMail{to: to, locale: locale, link: link})
	return nil
}

func (m *testMailer) SendPasswordReset(_ context.Context, to, locale, link string) error {
	m.resets = append(m.resets, sentMail{to: to, locale: locale, link: link})
	return nil
}

func tokenFromLink(t *testing.T, link string) string {
	t.Helper()
	u, err := url.Parse(link)
	require.NoError(t, err)
	token := u.Query().Get("token")
	require.NotEmpty(t, token)
	return token
}

func isPublicTestPath(p string) bool {
	switch p {
	case "/v1/auth/exchange", "/v1/auth/refresh",
		"/v1/auth/email/register", "/v1/auth/email/verify", "/v1/auth/email/login",
		"/v1/auth/email/resend", "/v1/auth/password/forgot", "/v1/auth/password/reset",
		"/v1/auth/account/restore":
		return true
	default:
		return false
	}
}

func newTestServer(t *testing.T) (*httptest.Server, *identityapp.Service, *testMailer) {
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

	handler := New(nil, svc)
	svc.SetExportStore(store.Exports)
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
	return ts, svc, mailer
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
	ts, _, _ := newTestServer(t)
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
	ts, _, _ := newTestServer(t)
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
	ts, _, _ := newTestServer(t)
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
	ts, _, _ := newTestServer(t)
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
	ts, _, _ := newTestServer(t)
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

type tokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string   `json:"id"`
		Roles []string `json:"roles"`
	} `json:"user"`
}

func decodePair(t *testing.T, body []byte) tokenPair {
	t.Helper()
	var p tokenPair
	require.NoError(t, json.Unmarshal(body, &p))
	require.NotEmpty(t, p.AccessToken)
	require.NotEmpty(t, p.RefreshToken)
	return p
}

func TestIdentityEmailAuthFlow(t *testing.T) {
	ts, _, mailer := newTestServer(t)
	client := ts.Client()
	email := "email-flow@example.com"
	password := "Str0ngPass!"

	resp, _ := doJSON(t, client, "POST", ts.URL+"/v1/auth/email/register", map[string]any{
		"email": email, "password": password, "displayName": "Email Flow",
	}, "", nil)
	require.Equal(t, 202, resp.StatusCode)
	require.Len(t, mailer.verifications, 1)
	verifyMail := mailer.verifications[0]
	require.Equal(t, email, verifyMail.to)
	require.Equal(t, "ar", verifyMail.locale)
	verifyToken := tokenFromLink(t, verifyMail.link)

	// Unverified accounts cannot sign in.
	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/email/login", map[string]any{
		"email": email, "password": password,
	}, "", nil)
	require.Equal(t, 403, resp.StatusCode)
	require.Contains(t, string(body), "email_not_verified")

	// Verification signs the user in and the token is single use.
	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/verify", map[string]any{
		"token": verifyToken,
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	verified := decodePair(t, body)
	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/verify", map[string]any{
		"token": verifyToken,
	}, "", nil)
	require.Equal(t, 400, resp.StatusCode)
	require.Contains(t, string(body), "token_invalid")

	// Onboarding progress survives refresh and a new login.
	resp, _ = doJSON(t, client, "PUT", ts.URL+"/v1/me/student-profile", map[string]any{
		"university": "Cairo University", "studyYear": 2, "goal": "job", "onboardingDone": true,
	}, verified.AccessToken, map[string]string{"If-Match": `"0"`})
	require.Equal(t, 200, resp.StatusCode)

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/refresh", map[string]any{
		"refreshToken": verified.RefreshToken,
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	refreshed := decodePair(t, body)
	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/me/bootstrap", nil, refreshed.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	var boot struct {
		OnboardingDone bool `json:"onboardingDone"`
	}
	require.NoError(t, json.Unmarshal(body, &boot))
	require.True(t, boot.OnboardingDone)

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/login", map[string]any{
		"email": email, "password": password,
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	loggedIn := decodePair(t, body)
	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/me/bootstrap", nil, loggedIn.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	require.NoError(t, json.Unmarshal(body, &boot))
	require.True(t, boot.OnboardingDone)

	// Resend for an already verified account succeeds without sending mail.
	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/resend", map[string]any{"email": email}, "", nil)
	require.Equal(t, 202, resp.StatusCode)
	require.Len(t, mailer.verifications, 1)

	// Password recovery, single use and session revocation.
	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/password/forgot", map[string]any{"email": email}, "", nil)
	require.Equal(t, 202, resp.StatusCode)
	require.Len(t, mailer.resets, 1)
	resetToken := tokenFromLink(t, mailer.resets[0].link)

	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/password/reset", map[string]any{
		"token": resetToken, "newPassword": "NewPassw0rd!",
	}, "", nil)
	require.Equal(t, 204, resp.StatusCode)
	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/password/reset", map[string]any{
		"token": resetToken, "newPassword": "AnotherPass1!",
	}, "", nil)
	require.Equal(t, 400, resp.StatusCode)
	require.Contains(t, string(body), "token_invalid")

	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/refresh", map[string]any{
		"refreshToken": refreshed.RefreshToken,
	}, "", nil)
	require.Equal(t, 401, resp.StatusCode)

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/login", map[string]any{
		"email": email, "password": password,
	}, "", nil)
	require.Equal(t, 401, resp.StatusCode)
	require.Contains(t, string(body), "invalid_credentials")

	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/login", map[string]any{
		"email": email, "password": "NewPassw0rd!",
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
}

func TestIdentitySuspensionBlocksNewSessions(t *testing.T) {
	ts, svc, mailer := newTestServer(t)
	client := ts.Client()
	ctx := context.Background()

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "susp-google:suspended@example.com:Suspended",
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	pair := decodePair(t, body)
	uid, err := uuid.Parse(pair.User.ID)
	require.NoError(t, err)
	require.NoError(t, svc.SuspendUser(ctx, uid))

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "susp-google:suspended@example.com:Suspended",
	}, "", nil)
	require.Equal(t, 403, resp.StatusCode)
	require.Contains(t, string(body), "account_blocked")

	// Suspension revoked the refresh tokens, so refresh cannot mint a session.
	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/refresh", map[string]string{
		"refreshToken": pair.RefreshToken,
	}, "", nil)
	require.Equal(t, 401, resp.StatusCode)

	// An email account cannot sign in after suspension either.
	resp, _ = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/register", map[string]any{
		"email": "susp-email@example.com", "password": "Str0ngPass!", "displayName": "Suspended Email",
	}, "", nil)
	require.Equal(t, 202, resp.StatusCode)
	verifyToken := tokenFromLink(t, mailer.verifications[len(mailer.verifications)-1].link)
	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/verify", map[string]any{
		"token": verifyToken,
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	emailPair := decodePair(t, body)
	emailUID, err := uuid.Parse(emailPair.User.ID)
	require.NoError(t, err)
	require.NoError(t, svc.SuspendUser(ctx, emailUID))

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/login", map[string]any{
		"email": "susp-email@example.com", "password": "Str0ngPass!",
	}, "", nil)
	require.Equal(t, 403, resp.StatusCode)
	require.Contains(t, string(body), "account_blocked")
}

func TestIdentityDuplicateEmailLinksAndBlocksRegister(t *testing.T) {
	ts, _, mailer := newTestServer(t)
	client := ts.Client()
	email := "duplicate@example.com"

	resp, _ := doJSON(t, client, "POST", ts.URL+"/v1/auth/email/register", map[string]any{
		"email": email, "password": "Str0ngPass!", "displayName": "Duplicate",
	}, "", nil)
	require.Equal(t, 202, resp.StatusCode)
	verifyToken := tokenFromLink(t, mailer.verifications[0].link)
	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/email/verify", map[string]any{
		"token": verifyToken,
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	emailPair := decodePair(t, body)

	// A provider identity with the same verified email links to the account.
	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "g-link:" + email + ":Duplicate Google",
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	linked := decodePair(t, body)
	require.Equal(t, emailPair.User.ID, linked.User.ID)

	// Re-registering the verified email is a conflict.
	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/email/register", map[string]any{
		"email": email, "password": "OtherPass1!", "displayName": "Duplicate Again",
	}, "", nil)
	require.Equal(t, 409, resp.StatusCode)
	require.Contains(t, string(body), "email_taken")
}

func TestIdentityMentorApprovalAndProfileUpdate(t *testing.T) {
	ts, _, _ := newTestServer(t)
	client := ts.Client()

	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "mentor-flow:mentor-flow@example.com:Mentor Flow",
	}, "", nil)
	require.Equal(t, 200, resp.StatusCode)
	pair := decodePair(t, body)

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/mentor-applications", map[string]any{
		"kind": "career", "headline": "Backend mentor", "level": "senior",
		"yearsExperience": 6, "topics": []string{"Go"},
	}, pair.AccessToken, map[string]string{"Idempotency-Key": uuid.New().String()})
	require.Equal(t, 201, resp.StatusCode)
	var app struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &app))
	require.NotEmpty(t, app.ID)

	resp, body = doJSON(t, client, "POST", ts.URL+"/v1/admin/mentor-applications/"+app.ID+"/approve", nil, pair.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	require.Contains(t, string(body), `"state":"approved"`)

	resp, body = doJSON(t, client, "GET", ts.URL+"/v1/me", nil, pair.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	require.Contains(t, string(body), `"mentor"`)

	resp, _ = doJSON(t, client, "GET", ts.URL+"/v1/me/mentor-profile", nil, pair.AccessToken, nil)
	require.Equal(t, 200, resp.StatusCode)
	etag := resp.Header.Get("ETag")
	require.NotEmpty(t, etag)

	resp, body = doJSON(t, client, "PUT", ts.URL+"/v1/me/mentor-profile", map[string]any{
		"kind": "career", "headline": "Updated mentor headline", "level": "senior",
		"yearsExperience": 6, "maxSessionsPerWeek": 8,
	}, pair.AccessToken, map[string]string{"If-Match": etag})
	require.Equal(t, 200, resp.StatusCode)
	require.Contains(t, string(body), "Updated mentor headline")
}
