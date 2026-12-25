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
	progress   []domain.TopicProgress
	states     []domain.SkillState
	gapReports map[uuid.UUID]map[uuid.UUID]domain.GapReport
	roadmaps   []domain.StudentRoadmap
	notes      []domain.TopicNote
	streaks    map[uuid.UUID]domain.Streak
}

func (f *fakeStore) GetActiveStudentRoadmap(_ context.Context, _ db.Tx, userID, roadmapID uuid.UUID) (domain.StudentRoadmap, error) {
	for _, rm := range f.roadmaps {
		if rm.UserID == userID && rm.RoadmapID == roadmapID && rm.Status == "active" {
			return rm, nil
		}
	}
	return domain.StudentRoadmap{}, domain.ErrProgressNotFound
}

func (f *fakeStore) GetStudentRoadmap(ctx context.Context, tx db.Tx, userID, roadmapID uuid.UUID) (domain.StudentRoadmap, error) {
	return f.GetActiveStudentRoadmap(ctx, tx, userID, roadmapID)
}

func (f *fakeStore) ListStudentRoadmaps(_ context.Context, _ db.Tx, userID uuid.UUID) ([]domain.StudentRoadmap, error) {
	var out []domain.StudentRoadmap
	for _, rm := range f.roadmaps {
		if rm.UserID == userID {
			out = append(out, rm)
		}
	}
	return out, nil
}

func (f *fakeStore) InsertStudentRoadmap(_ context.Context, _ db.Tx, rm domain.StudentRoadmap) (domain.StudentRoadmap, bool, error) {
	for _, existing := range f.roadmaps {
		if existing.UserID == rm.UserID && existing.RoadmapID == rm.RoadmapID && existing.Status == "active" {
			return existing, false, nil
		}
	}
	if rm.Status == "" {
		rm.Status = "active"
	}
	if rm.RoadmapVersion == 0 {
		rm.RoadmapVersion = 1
	}
	f.roadmaps = append(f.roadmaps, rm)
	return rm, true, nil
}

func (f *fakeStore) GetTopicNoteByClient(_ context.Context, _ db.Tx, userID, clientID uuid.UUID) (domain.TopicNote, error) {
	for _, n := range f.notes {
		if n.UserID == userID && n.ClientID == clientID {
			return n, nil
		}
	}
	return domain.TopicNote{}, domain.ErrProgressNotFound
}

func (f *fakeStore) InsertTopicNote(_ context.Context, _ db.Tx, note domain.TopicNote) (domain.TopicNote, bool, error) {
	for _, n := range f.notes {
		if n.UserID == note.UserID && n.ClientID == note.ClientID {
			return n, false, nil
		}
	}
	f.notes = append(f.notes, note)
	return note, true, nil
}

func (f *fakeStore) UpsertAdvisorAnswers(context.Context, db.Tx, uuid.UUID, []byte) error {
	return nil
}

func (f *fakeStore) UpsertStreakState(_ context.Context, _ db.Tx, userID uuid.UUID, streak domain.Streak, resetAt time.Time) error {
	if f.streaks == nil {
		f.streaks = map[uuid.UUID]domain.Streak{}
	}
	streak.ResetAt = &resetAt
	f.streaks[userID] = streak
	return nil
}

func (f *fakeStore) GetStreakState(_ context.Context, _ db.Tx, userID uuid.UUID) (domain.Streak, bool, error) {
	if f.streaks == nil {
		return domain.Streak{}, false, nil
	}
	st, ok := f.streaks[userID]
	return st, ok, nil
}

