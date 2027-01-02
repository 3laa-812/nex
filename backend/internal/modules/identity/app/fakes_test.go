package app

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type fakeIDs struct{}

func (fakeIDs) New() uuid.UUID { return uuid.New() }

type identityKey struct {
	provider domain.Provider
	subject  string
}

type fakeUsers struct {
	byID       map[uuid.UUID]domain.User
	emails     map[string]uuid.UUID
	handles    map[string]uuid.UUID
	identities map[identityKey]uuid.UUID
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{
		byID:       map[uuid.UUID]domain.User{},
		emails:     map[string]uuid.UUID{},
		handles:    map[string]uuid.UUID{},
		identities: map[identityKey]uuid.UUID{},
	}
}

func (r *fakeUsers) put(u domain.User) {
	r.byID[u.ID] = u
	r.emails[strings.ToLower(u.Email)] = u.ID
	if u.Handle != nil {
		r.handles[string(*u.Handle)] = u.ID
	}
}

func (r *fakeUsers) GetByID(_ context.Context, _ db.Tx, id uuid.UUID) (domain.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *fakeUsers) GetByEmail(_ context.Context, _ db.Tx, email string) (domain.User, error) {
	id, ok := r.emails[strings.ToLower(email)]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return r.byID[id], nil
}

func (r *fakeUsers) DisplayNames(ctx context.Context, tx db.Tx, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	for _, id := range ids {
		u, err := r.GetByID(ctx, tx, id)
		if err == nil && u.Status == domain.StatusActive {
			out[id] = u.DisplayName
		}
	}
	return out, nil
}

func (r *fakeUsers) GetByHandle(_ context.Context, _ db.Tx, h domain.Handle) (domain.User, error) {
	id, ok := r.handles[string(h)]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return r.byID[id], nil
}

func (r *fakeUsers) GetByAuthIdentity(_ context.Context, _ db.Tx, provider domain.Provider, subject string) (domain.User, error) {
	id, ok := r.identities[identityKey{provider, subject}]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return r.byID[id], nil
}

func (r *fakeUsers) Insert(_ context.Context, _ db.Tx, u domain.User) error {
	if _, ok := r.emails[strings.ToLower(u.Email)]; ok {
		return domain.ErrEmailTaken
	}
	r.put(u)
	return nil
}

func (r *fakeUsers) UpdateProfile(_ context.Context, _ db.Tx, u domain.User) (domain.User, error) {
	if _, ok := r.byID[u.ID]; !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	r.put(u)
	return u, nil
}

func (r *fakeUsers) SetHandle(_ context.Context, _ db.Tx, id uuid.UUID, h domain.Handle, _ time.Time) (domain.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	if u.Handle != nil {
		delete(r.handles, string(*u.Handle))
	}
	u.Handle = &h
	r.byID[id] = u
	r.handles[string(h)] = id
	return u, nil
}

