package app

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
)

type fakeAdvisorRoadmaps struct{ items []domain.AdvisorCandidate }

func (f fakeAdvisorRoadmaps) AdvisorCandidates(context.Context) ([]domain.AdvisorCandidate, error) {
	return f.items, nil
}

type fakeAdvisorProfile struct {
	tracks []uuid.UUID
	hours  int
	goal   string
}

func (f fakeAdvisorProfile) AdvisorProfile(context.Context, uuid.UUID) ([]uuid.UUID, int, string, error) {
	return f.tracks, f.hours, f.goal, nil
}

type fakeSignals struct {
	top       *uuid.UUID
	enjoyment map[uuid.UUID]float64
}

func (f fakeSignals) CareerFitSignals(context.Context, uuid.UUID) (*uuid.UUID, map[uuid.UUID]float64, error) {
	return f.top, f.enjoyment, nil
}

func TestAdvisorRecommendationsFillsFromProfileAndSignals(t *testing.T) {
	trackID := uuid.New()
	userID := uuid.New()
	roadmapID := uuid.New()
	svc := New(Deps{
		Tx: fakeTx{}, Store: &fakeStore{}, Clock: testClock{},
		Roadmaps: &fakeRoadmaps{}, Roles: &fakeRoles{},
		AdvisorRoadmaps: fakeAdvisorRoadmaps{items: []domain.AdvisorCandidate{{
			RoadmapID: roadmapID, TrackID: trackID, Slug: "backend", Title: "Backend",
			Levels: []string{"beginner"}, Goals: []string{"job"},
			WeeklyHoursMin: 4, WeeklyHoursIdeal: 10,
		}}},
		AdvisorProfile: fakeAdvisorProfile{tracks: []uuid.UUID{trackID}, hours: 10, goal: "job"},
		AdvisorSignals: fakeSignals{enjoyment: map[uuid.UUID]float64{trackID: 5}},
	})
	recs, err := svc.AdvisorRecommendations(context.Background(), userID, domain.AdvisorRequest{Level: "beginner"})
	if err != nil {
		t.Fatalf("AdvisorRecommendations: %v", err)
	}
	if len(recs) != 1 || recs[0].RoadmapID != roadmapID {
		t.Fatalf("recs = %+v", recs)
	}
	if recs[0].Score != 100 {
		t.Fatalf("score = %d, want 100", recs[0].Score)
	}
}