func (f *fakeStore) ListActivityUserIDs(_ context.Context, _ db.Tx) ([]uuid.UUID, error) {
	return nil, nil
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

func (f *fakeStore) ListUserIDsByRoadmap(_ context.Context, _ db.Tx, roadmapID uuid.UUID) ([]uuid.UUID, error) {
	seen := map[uuid.UUID]bool{}
	out := make([]uuid.UUID, 0)
	for _, p := range f.progress {
		if p.RoadmapID == roadmapID && !seen[p.UserID] {
			seen[p.UserID] = true
			out = append(out, p.UserID)
		}
	}
	return out, nil
}

func (f *fakeStore) GetGapReport(_ context.Context, _ db.Tx, userID, roleID uuid.UUID) (domain.GapReport, bool, error) {
	if byRole, ok := f.gapReports[userID]; ok {
		if report, ok := byRole[roleID]; ok {
			return report, true, nil
		}
	}
	return domain.GapReport{}, false, nil
}

func (f *fakeStore) LatestGapReport(_ context.Context, _ db.Tx, userID uuid.UUID) (domain.GapReport, bool, error) {
	if byRole, ok := f.gapReports[userID]; ok {
		for _, report := range byRole {
			return report, true, nil
		}
	}
	return domain.GapReport{}, false, nil
}

func (f *fakeStore) UpsertGapReport(_ context.Context, _ db.Tx, userID uuid.UUID, report domain.GapReport, _ time.Time) error {
	if f.gapReports == nil {
		f.gapReports = map[uuid.UUID]map[uuid.UUID]domain.GapReport{}
	}
	if f.gapReports[userID] == nil {
		f.gapReports[userID] = map[uuid.UUID]domain.GapReport{}
	}
	f.gapReports[userID][report.RoleID] = report
	return nil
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

func (f *fakeRoadmaps) PublishedVersion(context.Context, uuid.UUID) (int, error) {
	if f.err != nil {
		return 0, f.err
	}
	return 1, nil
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
	if states[0].Confidence != 1.0 || states[0].Source != domain.SkillSourceRoadmap {
		t.Fatalf("unexpected confidence/source: %+v", states[0])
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

// fakeMentoring is a test double for the MentoringPort.
type fakeMentoring struct {
	sessions []domain.MentoringSession
	items    []domain.MentoringActionItem
}

func (f *fakeMentoring) UpcomingBookings(_ context.Context, _ uuid.UUID, _ int) ([]domain.MentoringSession, error) {
	return f.sessions, nil
}

func (f *fakeMentoring) OpenActionItems(_ context.Context, _ uuid.UUID, _ int) ([]domain.MentoringActionItem, error) {
	return f.items, nil
}

func TestGetDashboardIncludesMentoring(t *testing.T) {
	userID := uuid.New()
	store := &fakeStore{}
	roadmaps := &fakeRoadmaps{}
	roles := &fakeRoles{}
	svc := newServiceForTest(store, roadmaps, roles)
	fm := &fakeMentoring{
		sessions: []domain.MentoringSession{{ID: uuid.New(), Kind: "qna"}},
		items:    []domain.MentoringActionItem{{ID: uuid.New(), Title: "do thing"}},
	}
	svc.SetMentoring(fm)
	dash, err := svc.GetDashboard(context.Background(), userID)
	if err != nil {
		t.Fatalf("GetDashboard: %v", err)
	}
	if len(dash.UpcomingMentoring) != 1 {
		t.Fatalf("expected 1 mentoring session, got %d", len(dash.UpcomingMentoring))
	}
	if len(dash.OpenActionItems) != 1 {
		t.Fatalf("expected 1 action item, got %d", len(dash.OpenActionItems))
	}
}

func TestGetDashboardWithoutMentoring(t *testing.T) {
	userID := uuid.New()
	store := &fakeStore{}
	roadmaps := &fakeRoadmaps{}
	roles := &fakeRoles{}
	svc := newServiceForTest(store, roadmaps, roles)
	dash, err := svc.GetDashboard(context.Background(), userID)
	if err != nil {
		t.Fatalf("GetDashboard: %v", err)
	}
	if len(dash.UpcomingMentoring) != 0 || len(dash.OpenActionItems) != 0 {
		t.Fatalf("expected empty mentoring fields, got %+v", dash)
	}
}