func (r *fakeUsers) SetStatus(_ context.Context, _ db.Tx, id uuid.UUID, s domain.Status) error {
	u, ok := r.byID[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	u.Status = s
	r.byID[id] = u
	return nil
}

func (r *fakeUsers) LinkIdentity(_ context.Context, _ db.Tx, provider domain.Provider, subject string, userID uuid.UUID) error {
	r.identities[identityKey{provider, subject}] = userID
	return nil
}

func (r *fakeUsers) DeleteAccount(_ context.Context, _ db.Tx, id uuid.UUID) error {
	u, ok := r.byID[id]
	if !ok {
		return domain.ErrUserNotFound
	}
	if u.Handle != nil {
		delete(r.handles, string(*u.Handle))
		u.Handle = nil
	}
	u.Status = domain.StatusDeleted
	r.byID[id] = u
	return nil
}

func (r *fakeUsers) RestoreDeletedUser(_ context.Context, _ db.Tx, id uuid.UUID) (bool, error) {
	u, ok := r.byID[id]
	if !ok || u.Status != domain.StatusDeleted {
		return false, nil
	}
	u.Status = domain.StatusActive
	u.DeletedAt = nil
	r.byID[id] = u
	return true, nil
}

func (r *fakeUsers) ListDueForPurge(context.Context, db.Tx, time.Time, int) ([]uuid.UUID, error) {
	return nil, nil
}

func (r *fakeUsers) MarkPurged(context.Context, db.Tx, uuid.UUID, time.Time) error { return nil }

func (r *fakeUsers) PurgeAccountData(context.Context, db.Tx, uuid.UUID, time.Time) (bool, error) {
	return true, nil
}

type fakeRoles struct {
	roles map[uuid.UUID]map[domain.Role]bool
}

func newFakeRoles() *fakeRoles {
	return &fakeRoles{roles: map[uuid.UUID]map[domain.Role]bool{}}
}

func (r *fakeRoles) List(_ context.Context, _ db.Tx, userID uuid.UUID) ([]domain.Role, error) {
	out := make([]domain.Role, 0, len(r.roles[userID]))
	for role := range r.roles[userID] {
		out = append(out, role)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

func (r *fakeRoles) Grant(_ context.Context, _ db.Tx, userID uuid.UUID, role domain.Role) error {
	if r.roles[userID] == nil {
		r.roles[userID] = map[domain.Role]bool{}
	}
	r.roles[userID][role] = true
	return nil
}

func (r *fakeRoles) Revoke(_ context.Context, _ db.Tx, userID uuid.UUID, role domain.Role) (bool, error) {
	if !r.roles[userID][role] {
		return false, nil
	}
	delete(r.roles[userID], role)
	return true, nil
}

type fakeTokens struct {
	byHash map[string]domain.RefreshToken
	clock  *fakeClock
}

func newFakeTokens(clock *fakeClock) *fakeTokens {
	return &fakeTokens{byHash: map[string]domain.RefreshToken{}, clock: clock}
}

func (r *fakeTokens) Insert(_ context.Context, _ db.Tx, t domain.RefreshToken) error {
	r.byHash[string(t.TokenHash)] = t
	return nil
}

func (r *fakeTokens) GetByHash(_ context.Context, _ db.Tx, hash []byte) (domain.RefreshToken, error) {
	t, ok := r.byHash[string(hash)]
	if !ok {
		return domain.RefreshToken{}, domain.ErrTokenNotFound
	}
	return t, nil
}

func (r *fakeTokens) MarkUsed(_ context.Context, _ db.Tx, id uuid.UUID) (bool, error) {
	for k, t := range r.byHash {
		if t.ID != id {
			continue
		}
		if t.UsedAt != nil {
			return false, nil
		}
		at := r.clock.now.UTC()
		t.UsedAt = &at
		r.byHash[k] = t
		return true, nil
	}
	return false, nil
}

func (r *fakeTokens) RevokeFamily(_ context.Context, _ db.Tx, familyID uuid.UUID) (int, error) {
	n := 0
	for k, t := range r.byHash {
		if t.FamilyID != familyID || t.RevokedAt != nil {
			continue
		}
		at := r.clock.now.UTC()
		t.RevokedAt = &at
		r.byHash[k] = t
		n++
	}
	return n, nil
}

func (r *fakeTokens) RevokeUser(_ context.Context, _ db.Tx, userID uuid.UUID) (int, error) {
	n := 0
	for k, t := range r.byHash {
		if t.UserID != userID || t.RevokedAt != nil {
			continue
		}
		at := r.clock.now.UTC()
		t.RevokedAt = &at
		r.byHash[k] = t
		n++
	}
	return n, nil
}

func (r *fakeTokens) DeleteExpired(_ context.Context, _ db.Tx, before time.Time) (int, error) {
	n := 0
	for k, t := range r.byHash {
		if !t.ExpiresAt.After(before) {
			delete(r.byHash, k)
			n++
		}
	}
	return n, nil
}

type fakeProfiles struct {
	student map[uuid.UUID]domain.StudentProfile
	mentor  map[uuid.UUID]domain.MentorProfile
	clock   *fakeClock
}

func newFakeProfiles(clock *fakeClock) *fakeProfiles {
	return &fakeProfiles{
		student: map[uuid.UUID]domain.StudentProfile{},
		mentor:  map[uuid.UUID]domain.MentorProfile{},
		clock:   clock,
	}
}

func (r *fakeProfiles) GetStudent(_ context.Context, _ db.Tx, userID uuid.UUID) (domain.StudentProfile, error) {
	p, ok := r.student[userID]
	if !ok {
		return domain.StudentProfile{}, domain.ErrProfileNotFound
	}
	return p, nil
}

func (r *fakeProfiles) UpsertStudent(_ context.Context, _ db.Tx, p domain.StudentProfile, expectedVersion int) (domain.StudentProfile, error) {
	current, ok := r.student[p.UserID]
	currentVersion := 0
	if ok {
		currentVersion = current.Version
	}
	if expectedVersion != currentVersion {
		return domain.StudentProfile{}, domain.ErrVersionConflict
	}
	p.Version = currentVersion + 1
	p.UpdatedAt = r.clock.now.UTC()
	r.student[p.UserID] = p
	return p, nil
}

func (r *fakeProfiles) GetMentor(_ context.Context, _ db.Tx, userID uuid.UUID) (domain.MentorProfile, error) {
	p, ok := r.mentor[userID]
	if !ok {
		return domain.MentorProfile{}, domain.ErrProfileNotFound
	}
	return p, nil
}

func (r *fakeProfiles) UpsertMentor(_ context.Context, _ db.Tx, p domain.MentorProfile, expectedVersion int) (domain.MentorProfile, error) {
	current, ok := r.mentor[p.UserID]
	currentVersion := 0
	if ok {
		currentVersion = current.Version
	}
	if expectedVersion != currentVersion {
		return domain.MentorProfile{}, domain.ErrVersionConflict
	}
	p.Version = currentVersion + 1
	p.UpdatedAt = r.clock.now.UTC()
	r.mentor[p.UserID] = p
	return p, nil
}

func (r *fakeProfiles) SetMentorStatus(_ context.Context, _ db.Tx, userID uuid.UUID, s domain.MentorStatus) (bool, error) {
	p, ok := r.mentor[userID]
	if !ok {
		return false, nil
	}
	p.Status = s
	r.mentor[userID] = p
	return true, nil
}

type fakeApps struct {
	apps  map[uuid.UUID]domain.MentorApplication
	clock *fakeClock
}

func newFakeApps(clock *fakeClock) *fakeApps {
	return &fakeApps{apps: map[uuid.UUID]domain.MentorApplication{}, clock: clock}
}

func (r *fakeApps) Insert(_ context.Context, _ db.Tx, a domain.MentorApplication) error {
	r.apps[a.ID] = a
	return nil
}

func (r *fakeApps) Get(_ context.Context, _ db.Tx, id uuid.UUID) (domain.MentorApplication, error) {
	a, ok := r.apps[id]
	if !ok {
		return domain.MentorApplication{}, domain.ErrApplicationNotFound
	}
	return a, nil
}

func (r *fakeApps) LatestForUser(_ context.Context, _ db.Tx, userID uuid.UUID) (domain.MentorApplication, error) {
	var out *domain.MentorApplication
	for _, a := range r.apps {
		if a.UserID != userID {
			continue
		}
		if out == nil || a.CreatedAt.After(out.CreatedAt) ||
			(a.CreatedAt.Equal(out.CreatedAt) && a.ID.String() > out.ID.String()) {
			latest := a
			out = &latest
		}
	}
	if out == nil {
		return domain.MentorApplication{}, domain.ErrApplicationNotFound
	}
	return *out, nil
}

func (r *fakeApps) ListByState(_ context.Context, _ db.Tx, state domain.ApplicationState, _ *Cursor, limit int) ([]domain.MentorApplication, error) {
	var out []domain.MentorApplication
	for _, a := range r.apps {
		if a.State == state {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].ID.String() < out[j].ID.String()
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *fakeApps) Decide(_ context.Context, _ db.Tx, a domain.MentorApplication) (bool, error) {
	existing, ok := r.apps[a.ID]
	if !ok || existing.State != domain.ApplicationSubmitted {
		return false, nil
	}
	r.apps[a.ID] = a
	return true, nil
}

type fakeCreds struct {
	creds  map[uuid.UUID]domain.EmailCredential
	tokens map[string]domain.EmailToken
	clock  *fakeClock
}

func newFakeCreds(clock *fakeClock) *fakeCreds {
	return &fakeCreds{
		creds:  map[uuid.UUID]domain.EmailCredential{},
		tokens: map[string]domain.EmailToken{},
		clock:  clock,
	}
}

func (r *fakeCreds) GetCredential(_ context.Context, _ db.Tx, userID uuid.UUID) (domain.EmailCredential, error) {
	c, ok := r.creds[userID]
	if !ok {
		return domain.EmailCredential{}, domain.ErrCredentialNotFound
	}
	return c, nil
}

func (r *fakeCreds) UpsertCredential(_ context.Context, _ db.Tx, c domain.EmailCredential) error {
	existing := r.creds[c.UserID]
	if existing.EmailVerifiedAt != nil {
		c.EmailVerifiedAt = existing.EmailVerifiedAt
	}
	r.creds[c.UserID] = c
	return nil
}

func (r *fakeCreds) MarkEmailVerified(_ context.Context, _ db.Tx, userID uuid.UUID, at time.Time) error {
	c, ok := r.creds[userID]
	if !ok {
		return nil
	}
	if c.EmailVerifiedAt == nil {
		t := at.UTC()
		c.EmailVerifiedAt = &t
	}
	r.creds[userID] = c
	return nil
}

func (r *fakeCreds) InsertEmailToken(_ context.Context, _ db.Tx, t domain.EmailToken) error {
	r.tokens[string(t.TokenHash)] = t
	return nil
}

func (r *fakeCreds) ConsumeEmailToken(_ context.Context, _ db.Tx, hash []byte, purpose string) (uuid.UUID, error) {
	key := string(hash)
	t, ok := r.tokens[key]
	if !ok || t.Purpose != purpose || t.UsedAt != nil || !r.clock.now.UTC().Before(t.ExpiresAt.UTC()) {
		return uuid.Nil, domain.ErrEmailTokenInvalid
	}
	at := r.clock.now.UTC()
	t.UsedAt = &at
	r.tokens[key] = t
	return t.UserID, nil
}

func (r *fakeCreds) DeleteEmailTokens(_ context.Context, _ db.Tx, userID uuid.UUID, purpose string) error {
	for k, t := range r.tokens {
		if t.UserID == userID && t.Purpose == purpose && t.UsedAt == nil {
			delete(r.tokens, k)
		}
	}
	return nil
}

type fakeEvents struct{ events []Event }

func (r *fakeEvents) Append(_ context.Context, _ db.Tx, e Event) error {
	r.events = append(r.events, e)
	return nil
}

func (r *fakeEvents) has(eventType string) bool {
	for _, e := range r.events {
		if e.Type == eventType {
			return true
		}
	}
	return false
}

type fakeSigner struct{}

func (fakeSigner) Sign(p auth.Principal) (auth.AccessToken, error) {
	return auth.AccessToken{Token: "access:" + p.UserID.String(), ExpiresAt: time.Now().Add(15 * time.Minute)}, nil
}

type fakeProvider struct {
	identity VerifiedIdentity
	err      error
	calls    int
}

func (r *fakeProvider) Verify(context.Context, string) (VerifiedIdentity, error) {
	r.calls++
	return r.identity, r.err
}

type mailCall struct {
	to     string
	locale string
	link   string
}

type fakeMailer struct {
	verifications []mailCall
	resets        []mailCall
	err           error
}

func (r *fakeMailer) SendVerification(_ context.Context, to, locale, link string) error {
	r.verifications = append(r.verifications, mailCall{to: to, locale: locale, link: link})
	return r.err
}

func (r *fakeMailer) SendPasswordReset(_ context.Context, to, locale, link string) error {
	r.resets = append(r.resets, mailCall{to: to, locale: locale, link: link})
	return r.err
}

type fakeAudit struct{ entries []AuditEntry }

func (r *fakeAudit) Record(_ context.Context, _ db.Tx, e AuditEntry) error {
	r.entries = append(r.entries, e)
	return nil
}

type fakeFlags struct{}

func (fakeFlags) Resolve(context.Context, uuid.UUID, []string, string) map[string]bool {
	return map[string]bool{}
}

type testEnv struct {
	svc      *Service
	users    *fakeUsers
	roles    *fakeRoles
	tokens   *fakeTokens
	profiles *fakeProfiles
	apps     *fakeApps
	creds    *fakeCreds
	events   *fakeEvents
	provider *fakeProvider
	mailer   *fakeMailer
	audit    *fakeAudit
	clock    *fakeClock
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	return newTestEnvWith(t, nil)
}

func newTestEnvWith(t *testing.T, adjust func(*Deps)) *testEnv {
	t.Helper()
	env := &testEnv{
		users:    newFakeUsers(),
		roles:    newFakeRoles(),
		clock:    &fakeClock{now: time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)},
		events:   &fakeEvents{},
		provider: &fakeProvider{},
		mailer:   &fakeMailer{},
		audit:    &fakeAudit{},
	}
	env.tokens = newFakeTokens(env.clock)
	env.profiles = newFakeProfiles(env.clock)
	env.apps = newFakeApps(env.clock)
	env.creds = newFakeCreds(env.clock)
	deps := Deps{
		Tx:          fakeTx{},
		Users:       env.users,
		Roles:       env.roles,
		Tokens:      env.tokens,
		Profiles:    env.profiles,
		Apps:        env.apps,
		Credentials: env.creds,
		Mailer:      env.mailer,
		Events:      env.events,
		Signer:      fakeSigner{},
		Provider:    env.provider,
		Audit:       env.audit,
		Flags:       fakeFlags{},
		Clock:       env.clock,
		IDs:         fakeIDs{},
		Config:      Config{AppURL: "https://app.nex.test"},
	}
	if adjust != nil {
		adjust(&deps)
	}
	svc, err := New(deps)
	require.NoError(t, err)
	env.svc = svc
	return env
}

func requireAppErr(t *testing.T, err error, kind apperr.Kind, code string) *apperr.Error {
	t.Helper()
	require.Error(t, err)
	var ae *apperr.Error
	require.ErrorAs(t, err, &ae)
	require.Equal(t, kind, ae.Kind)
	require.Equal(t, code, ae.Code)
	return ae
}
