package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
)

type fakeRoleLister struct {
	roles []domain.RoleRequirements
	err   error
}

func (f *fakeRoleLister) AllRequirements(context.Context) ([]domain.RoleRequirements, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.roles, nil
}

func newConsumerService(store *fakeStore, lister *fakeRoleLister) *Service {
	return New(Deps{
		Tx:         fakeTx{},
		Store:      store,
		Clock:      testClock{},
		Roadmaps:   &fakeRoadmaps{},
		Roles:      &fakeRoles{},
		RoleLister: lister,
	})
}

func TestApplySkillConfidenceUpsertsEvidenceState(t *testing.T) {
	userID, skillID := uuid.New(), uuid.New()
	store := &fakeStore{}
	svc := newConsumerService(store, &fakeRoleLister{})
	at := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

	if err := svc.ApplySkillConfidence(context.Background(), nil, userID, skillID, 3, "high", at); err != nil {
		t.Fatalf("ApplySkillConfidence: %v", err)
	}
	if len(store.states) != 1 {
		t.Fatalf("states = %d, want 1", len(store.states))
	}
	got := store.states[0]
	if got.UserID != userID || got.SkillID != skillID || got.Level != 3 {
		t.Fatalf("unexpected state: %+v", got)
	}
	if got.Confidence != 1.0 || got.Source != domain.SkillSourceEvidence {
		t.Fatalf("unexpected confidence/source: %+v", got)
	}
	if !got.UpdatedAt.Equal(at) {
		t.Fatalf("updatedAt = %v, want %v", got.UpdatedAt, at)
	}
}

func TestApplySkillConfidenceMapsBands(t *testing.T) {
	cases := map[string]float64{"high": 1.0, "medium": 0.5, "low": 0.25}
	for band, want := range cases {
		store := &fakeStore{}
		svc := newConsumerService(store, &fakeRoleLister{})
		err := svc.ApplySkillConfidence(context.Background(), nil, uuid.New(), uuid.New(), 2, band, time.Now())
		if err != nil {
			t.Fatalf("band %s: %v", band, err)
		}
		if store.states[0].Confidence != want {
			t.Errorf("band %s confidence = %v, want %v", band, store.states[0].Confidence, want)
		}
	}
}

func TestApplySkillConfidenceRejectsInvalidInput(t *testing.T) {
	store := &fakeStore{}
	svc := newConsumerService(store, &fakeRoleLister{})
	if err := svc.ApplySkillConfidence(context.Background(), nil, uuid.New(), uuid.New(), 2, "unknown", time.Now()); err == nil {
		t.Fatal("expected an error for an unknown band")
	}
	if err := svc.ApplySkillConfidence(context.Background(), nil, uuid.New(), uuid.New(), 9, "high", time.Now()); err == nil {
		t.Fatal("expected an error for an invalid level")
	}
	if err := svc.ApplySkillConfidence(context.Background(), nil, uuid.Nil, uuid.New(), 2, "high", time.Now()); err == nil {
		t.Fatal("expected an error for a nil student")
	}
	if len(store.states) != 0 {
		t.Fatalf("states = %d, want 0", len(store.states))
	}
}

func TestRebuildGapReportsWritesEveryRole(t *testing.T) {
	userID := uuid.New()
	s1, s2 := uuid.New(), uuid.New()
	roleA, roleB := uuid.New(), uuid.New()
	store := &fakeStore{
		states: []domain.SkillState{
			{UserID: userID, SkillID: s1, Level: 3, Source: domain.SkillSourceEvidence},
		},
	}
	lister := &fakeRoleLister{roles: []domain.RoleRequirements{
		{RoleID: roleA, Skills: []domain.RoleSkillRequirement{{SkillID: s1, RequiredLevel: 4}}},
		{RoleID: roleB, Skills: []domain.RoleSkillRequirement{{SkillID: s2, RequiredLevel: 2}}},
	}}
	svc := newConsumerService(store, lister)

	if err := svc.RebuildGapReports(context.Background(), nil, userID); err != nil {
		t.Fatalf("RebuildGapReports: %v", err)
	}
	reportA := store.gapReports[userID][roleA]
	if len(reportA.Items) != 1 || reportA.Items[0].CurrentLevel != 3 || reportA.Items[0].Gap != 1 {
		t.Fatalf("role A report = %+v", reportA)
	}
	reportB := store.gapReports[userID][roleB]
	if len(reportB.Items) != 1 || reportB.Items[0].CurrentLevel != 0 || reportB.Items[0].Gap != 2 {
		t.Fatalf("role B report = %+v", reportB)
	}
}

func TestGetGapReportReadsStoredProjection(t *testing.T) {
	userID, skillID, roleID := uuid.New(), uuid.New(), uuid.New()
	store := &fakeStore{
		gapReports: map[uuid.UUID]map[uuid.UUID]domain.GapReport{
			userID: {
				roleID: {RoleID: roleID, Items: []domain.GapItem{{
					SkillID: skillID, RequiredLevel: 3, CurrentLevel: 2, Gap: 1,
				}}},
			},
		},
	}
	roles := &fakeRoles{reqs: []domain.RoleSkillRequirement{
		{SkillID: skillID, RequiredLevel: 3},
	}}
	svc := newServiceForTest(store, &fakeRoadmaps{}, roles)

	report, err := svc.GetGapReport(context.Background(), userID, roleID)
	if err != nil {
		t.Fatalf("GetGapReport: %v", err)
	}
	if len(report.Items) != 1 || report.Items[0].Gap != 1 || report.Items[0].CurrentLevel != 2 {
		t.Fatalf("unexpected report: %+v", report)
	}
}
