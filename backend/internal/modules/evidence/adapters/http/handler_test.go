package http

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/app"
	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	identityapp "github.com/3laa-812/nex/backend/internal/modules/identity/app"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeConfidence struct {
	items    []domain.Item
	states   []domain.ConfidenceState
	settings map[uuid.UUID]domain.ProfileSettings
	err      error
}

func (f *fakeConfidence) ListStudentSkill(context.Context, db.Tx, uuid.UUID, uuid.UUID) ([]domain.Item, error) {
	return nil, nil
}

func (f *fakeConfidence) LockPair(context.Context, db.Tx, uuid.UUID, uuid.UUID) error { return nil }

func (f *fakeConfidence) SaveConfidence(context.Context, db.Tx, domain.ConfidenceState) error {
	return nil
}

func (f *fakeConfidence) ListStudentConfidence(_ context.Context, _ db.Tx, studentID uuid.UUID) ([]domain.ConfidenceState, error) {
	out := make([]domain.ConfidenceState, 0)
	for _, st := range f.states {
		if st.StudentID == studentID {
			out = append(out, st)
		}
	}
	return out, nil
}

func (f *fakeConfidence) ListStudentsWithEvidence(context.Context, *uuid.UUID, int32) ([]uuid.UUID, error) {
	return nil, nil
}

func (f *fakeConfidence) ListStudentSkills(context.Context, db.Tx, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (f *fakeConfidence) ListEvidenceByStudent(_ context.Context, _ db.Tx, studentID uuid.UUID) ([]domain.Item, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]domain.Item, 0)
	for _, it := range f.items {
		if it.StudentID == studentID {
			out = append(out, it)
		}
	}
	return out, nil
}

func (f *fakeConfidence) GetProfileSettings(_ context.Context, _ db.Tx, studentID uuid.UUID) (domain.ProfileSettings, error) {
	if f.err != nil {
		return domain.ProfileSettings{}, f.err
	}
	s, ok := f.settings[studentID]
	if !ok {
		return domain.ProfileSettings{}, domain.ErrProfileSettingsNotFound
	}
	return s, nil
}

func (f *fakeConfidence) UpsertProfileSettings(_ context.Context, _ db.Tx, s domain.ProfileSettings) (domain.ProfileSettings, error) {
	if f.err != nil {
		return domain.ProfileSettings{}, f.err
	}
	if f.settings == nil {
		f.settings = map[uuid.UUID]domain.ProfileSettings{}
	}
	s.UpdatedAt = time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	f.settings[s.StudentID] = s
	return s, nil
}

type fakeIdentity struct {
	users map[string]identityapp.PublicUser
	err   error
}

func (f *fakeIdentity) PublicUserByHandle(_ context.Context, handle string) (identityapp.PublicUser, error) {
	if f.err != nil {
		return identityapp.PublicUser{}, f.err
	}
	u, ok := f.users[handle]
	if !ok {
		return identityapp.PublicUser{}, apperr.NotFound("user not found")
	}
	return u, nil
}

type fakeSkills struct {
	names map[uuid.UUID]string
}

func (f *fakeSkills) Skill(_ context.Context, id uuid.UUID) (app.SkillInfo, error) {
	return app.SkillInfo{ID: id, Name: f.names[id]}, nil
}

func newHandler(conf *fakeConfidence, id *fakeIdentity, skills *fakeSkills) *Handler {
	svc := app.NewService(app.Options{
		Tx:         fakeTx{},
		Confidence: conf,
		Identity:   id,
		Skills:     skills,
	})
	return New(nil, svc)
}

func callerCtx(userID uuid.UUID) context.Context {
	return auth.WithPrincipal(context.Background(), auth.Principal{UserID: userID})
}

