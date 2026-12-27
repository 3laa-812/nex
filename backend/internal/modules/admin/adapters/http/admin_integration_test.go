//go:build integration

package http

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	adminpg "github.com/3laa-812/nex/backend/internal/modules/admin/adapters/postgres"
	adminapp "github.com/3laa-812/nex/backend/internal/modules/admin/app"
	identityhttp "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/http"
	identitypg "github.com/3laa-812/nex/backend/internal/modules/identity/adapters/postgres"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	identitydomain "github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	roomspg "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres"
	roomsapp "github.com/3laa-812/nex/backend/internal/modules/rooms/app"
	roomsdomain "github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/api"
	"github.com/3laa-812/nex/backend/internal/platform/audit"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
	"github.com/3laa-812/nex/backend/internal/platform/flags"
	"github.com/3laa-812/nex/backend/internal/platform/ids"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type adminIdentityAdapter struct{ svc *identityapp.Service }

func (a adminIdentityAdapter) SuspendUser(ctx context.Context, userID uuid.UUID) error {
	return a.svc.SuspendUser(ctx, userID)
}

func (a adminIdentityAdapter) SuspendUserWithReason(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	return a.svc.SuspendUserWithReason(ctx, actorID, userID, reason)
}

func (a adminIdentityAdapter) ReactivateUser(ctx context.Context, actorID, userID uuid.UUID, reason string) error {
	return a.svc.ReactivateUser(ctx, actorID, userID, reason)
}

func (a adminIdentityAdapter) GrantRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error {
	return a.svc.GrantRole(ctx, actorID, targetUserID, identitydomain.Role(role), reason)
}

func (a adminIdentityAdapter) RevokeRole(ctx context.Context, actorID, targetUserID uuid.UUID, role, reason string) error {
	return a.svc.RevokeRole(ctx, actorID, targetUserID, identitydomain.Role(role), reason)
}

type adminRoomAdapter struct{ svc *roomsapp.Service }

func (a adminRoomAdapter) CloseRoom(ctx context.Context, roomID uuid.UUID) error {
	_, err := a.svc.CloseRoomAdmin(ctx, roomID)
	return err
}

type adminAuditReader struct{}

func (adminAuditReader) List(ctx context.Context, tx db.Tx, limit int, cursorCreated *time.Time, cursorID *uuid.UUID) ([]audit.Entry, error) {
	params := platformdb.ListAuditEntriesParams{Limit: int32(limit)}
	if cursorCreated != nil {
		params.CursorCreated = pgtype.Timestamptz{Time: cursorCreated.UTC(), Valid: true}
	}
	params.CursorID = cursorID
	rows, err := platformdb.New(tx).ListAuditEntries(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]audit.Entry, 0, len(rows))
	for _, r := range rows {
		e := audit.Entry{
			ID:     r.ID,
			Action: r.Action,
			TargetType: func() string {
				if r.TargetType != nil {
					return *r.TargetType
				}
				return ""
			}(),
			TargetID:  r.TargetID,
			CreatedAt: r.CreatedAt.UTC(),
			Meta:      map[string]any{},
		}
		if r.ActorID != nil {
			a := *r.ActorID
			e.ActorID = &a
		}
		if len(r.Meta) > 0 {
			_ = json.Unmarshal(r.Meta, &e.Meta)
		}
		out = append(out, e)
	}
	return out, nil
}

var testPool *pgxpool.Pool

