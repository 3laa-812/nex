package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type adminTestRoles struct {
	*fakeRoles
	users *fakeUsers
}

func (r *adminTestRoles) CountActiveAdmins(_ context.Context, _ db.Tx) (int, error) {
	count := 0
	for uid, roles := range r.roles {
		u, ok := r.users.byID[uid]
		if !ok || u.Status != domain.StatusActive {
			continue
		}
		if roles[domain.RoleAdmin] {
			count++
		}
	}
	return count, nil
}

type adminEnv struct {
	svc    *Service
	users  *fakeUsers
	roles  *adminTestRoles
	tokens *fakeTokens
	creds  *fakeCreds
	audit  *fakeAudit
}

func newAdminTestEnv(t *testing.T) *adminEnv {
	t.Helper()
	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	clk := &fakeClock{now: now}
	users := newFakeUsers()
	roles := &adminTestRoles{fakeRoles: newFakeRoles(), users: users}
	tokens := newFakeTokens(clk)
	creds := newFakeCreds(clk)
	audit := &fakeAudit{}
	svc, err := New(Deps{
		Tx:          fakeTx{},
		Users:       users,
		Roles:       roles,
		Tokens:      tokens,
		Profiles:    newFakeProfiles(clk),
		Apps:        newFakeApps(clk),
		Credentials: creds,
		Events:      &fakeEvents{},
		Signer:      &fakeSigner{},
		Provider:    &fakeProvider{},
		Audit:       audit,
		Clock:       clk,
		IDs:         fakeIDs{},
		Config:      Config{AppURL: "https://nex.test"},
	})
	require.NoError(t, err)
	return &adminEnv{svc: svc, users: users, roles: roles, tokens: tokens, creds: creds, audit: audit}
}

func (e *adminEnv) seedUser(email string, verified bool, role domain.Role) domain.User {
	u := domain.User{
		ID:          uuid.New(),
		Email:       email,
		DisplayName: "User",
		Locale:      domain.LocaleArabic,
		Timezone:    "UTC",
		Status:      domain.StatusActive,
	}
	e.users.put(u)
	if role != "" {
		_ = e.roles.Grant(context.Background(), nil, u.ID, role)
	}
	cred := domain.EmailCredential{UserID: u.ID, PasswordHash: "hash"}
	if verified {
		at := time.Now().UTC()
		cred.EmailVerifiedAt = &at
	}
	_ = e.creds.UpsertCredential(context.Background(), nil, cred)
	return u
}

func TestBootstrapAdmin_Rules(t *testing.T) {
	ctx := context.Background()

	// Unverified email refused.
	e := newAdminTestEnv(t)
	e.seedUser("unverified@nex.test", false, domain.RoleStudent)
	_, err := e.svc.BootstrapAdmin(ctx, "unverified@nex.test")
	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	require.Equal(t, "email_not_verified", ae.Code)

	// Verified account promoted and audited.
	e.seedUser("first@nex.test", true, domain.RoleStudent)
	id, err := e.svc.BootstrapAdmin(ctx, "FIRST@NEX.TEST")
	require.NoError(t, err)
	roles, err := e.roles.List(ctx, nil, id)
	require.NoError(t, err)
	require.Contains(t, roles, domain.RoleAdmin)
	require.NotEmpty(t, e.audit.entries)
	require.Equal(t, "identity.admin.bootstrap", e.audit.entries[len(e.audit.entries)-1].Action)

	// Repeat bootstrap refused once an active admin exists.
	e.seedUser("second@nex.test", true, domain.RoleStudent)
	_, err = e.svc.BootstrapAdmin(ctx, "second@nex.test")
	require.ErrorAs(t, err, &ae)
	require.Equal(t, "admin_already_exists", ae.Code)
}

func TestRoleGovernance_GrantRevokeAndLastAdmin(t *testing.T) {
	ctx := context.Background()
	e := newAdminTestEnv(t)
	admin1 := e.seedUser("admin1@nex.test", true, domain.RoleAdmin)
	user := e.seedUser("reviewer@nex.test", true, domain.RoleStudent)

	// Self-escalation forbidden.
	err := e.svc.GrantRole(ctx, user.ID, user.ID, domain.RoleAdmin, "self promote")
	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	require.Equal(t, "self_escalation_forbidden", ae.Code)

	// Mandatory reason enforced.
	err = e.svc.GrantRole(ctx, admin1.ID, user.ID, domain.RoleReviewer, "   ")
	require.Error(t, err)

	// Grant reviewer works and is audited.
	require.NoError(t, e.svc.GrantRole(ctx, admin1.ID, user.ID, domain.RoleReviewer, "verified domain expert"))
	roles, _ := e.roles.List(ctx, nil, user.ID)
	require.Contains(t, roles, domain.RoleReviewer)

	// Cannot revoke last active admin.
	err = e.svc.RevokeRole(ctx, admin1.ID, admin1.ID, domain.RoleAdmin, "stepping down")
	require.ErrorAs(t, err, &ae)
	require.Equal(t, "last_admin_protected", ae.Code)

	// Grant second admin, then revoking first succeeds.
	require.NoError(t, e.svc.GrantRole(ctx, admin1.ID, user.ID, domain.RoleAdmin, "promoted co-admin"))
	require.NoError(t, e.svc.RevokeRole(ctx, user.ID, admin1.ID, domain.RoleAdmin, "rotation"))
	roles, _ = e.roles.List(ctx, nil, admin1.ID)
	require.NotContains(t, roles, domain.RoleAdmin)
}

func TestSuspendAndReactivateWithReason(t *testing.T) {
	ctx := context.Background()
	e := newAdminTestEnv(t)
	admin := e.seedUser("admin@nex.test", true, domain.RoleAdmin)
	user := e.seedUser("member@nex.test", true, domain.RoleStudent)

	// Reason mandatory.
	require.Error(t, e.svc.SuspendUserWithReason(ctx, admin.ID, user.ID, ""))
	require.NoError(t, e.svc.SuspendUserWithReason(ctx, admin.ID, user.ID, "spam violation"))
	u, _ := e.users.GetByID(ctx, nil, user.ID)
	require.Equal(t, domain.StatusSuspended, u.Status)

	// Reactivate restores active status and records audit.
	require.Error(t, e.svc.ReactivateUser(ctx, admin.ID, user.ID, ""))
	require.NoError(t, e.svc.ReactivateUser(ctx, admin.ID, user.ID, "resolved after review"))
	u, _ = e.users.GetByID(ctx, nil, user.ID)
	require.Equal(t, domain.StatusActive, u.Status)
	require.GreaterOrEqual(t, len(e.audit.entries), 2)
}
