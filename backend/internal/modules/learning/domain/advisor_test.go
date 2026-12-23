package domain

import (
	"testing"

	"github.com/google/uuid"
)

func TestRecommendRoadmapsScoresEveryComponent(t *testing.T) {
	trackID, otherID := uuid.New(), uuid.New()
	rmID := uuid.New()
	base := AdvisorCandidate{
		RoadmapID: rmID, TrackID: trackID, Slug: "backend", Title: "Backend",
		Levels: []string{"beginner", "some"}, Goals: []string{"job", "interview"},
		WeeklyHoursMin: 4, WeeklyHoursIdeal: 10,
	}

	t.Run("track interest full", func(t *testing.T) {
		recs := RecommendRoadmaps(AdvisorRequest{TrackID: &trackID}, []AdvisorCandidate{base})
		if len(recs) != 1 || recs[0].Score != 35 {
			t.Fatalf("recs = %+v, want score 35", recs)
		}
	})
	t.Run("top track half", func(t *testing.T) {
		recs := RecommendRoadmaps(AdvisorRequest{TrackID: &otherID, TopTrackID: &trackID}, []AdvisorCandidate{base})
		if len(recs) != 1 || recs[0].Score != 20 {
			t.Fatalf("recs = %+v, want score 20", recs)
		}
	})
	t.Run("level exact and adjacent", func(t *testing.T) {
		recs := RecommendRoadmaps(AdvisorRequest{Level: "beginner"}, []AdvisorCandidate{base})
		if recs[0].Score != 25 {
			t.Fatalf("exact level score = %d, want 25", recs[0].Score)
		}
		recs = RecommendRoadmaps(AdvisorRequest{Level: "intermediate"}, []AdvisorCandidate{base})
		// intermediate is adjacent to "some" but two steps from beginner; the
		// half score applies because at least one listed level is adjacent.
		if recs[0].Score != 13 {
			t.Fatalf("adjacent level score = %d, want 13", recs[0].Score)
		}
	})
	t.Run("goal match", func(t *testing.T) {
		recs := RecommendRoadmaps(AdvisorRequest{Goals: []string{"JOB"}}, []AdvisorCandidate{base})
		if recs[0].Score != 15 {
			t.Fatalf("goal score = %d, want 15", recs[0].Score)
		}
	})
	t.Run("time proportional", func(t *testing.T) {
		recs := RecommendRoadmaps(AdvisorRequest{WeeklyHours: 7}, []AdvisorCandidate{base})
		if recs[0].Score != 8 { // 15 * (7-4)/(10-4) = 7.5 -> 8
			t.Fatalf("time score = %d, want 8", recs[0].Score)
		}
		recs = RecommendRoadmaps(AdvisorRequest{WeeklyHours: 12}, []AdvisorCandidate{base})
		if recs[0].Score != 15 {
			t.Fatalf("time full score = %d, want 15", recs[0].Score)
		}
	})
	t.Run("enjoyment signals", func(t *testing.T) {
		recs := RecommendRoadmaps(AdvisorRequest{TrackEnjoyment: map[uuid.UUID]float64{trackID: 4}}, []AdvisorCandidate{base})
		if recs[0].Score != 8 {
			t.Fatalf("enjoyment score = %d, want 8", recs[0].Score)
		}
	})
	t.Run("all components", func(t *testing.T) {
		recs := RecommendRoadmaps(AdvisorRequest{
			TrackID: &trackID, Level: "beginner", Goals: []string{"job"},
			WeeklyHours: 10, TrackEnjoyment: map[uuid.UUID]float64{trackID: 5},
		}, []AdvisorCandidate{base})
		if recs[0].Score != 100 || len(recs[0].Reasons) != 5 {
			t.Fatalf("rec = %+v, want score 100 with five reasons", recs[0])
		}
		if recs[0].RoadmapID != rmID {
			t.Fatalf("roadmap id = %s, want %s", recs[0].RoadmapID, rmID)
		}
	})
}

func TestRecommendRoadmapsTopThreeAndFallback(t *testing.T) {
	trackID := uuid.New()
	cands := make([]AdvisorCandidate, 0, 4)
	for i, slug := range []string{"d", "b", "a", "c"} {
		cands = append(cands, AdvisorCandidate{
			RoadmapID: uuid.New(), TrackID: trackID, Slug: slug, Title: slug,
			Levels: []string{"beginner"}, WeeklyHoursIdeal: 5,
		})
		_ = i
	}
	recs := RecommendRoadmaps(AdvisorRequest{TrackID: &trackID, Level: "beginner", WeeklyHours: 5}, cands)
	if len(recs) != 3 {
		t.Fatalf("len = %d, want 3", len(recs))
	}
	if recs[0].Slug != "a" || recs[1].Slug != "b" || recs[2].Slug != "c" {
		t.Fatalf("order = %s %s %s, want a b c", recs[0].Slug, recs[1].Slug, recs[2].Slug)
	}
	fallback := RecommendRoadmaps(AdvisorRequest{}, cands)
	if len(fallback) != 1 || fallback[0].Slug != "a" {
		t.Fatalf("fallback = %+v, want top one with note", fallback)
	}
	if got := fallback[0].Reasons[len(fallback[0].Reasons)-1]; got != "Closest match based on your answers." {
		t.Fatalf("fallback note = %q", got)
	}
	if empty := RecommendRoadmaps(AdvisorRequest{}, nil); len(empty) != 0 {
		t.Fatalf("empty candidates = %+v", empty)
	}
}

func BenchmarkRecommendRoadmaps(b *testing.B) {
	trackID := uuid.New()
	cands := make([]AdvisorCandidate, 0, 20)
	for i := 0; i < 20; i++ {
		cands = append(cands, AdvisorCandidate{
			RoadmapID: uuid.New(), TrackID: trackID, Slug: "r", Title: "Roadmap",
			Levels: []string{"beginner", "some"}, Goals: []string{"job"},
			WeeklyHoursMin: 4, WeeklyHoursIdeal: 10,
		})
	}
	req := AdvisorRequest{TrackID: &trackID, Level: "beginner", Goals: []string{"job"}, WeeklyHours: 8}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = RecommendRoadmaps(req, cands)
	}
}