func newAdminTestServer(t *testing.T) (*httptest.Server, *identityapp.Service, *roomsapp.Service, *flags.Manager) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	testPool = pool
	txRunner := db.NewRunner(pool)

	identityStore := identitypg.New()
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

	identitySvc, err := identityapp.New(identityapp.Deps{
		Tx:        txRunner,
		Users:     identityStore.Users,
		Roles:     identityStore.Roles,
		Tokens:    identityStore.Tokens,
		Profiles:  identityStore.Profiles,
		Apps:      identityStore.Applications,
		Events:    identitypg.NewEventAppender(),
		Signer:    signer,
		Provider:  testProvider{},
		Audit:     identitypg.NewAuditor(),
		WSTickets: testTickets{},
		Clock:     clock.System{},
		IDs:       ids.V7{},
	})
	require.NoError(t, err)

	roomsStore := roomspg.NewStore(pool)
	roomsSvc := roomsapp.NewService(roomsapp.Deps{Tx: txRunner, Repo: roomsStore})

	flagStore := flags.NewPostgres(pool)
	flagManager := flags.NewManager(flagStore, time.Hour, nil)
	require.NoError(t, flagManager.Start(context.Background()))

	adminStore := adminpg.New()
	adminSvc := adminapp.NewService(adminapp.Deps{
		Tx:          txRunner,
		Reports:     adminStore.Reports,
		Identity:    adminIdentityAdapter{svc: identitySvc},
		Rooms:       adminRoomAdapter{svc: roomsSvc},
		Flags:       flagStore,
		FlagWriter:  flagStore,
		FlagManager: flagManager,
		Audit:       audit.NewAppender(),
		AuditReader: adminAuditReader{},
		Clock:       clock.System{},
		IDs:         ids.V7{},
	})

	adminHandler := New(nil, adminSvc)
	identityHandler := identityhttp.New(nil, identitySvc)

	srv := api.NewServer(nil, nil, nil, nil)
	srv.SetIdentity(identityHandler)
	srv.SetRooms(nil)
	srv.SetAdmin(adminHandler)

	r := chi.NewRouter()
	authMW := auth.Middleware(verifier)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/auth/exchange" || r.URL.Path == "/v1/auth/refresh" {
				next.ServeHTTP(w, r)
				return
			}
			authMW(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasPrefix(r.URL.Path, "/v1/admin/") {
					p, _ := auth.PrincipalFrom(r.Context())
					if !p.HasAny("admin") {
						w.Header().Set("Content-Type", "application/problem+json")
						w.WriteHeader(http.StatusForbidden)
						_, _ = w.Write([]byte(`{"code":"role_required"}`))
						return
					}
				}
				if flagManager != nil {
					p, _ := auth.PrincipalFrom(r.Context())
					if !p.HasAny("admin") && flagManager.Bool(r.Context(), "api.read_only", flags.Subject{}, false) {
						switch r.Method {
						case http.MethodGet, http.MethodHead, http.MethodOptions:
						default:
							w.Header().Set("Content-Type", "application/problem+json")
							w.WriteHeader(http.StatusServiceUnavailable)
							_, _ = w.Write([]byte(`{"code":"read_only_mode"}`))
							return
						}
					}
				}
				next.ServeHTTP(w, r)
			})).ServeHTTP(w, r)
		})
	})
	srv.Mount(r)
	ts := httptest.NewServer(r)
	t.Cleanup(ts.Close)
	return ts, identitySvc, roomsSvc, flagManager
}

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
		Provider:      identitydomain.ProviderEmail,
		Subject:       proof,
		Email:         email,
		EmailVerified: true,
		Name:          name,
	}, nil
}

type testTickets struct{}

func (testTickets) Issue(_ context.Context, _ uuid.UUID) (string, time.Time, error) {
	return "test-ticket", time.Now().UTC().Add(time.Minute), nil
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

func signIn(t *testing.T, ts *httptest.Server, email, name string) string {
	t.Helper()
	client := ts.Client()
	resp, body := doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:" + email + ":" + name,
	}, "", nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	if email == "admin@example.com" && testPool != nil {
		// grant admin role, then re-exchange for a token carrying it
		var uid uuid.UUID
		err := testPool.QueryRow(context.Background(), "SELECT id FROM identity.users WHERE email=$1", email).Scan(&uid)
		require.NoError(t, err)
		_, err = testPool.Exec(context.Background(), "INSERT INTO identity.user_roles (user_id, role) VALUES ($1,'admin') ON CONFLICT DO NOTHING", uid)
		require.NoError(t, err)
		resp, body = doJSON(t, client, "POST", ts.URL+"/v1/auth/exchange", map[string]string{
			"idToken": "email:" + email + ":" + name,
		}, "", nil)
		require.Equal(t, http.StatusOK, resp.StatusCode)
	}
	var tp struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &tp))
	return tp.AccessToken
}

