package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// fakeTx runs the function with no transaction.
type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeStore struct {
	progress []domain.TopicProgress
	states   []domain.SkillState
}

func (f *fakeStore) GetTopicProgress(context.Context, db.Tx, uuid.UUID, uuid.UUID, uuid.UUID) (domain.TopicProgress, error) {
	return domain.TopicProgress{}, domain.ErrProgressNotFound
}

func (f *fakeStore) ListTopicProgressByRoadmap(context.Context, db.Tx, uuid.UUID, uuid.UUID) ([]domain.TopicProgress, error) {
	return nil, nil
}

func (f *fakeStore) ListTopicProgressByUser(_ context.Context, _ db.Tx, userID uuid.UUID) ([]domain.TopicProgress, error) {
	out := make([]domain.TopicProgress, 0)
	for _, p := range f.progress {
		if p.UserID == userID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (f *fakeStore) InsertTopicProgress(_ context.Context, _ db.Tx, p domain.TopicProgress) (domain.TopicProgress, error) {
	f.progress = append(f.progress, p)
	return p, nil
}

func (f *fakeStore) UpdateTopicProgress(context.Context, db.Tx, domain.TopicProgress, int) (domain.TopicProgress, error) {
	return domain.TopicProgress{}, nil
}

func (f *fakeStore) RecordActivity(context.Context, db.Tx, uuid.UUID, time.Time, int) error {
	return nil
}

func (f *fakeStore) ListActivityDays(context.Context, db.Tx, uuid.UUID, time.Time) ([]domain.ActivityDay, error) {
	return nil, nil
}

func (f *fakeStore) UpsertSkillState(_ context.Context, _ db.Tx, s domain.SkillState) error {
	for i, st := range f.states {
		if st.SkillID == s.SkillID {
			f.states[i] = s
			return nil
		}
	}
	f.states = append(f.states, s)
	return nil
}

func (f *fakeStore) ListSkillState(_ context.Context, _ db.Tx, userID uuid.UUID) ([]domain.SkillState, error) {
	out := make([]domain.SkillState, 0)
	for _, s := range f.states {
		if s.UserID == userID {
			out = append(out, s)
		}
	}
	return out, nil
}

type fakeRoadmaps struct {
	skills []uuid.UUID
	err    error
}

func (f *fakeRoadmaps) TopicSkillIDs(context.Context, uuid.UUID, uuid.UUID) ([]uuid.UUID, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.skills, nil
}

type fakeRoles struct {
	reqs []domain.RoleSkillRequirement
	err  error
}

func (f *fakeRoles) RequiredSkills(context.Context, uuid.UUID) ([]domain.RoleSkillRequirement, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.reqs, nil
}

type testClock struct{}

func (testClock) Now() time.Time { return time.Unix(0, 0).UTC() }

func newServiceForTest(store *fakeStore, roadmaps *fakeRoadmaps, roles *fakeRoles) *Service {
	return New(Deps{
		Tx:       fakeTx{},
		Store:    store,
		Clock:    testClock{},
		Roadmaps: roadmaps,
		Roles:    roles,
	})
}

func TestGetSkillStateComputesLevel(t *testing.T) {
	userID := uuid.New()
	skillID := uuid.New()
	roadmapID := uuid.New()
	topicID := uuid.New()
	store := &fakeStore{
		progress: []domain.TopicProgress{
			{UserID: userID, RoadmapID: roadmapID, TopicID: topicID, Status: domain.TopicDone},
		},
	}
	roadmaps := &fakeRoadmaps{
		skills: []uuid.UUID{skillID},
	}
	svc := newServiceForTest(store, roadmaps, &fakeRoles{})
	states, err := svc.GetSkillState(context.Background(), userID)
	if err != nil {
		t.Fatalf("GetSkillState: %v", err)
	}
	if len(states) != 1 || states[0].SkillID != skillID || states[0].Level != 4 {
		t.Fatalf("unexpected states: %+v", states)
	}
}

func TestGetGapReportUnknownRoleIsNotFound(t *testing.T) {
	userID := uuid.New()
	roleID := uuid.New()
	store := &fakeStore{}
	roadmaps := &fakeRoadmaps{}
	roles := &fakeRoles{err: pgx.ErrNoRows}
	svc := newServiceForTest(store, roadmaps, roles)
	_, err := svc.GetGapReport(context.Background(), userID, roleID)
	if err == nil {
		t.Fatal("expected error")
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindNotFound {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestGetGapReportComputesGap(t *testing.T) {
	userID := uuid.New()
	skillID := uuid.New()
	roleID := uuid.New()
	store := &fakeStore{
		states: []domain.SkillState{
			{UserID: userID, SkillID: skillID, Level: 1},
		},
	}
	roadmaps := &fakeRoadmaps{}
	roles := &fakeRoles{
		reqs: []domain.RoleSkillRequirement{
			{SkillID: skillID, RequiredLevel: 3},
		},
	}
	svc := newServiceForTest(store, roadmaps, roles)
	report, err := svc.GetGapReport(context.Background(), userID, roleID)
	if err != nil {
		t.Fatalf("GetGapReport: %v", err)
	}
	if len(report.Items) != 1 || report.Items[0].Gap != 2 {
		t.Fatalf("unexpected report: %+v", report)
	}
}
