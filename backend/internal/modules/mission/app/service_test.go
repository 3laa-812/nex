package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

type fakeRepo struct {
	missions    []domain.Mission
	err         error
	enrollCalls int
	lastTrack   *uuid.UUID
	lastSkill   *uuid.UUID
	lastLimit   int32
}

func (f *fakeRepo) ListPublished(_ context.Context, trackID, skillID *uuid.UUID, _ int16, _ uuid.UUID, limit int32) ([]domain.Mission, error) {
	f.lastTrack, f.lastSkill, f.lastLimit = trackID, skillID, limit
	return f.missions, f.err
}

func (f *fakeRepo) GetPublished(_ context.Context, id uuid.UUID) (domain.Mission, error) {
	if f.err != nil {
		return domain.Mission{}, f.err
	}
	for _, m := range f.missions {
		if m.ID == id {
			return m, nil
		}
	}
	return domain.Mission{}, domain.ErrNotFound
}

func (f *fakeRepo) Enroll(_ context.Context, missionID, studentID uuid.UUID) (domain.Enrollment, error) {
	f.enrollCalls++
	return domain.Enrollment{ID: uuid.New(), MissionID: missionID, StudentID: studentID, State: "active"}, f.err
}

func (f *fakeRepo) CreateTeam(_ context.Context, missionID, creatorID uuid.UUID, name string) (domain.Team, error) {
	return domain.Team{ID: uuid.New(), MissionID: missionID, CreatedBy: creatorID, Name: name}, f.err
}

func (f *fakeRepo) JoinTeam(_ context.Context, teamID, _ uuid.UUID) (domain.Team, error) {
	return domain.Team{ID: teamID}, f.err
}

func (f *fakeRepo) LeaveTeam(_ context.Context, teamID, _ uuid.UUID) (domain.Team, error) {
	return domain.Team{ID: teamID}, f.err
}

func TestListMissionsClampsLimit(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo, Options{})
	if _, err := svc.ListMissions(context.Background(), nil, nil, "", 500); err != nil {
		t.Fatal(err)
	}
	if repo.lastLimit != 21 {
		t.Fatalf("limit = %d, want 21 (limit+1 for the next page)", repo.lastLimit)
	}
	if _, err := svc.ListMissions(context.Background(), nil, nil, "", 50); err != nil {
		t.Fatal(err)
	}
	if repo.lastLimit != 51 {
		t.Fatalf("limit = %d, want 51", repo.lastLimit)
	}
}

func TestListMissionsPassesFilters(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewService(repo, Options{})
	trackID, skillID := uuid.New(), uuid.New()
	if _, err := svc.ListMissions(context.Background(), &trackID, &skillID, "", 10); err != nil {
		t.Fatal(err)
	}
	if repo.lastTrack == nil || *repo.lastTrack != trackID {
		t.Fatal("track filter was not passed")
	}
	if repo.lastSkill == nil || *repo.lastSkill != skillID {
		t.Fatal("skill filter was not passed")
	}
}

func TestListMissionsReturnsNextCursor(t *testing.T) {
	second := uuid.New()
	repo := &fakeRepo{missions: []domain.Mission{
		{ID: uuid.New(), Difficulty: 1},
		{ID: second, Difficulty: 1},
	}}
	svc := NewService(repo, Options{})
	page, err := svc.ListMissions(context.Background(), nil, nil, "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(page.Items))
	}
	if page.NextCursor == nil {
		t.Fatal("expected a next cursor")
	}
	var key Cursor
	if err := httpx.DecodeCursor(*page.NextCursor, &key); err != nil {
		t.Fatal(err)
	}
	if key.ID != page.Items[0].ID || key.Difficulty != 1 {
		t.Fatalf("cursor = %+v", key)
	}
}

func TestEnrollChecksMission(t *testing.T) {
	repo := &fakeRepo{err: domain.ErrNotFound}
	svc := NewService(repo, Options{})
	_, err := svc.Enroll(context.Background(), uuid.New(), uuid.New())
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if repo.enrollCalls != 0 {
		t.Fatal("enroll must not run when the mission is missing")
	}
}

func TestEnrollCreatesEnrollment(t *testing.T) {
	missionID, studentID := uuid.New(), uuid.New()
	repo := &fakeRepo{missions: []domain.Mission{{ID: missionID}}}
	svc := NewService(repo, Options{})
	e, err := svc.Enroll(context.Background(), missionID, studentID)
	if err != nil {
		t.Fatal(err)
	}
	if e.MissionID != missionID || e.StudentID != studentID {
		t.Fatalf("enrollment = %+v", e)
	}
	if repo.enrollCalls != 1 {
		t.Fatalf("enroll calls = %d, want 1", repo.enrollCalls)
	}
}