func meID(t *testing.T, ts *httptest.Server, token string) uuid.UUID {
	t.Helper()
	client := ts.Client()
	resp, body := doJSON(t, client, "GET", ts.URL+"/v1/me", nil, token, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var me struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &me))
	id, err := uuid.Parse(me.ID)
	require.NoError(t, err)
	return id
}

func TestAdminReportStorage(t *testing.T) {
	ts, _, roomsSvc, _ := newAdminTestServer(t)
	reporterToken := signIn(t, ts, "reporter@example.com", "Reporter")
	adminToken := signIn(t, ts, "admin@example.com", "Admin")

	room, err := roomsSvc.CreateRoom(context.Background(), uuid.New(), roomsdomain.CreateInput{
		Kind: roomsdomain.KindStudy, Title: "reported room", Capacity: 4,
	})
	require.NoError(t, err)

	resp, body := doJSON(t, ts.Client(), "POST", ts.URL+"/v1/reports", map[string]any{
		"targetType": "room",
		"targetId":   room.ID.String(),
		"reason":     "spam",
	}, reporterToken, nil)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var rep struct {
		ID     string `json:"id"`
		State  string `json:"state"`
		Target string `json:"targetId"`
	}
	require.NoError(t, json.Unmarshal(body, &rep))
	require.Equal(t, "open", rep.State)
	require.Equal(t, room.ID.String(), rep.Target)

	resp, body = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/reports", nil, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var page struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &page))
	require.Len(t, page.Items, 1)
}

func TestAdminResolutionActions(t *testing.T) {
	ts, identitySvc, roomsSvc, _ := newAdminTestServer(t)
	_ = identitySvc
	reporterToken := signIn(t, ts, "reporter@example.com", "Reporter")
	adminToken := signIn(t, ts, "admin@example.com", "Admin")

	// review + dismiss on a room report
	room, err := roomsSvc.CreateRoom(context.Background(), uuid.New(), roomsdomain.CreateInput{
		Kind: roomsdomain.KindStudy, Title: "r1", Capacity: 4,
	})
	require.NoError(t, err)
	resp, body := doJSON(t, ts.Client(), "POST", ts.URL+"/v1/reports", map[string]any{
		"targetType": "room", "targetId": room.ID.String(), "reason": "r",
	}, reporterToken, nil)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var rep struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &rep))
	rid, _ := uuid.Parse(rep.ID)

	resp, _ = doJSON(t, ts.Client(), "POST", ts.URL+"/v1/admin/reports/"+rid.String()+"/resolve", map[string]any{
		"action": "review",
	}, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	resp, body = doJSON(t, ts.Client(), "POST", ts.URL+"/v1/admin/reports/"+rid.String()+"/resolve", map[string]any{
		"action": "dismiss",
	}, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var rep2 struct {
		State string `json:"state"`
	}
	require.NoError(t, json.Unmarshal(body, &rep2))
	require.Equal(t, "dismissed", rep2.State)

	// suspend user
	targetToken := signIn(t, ts, "target@example.com", "Target")
	targetID := meID(t, ts, targetToken)
	resp, body = doJSON(t, ts.Client(), "POST", ts.URL+"/v1/reports", map[string]any{
		"targetType": "user", "targetId": targetID.String(), "reason": "abuse",
	}, reporterToken, nil)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var rep3 struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &rep3))
	rid3, _ := uuid.Parse(rep3.ID)
	resp, body = doJSON(t, ts.Client(), "POST", ts.URL+"/v1/admin/reports/"+rid3.String()+"/resolve", map[string]any{
		"action": "suspend_user",
	}, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var rep4 struct {
		State string `json:"state"`
	}
	require.NoError(t, json.Unmarshal(body, &rep4))
	require.Equal(t, "actioned", rep4.State)

	// suspended user cannot sign in
	resp, _ = doJSON(t, ts.Client(), "POST", ts.URL+"/v1/auth/exchange", map[string]string{
		"idToken": "email:target@example.com:Target",
	}, "", nil)
	require.NotEqual(t, http.StatusOK, resp.StatusCode)

	// close room
	room2, err := roomsSvc.CreateRoom(context.Background(), uuid.New(), roomsdomain.CreateInput{
		Kind: roomsdomain.KindStudy, Title: "r2", Capacity: 4,
	})
	require.NoError(t, err)
	resp, body = doJSON(t, ts.Client(), "POST", ts.URL+"/v1/reports", map[string]any{
		"targetType": "room", "targetId": room2.ID.String(), "reason": "r",
	}, reporterToken, nil)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var rep5 struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(body, &rep5))
	rid5, _ := uuid.Parse(rep5.ID)
	resp, body = doJSON(t, ts.Client(), "POST", ts.URL+"/v1/admin/reports/"+rid5.String()+"/resolve", map[string]any{
		"action": "close_room",
	}, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var rep6 struct {
		State string `json:"state"`
	}
	require.NoError(t, json.Unmarshal(body, &rep6))
	require.Equal(t, "actioned", rep6.State)

	gotRoom, err := roomsSvc.GetRoom(context.Background(), uuid.Nil, room2.ID, true)
	require.NoError(t, err)
	require.Equal(t, roomsdomain.StatusClosed, gotRoom.Status)
}

