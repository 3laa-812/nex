package domain

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func testSimulation() Simulation {
	s1, s2, s3 := uuid.New(), uuid.New(), uuid.New()
	return Simulation{
		ID: uuid.New(), Slug: "s", Version: 1,
		Steps: []Step{
			{ID: s1, Position: 1, Options: []Option{{ID: "a"}, {ID: "b"}}, Next: map[string]uuid.UUID{"a": s2, "b": s3}},
			{ID: s2, Position: 2, Terminal: true, Options: []Option{{ID: "x"}}},
			{ID: s3, Position: 3, Terminal: true, Options: []Option{{ID: "y"}}},
		},
	}
}

func TestValidateScriptAndTransitions(t *testing.T) {
	sim := testSimulation()
	if err := sim.ValidateScript(); err != nil {
		t.Fatalf("valid script rejected: %v", err)
	}
	first, err := sim.NextStepAfter(uuid.Nil, "")
	if err != nil || first.Position != 1 {
		t.Fatalf("first step = %+v, err = %v", first, err)
	}
	next, err := sim.NextStepAfter(sim.Steps[0].ID, "a")
	if err != nil || next.Position != 2 || !next.Terminal {
		t.Fatalf("next after a = %+v, err = %v", next, err)
	}
	next, err = sim.NextStepAfter(sim.Steps[0].ID, "b")
	if err != nil || next.Position != 3 {
		t.Fatalf("next after b = %+v, err = %v", next, err)
	}
	if _, err := sim.NextStepAfter(sim.Steps[1].ID, "x"); !errors.Is(err, ErrStepOutOfOrder) {
		t.Fatalf("after terminal err = %v, want ErrStepOutOfOrder", err)
	}

	bad := sim
	bad.Steps = append([]Step{}, sim.Steps...)
	bad.Steps[0].Next = map[string]uuid.UUID{"a": uuid.New(), "b": sim.Steps[2].ID}
	if err := bad.ValidateScript(); !errors.Is(err, ErrScriptInvalid) {
		t.Fatalf("unknown target err = %v, want ErrScriptInvalid", err)
	}
	cyclic := Simulation{ID: uuid.New(), Steps: []Step{
		{ID: uuid.New(), Position: 1, Options: []Option{{ID: "a"}}},
	}}
	cyclic.Steps[0].Next = map[string]uuid.UUID{"a": cyclic.Steps[0].ID}
	if err := cyclic.ValidateScript(); !errors.Is(err, ErrScriptInvalid) {
		t.Fatalf("no terminal err = %v, want ErrScriptInvalid", err)
	}
	unreachable := testSimulation()
	extra := uuid.New()
	unreachable.Steps = append(unreachable.Steps, Step{ID: extra, Position: 4, Terminal: true, Options: []Option{{ID: "z"}}})
	if err := unreachable.ValidateScript(); !errors.Is(err, ErrScriptInvalid) {
		t.Fatalf("unreachable err = %v, want ErrScriptInvalid", err)
	}
}

func TestRunScore(t *testing.T) {
	skill := uuid.New()
	sim := testSimulation()
	for i := range sim.Steps {
		sim.Steps[i].SkillWeights = map[uuid.UUID]float64{skill: 1}
	}
	got := RunScore(sim, map[uuid.UUID]bool{sim.Steps[0].ID: true, sim.Steps[1].ID: true})
	if got != 2 {
		t.Fatalf("score = %d, want 2", got)
	}
}

func TestBuildCareerFitRules(t *testing.T) {
	trackA, trackB := uuid.New(), uuid.New()
	var runs []ReflectedRun
	for i := 0; i < 2; i++ {
		runs = append(runs, ReflectedRun{
			TrackID: &trackA, Situation: "debugging",
			Reflection: Reflection{Enjoyed: 5, Stress: 2, RepeatIt: false},
		})
	}
	early := BuildCareerFit(runs)
	if early.Ready || early.RunsNeeded != 1 || early.BasedOnRuns != 2 {
		t.Fatalf("early fit = %+v", early)
	}
	runs = append(runs, ReflectedRun{
		TrackID: &trackB, Situation: "incident",
		Reflection: Reflection{Enjoyed: 4, Stress: 4, RepeatIt: true},
	})
	fit := BuildCareerFit(runs)
	if !fit.Ready || fit.BasedOnRuns != 3 {
		t.Fatalf("fit = %+v", fit)
	}
	// trackA: 5 - 0.5*2 + 0 = 4. trackB: 4 - 0.5*4 + 0.5*1*5 = 4.5.
	if len(fit.Tracks) != 2 || fit.Tracks[0].TrackID != trackB || fit.Tracks[0].Score != 4.5 || fit.Tracks[1].Score != 4 {
		t.Fatalf("tracks = %+v", fit.Tracks)
	}
	if fit.Note != "This is a suggestion based on 3 experiences." {
		t.Fatalf("note = %q", fit.Note)
	}
	if len(fit.LikedSituations) != 2 || len(fit.StressfulSituations) != 1 || fit.StressfulSituations[0] != "incident" {
		t.Fatalf("situations = %+v liked=%v stressful=%v", fit.Situations, fit.LikedSituations, fit.StressfulSituations)
	}
}

func TestReflectionValidate(t *testing.T) {
	r := Reflection{RunID: uuid.New(), Enjoyed: 3, Stress: 3}
	if err := r.Validate(); err != nil {
		t.Fatalf("valid reflection: %v", err)
	}
	r.Enjoyed = 0
	if err := r.Validate(); err == nil {
		t.Fatal("expected error")
	}
}

func BenchmarkBuildCareerFit(b *testing.B) {
	track := uuid.New()
	runs := make([]ReflectedRun, 0, 20)
	for i := 0; i < 20; i++ {
		runs = append(runs, ReflectedRun{
			Run: Run{ID: uuid.New()}, TrackID: &track, Situation: "debugging",
			Reflection: Reflection{Enjoyed: 4, Stress: 2, RepeatIt: i%2 == 0},
		})
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = BuildCareerFit(runs)
	}
}