func TestGetMyEvidenceReturnsCallerItems(t *testing.T) {
	uid, skill := uuid.New(), uuid.New()
	conf := &fakeConfidence{items: []domain.Item{{
		ID:         uuid.New(),
		StudentID:  uid,
		SkillID:    skill,
		Kind:       domain.KindMentorReview,
		Level:      3,
		OccurredAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	}}}
	h := newHandler(conf, &fakeIdentity{}, &fakeSkills{})

	resp, err := h.GetMyEvidence(callerCtx(uid), apigen.GetMyEvidenceRequestObject{})
	if err != nil {
		t.Fatalf("GetMyEvidence: %v", err)
	}
	body, ok := resp.(apigen.GetMyEvidence200JSONResponse)
	if !ok {
		t.Fatalf("response type = %T", resp)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(body.Items))
	}
	got := body.Items[0]
	if got.SkillId != skill || got.Level != 3 || got.Kind != apigen.EvidenceKindMentorReview {
		t.Fatalf("unexpected item: %+v", got)
	}
}

func TestGetMyEvidenceRequiresCaller(t *testing.T) {
	h := newHandler(&fakeConfidence{}, &fakeIdentity{}, &fakeSkills{})
	_, err := h.GetMyEvidence(context.Background(), apigen.GetMyEvidenceRequestObject{})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindUnauthorized {
		t.Fatalf("err = %v, want unauthorized", err)
	}
}

func TestUpdateProfileVisibilitySavesSettings(t *testing.T) {
	uid, hidden := uuid.New(), uuid.New()
	conf := &fakeConfidence{}
	h := newHandler(conf, &fakeIdentity{}, &fakeSkills{})

	vis := apigen.ProfileVisibilityUpdateVisibilityPublic
	ids := []uuid.UUID{hidden}
	resp, err := h.UpdateProfileVisibility(callerCtx(uid), apigen.UpdateProfileVisibilityRequestObject{
		Body: &apigen.ProfileVisibilityUpdate{Visibility: &vis, HiddenSkillIds: &ids},
	})
	if err != nil {
		t.Fatalf("UpdateProfileVisibility: %v", err)
	}
	body, ok := resp.(apigen.UpdateProfileVisibility200JSONResponse)
	if !ok {
		t.Fatalf("response type = %T", resp)
	}
	if body.Visibility != apigen.ProfileSettingsVisibilityPublic {
		t.Fatalf("visibility = %q, want public", body.Visibility)
	}
	if body.HiddenSkillIds == nil || len(*body.HiddenSkillIds) != 1 || (*body.HiddenSkillIds)[0] != hidden {
		t.Fatalf("hidden = %v, want [%s]", body.HiddenSkillIds, hidden)
	}
	saved := conf.settings[uid]
	if saved.Visibility != domain.VisibilityPublic || len(saved.HiddenSkillIDs) != 1 {
		t.Fatalf("saved settings = %+v", saved)
	}
}