func TestAdminFlagUpdates(t *testing.T) {
	ts, _, _, _ := newAdminTestServer(t)
	adminToken := signIn(t, ts, "admin@example.com", "Admin")

	resp, body := doJSON(t, ts.Client(), "PUT", ts.URL+"/v1/admin/flags/api.read_only", map[string]any{
		"kind":       "ops",
		"enabled":    true,
		"rolloutBps": 10000,
		"owner":      "platform",
	}, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var flag struct {
		Key     string `json:"key"`
		Enabled bool   `json:"enabled"`
		Version int    `json:"version"`
	}
	require.NoError(t, json.Unmarshal(body, &flag))
	require.Equal(t, "api.read_only", flag.Key)
	require.True(t, flag.Enabled)
	require.GreaterOrEqual(t, flag.Version, 1)

	resp, body = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/flags", nil, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var list struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &list))
	require.Len(t, list.Items, 1)

	resp, body = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/audit-log", nil, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Contains(t, string(body), "flag.updated")
}

func TestAdminReadOnlyMode(t *testing.T) {
	ts, _, _, _ := newAdminTestServer(t)
	reporterToken := signIn(t, ts, "reporter@example.com", "Reporter")
	adminToken := signIn(t, ts, "admin@example.com", "Admin")

	// enable read-only
	resp, _ := doJSON(t, ts.Client(), "PUT", ts.URL+"/v1/admin/flags/api.read_only", map[string]any{
		"kind": "ops", "enabled": true, "rolloutBps": 10000, "owner": "platform",
	}, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	// write blocked
	resp, body := doJSON(t, ts.Client(), "POST", ts.URL+"/v1/reports", map[string]any{
		"targetType": "user",
		"targetId":   uuid.New().String(),
		"reason":     "x",
	}, reporterToken, nil)
	require.Equal(t, http.StatusServiceUnavailable, resp.StatusCode)
	require.Contains(t, string(body), "read_only_mode")

	// read works
	resp, _ = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/reports", nil, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestAdminForbiddenForNonAdmin(t *testing.T) {
	ts, _, _, _ := newAdminTestServer(t)
	userToken := signIn(t, ts, "user@example.com", "User")
	resp, _ := doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/flags", nil, userToken, nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	resp, _ = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/reports", nil, userToken, nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}

func TestAdminAuthzUnauthenticatedAndNonAdmin(t *testing.T) {
	ts, _, _, _ := newAdminTestServer(t)
	// Unauthenticated requests to admin routes must be rejected with 401.
	resp, _ := doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/flags", nil, "", nil)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	resp, _ = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/reports", nil, "", nil)
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	// Authenticated non-admins must be rejected with 403.
	userToken := signIn(t, ts, "user@example.com", "User")
	resp, _ = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/flags", nil, userToken, nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
	resp, _ = doJSON(t, ts.Client(), "GET", ts.URL+"/v1/admin/reports", nil, userToken, nil)
	require.Equal(t, http.StatusForbidden, resp.StatusCode)
}