func TestGetPublicProfilePrivateIsNotFound(t *testing.T) {
	uid := uuid.New()
	id := &fakeIdentity{users: map[string]identityapp.PublicUser{
		"alaa": {UserID: uid, Handle: "alaa", DisplayName: "Alaa"},
	}}
	h := newHandler(&fakeConfidence{}, id, &fakeSkills{})

	_, err := h.GetPublicProfile(context.Background(), apigen.GetPublicProfileRequestObject{Handle: "alaa"})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindNotFound {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestGetPublicProfileShowsVisibleSkills(t *testing.T) {
	uid, visible, hidden, reviewer := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	conf := &fakeConfidence{
		settings: map[uuid.UUID]domain.ProfileSettings{
			uid: {
				StudentID:      uid,
				Visibility:     domain.VisibilityPublic,
				HiddenSkillIDs: []uuid.UUID{hidden},
			},
		},
		states: []domain.ConfidenceState{
			{StudentID: uid, SkillID: visible, Level: 3, Confidence: domain.ConfidenceHigh},
			{StudentID: uid, SkillID: hidden, Level: 2, Confidence: domain.ConfidenceMedium},
		},
		items: []domain.Item{{
			ID:           uuid.New(),
			StudentID:    uid,
			SkillID:      visible,
			Kind:         domain.KindMentorReview,
			ReviewerID:   &reviewer,
			SubmissionID: ptr(uuid.New()),
			Level:        3,
			OccurredAt:   now,
		}},
	}
	id := &fakeIdentity{users: map[string]identityapp.PublicUser{
		"alaa": {UserID: uid, Handle: "alaa", DisplayName: "Alaa", Headline: "Backend learner"},
	}}
	skills := &fakeSkills{names: map[uuid.UUID]string{visible: "HTTP", hidden: "SQL"}}
	h := newHandler(conf, id, skills)

	resp, err := h.GetPublicProfile(context.Background(), apigen.GetPublicProfileRequestObject{Handle: "alaa"})
	if err != nil {
		t.Fatalf("GetPublicProfile: %v", err)
	}
	body, ok := resp.(apigen.GetPublicProfile200JSONResponse)
	if !ok {
		t.Fatalf("response type = %T", resp)
	}
	if body.Handle != "alaa" || body.Name != "Alaa" || body.Headline == nil || *body.Headline != "Backend learner" {
		t.Fatalf("unexpected profile: %+v", body)
	}
	if len(body.Skills) != 1 {
		t.Fatalf("skills = %d, want 1 (hidden excluded): %+v", len(body.Skills), body.Skills)
	}
	sk := body.Skills[0]
	if sk.Id != visible || sk.Confidence != apigen.High {
		t.Fatalf("unexpected skill: %+v", sk)
	}
	if sk.Name == nil || *sk.Name != "HTTP" {
		t.Fatalf("name = %v, want HTTP", sk.Name)
	}
	if !sk.ProcessVerified || sk.EvidenceCount != 1 || sk.LastEvidenceAt == nil {
		t.Fatalf("unexpected skill evidence fields: %+v", sk)
	}
}

func TestGetPublicProfilePropagatesSettingsError(t *testing.T) {
	uid := uuid.New()
	conf := &fakeConfidence{err: errors.New("connection lost")}
	id := &fakeIdentity{users: map[string]identityapp.PublicUser{
		"alaa": {UserID: uid, Handle: "alaa", DisplayName: "Alaa"},
	}}
	h := newHandler(conf, id, &fakeSkills{})

	// A real settings error must not fall back to private or return a public
	// profile: the handler turns it into an internal error that keeps the cause.
	_, err := h.GetPublicProfile(context.Background(), apigen.GetPublicProfileRequestObject{Handle: "alaa"})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindInternal {
		t.Fatalf("err = %v, want internal error", err)
	}
	// Make sure the real error is preserved as the cause.
	if !errors.Is(err, conf.err) {
		t.Fatalf("err %v does not wrap the repository error", err)
	}
}

func TestGetPublicProfileEmptyData(t *testing.T) {
	uid := uuid.New()
	conf := &fakeConfidence{
		settings: map[uuid.UUID]domain.ProfileSettings{
			uid: {StudentID: uid, Visibility: domain.VisibilityPublic, HiddenSkillIDs: []uuid.UUID{}},
		},
	}
	id := &fakeIdentity{users: map[string]identityapp.PublicUser{
		"empty": {UserID: uid, Handle: "empty", DisplayName: "Empty"},
	}}
	h := newHandler(conf, id, &fakeSkills{})

	resp, err := h.GetPublicProfile(context.Background(), apigen.GetPublicProfileRequestObject{Handle: "empty"})
	if err != nil {
		t.Fatalf("GetPublicProfile: %v", err)
	}
	body, ok := resp.(apigen.GetPublicProfile200JSONResponse)
	if !ok {
		t.Fatalf("response type = %T", resp)
	}
	if body.Handle != "empty" || len(body.Skills) != 0 {
		t.Fatalf("unexpected empty profile: %+v", body)
	}
}

func ptr[T any](v T) *T { return &v }
