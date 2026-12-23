// Package domain is the sim entities and rules.
package domain

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// MinimumCareerFitRuns is the number of completed runs with reflections needed
// before a Career Fit Report is produced (docs/BE/05-domain-rules.md section 5).
const MinimumCareerFitRuns = 3

// CareerFitReportVersion is the schema version of career_fit.updated.
const CareerFitReportVersion = 1

// LocalizedText is a map of locale to text.
type LocalizedText map[string]string

// Option is one choice in a simulation step.
type Option struct {
	ID    string        `json:"id"`
	Label LocalizedText `json:"label"`
}

// Step is one scripted step of a simulation.
type Step struct {
	ID           uuid.UUID             `json:"id"`
	SimulationID uuid.UUID             `json:"simulationId"`
	Position     int                   `json:"position"`
	Prompt       LocalizedText         `json:"prompt"`
	Options      []Option              `json:"options"`
	SkillWeights map[uuid.UUID]float64 `json:"skillWeights,omitempty"`
	// Terminal marks a step that ends the script.
	Terminal bool `json:"terminal,omitempty"`
	// Next maps option id to the next step id. Options without an entry go to
	// the next step by position. Empty key is the default transition.
	Next map[string]uuid.UUID `json:"-"`
}

// Simulation is a scripted simulation.
type Simulation struct {
	ID          uuid.UUID     `json:"id"`
	Slug        string        `json:"slug"`
	TrackID     *uuid.UUID    `json:"trackId,omitempty"`
	Title       LocalizedText `json:"title"`
	Summary     LocalizedText `json:"summary"`
	Status      string        `json:"status"`
	Version     int           `json:"version"`
	Situation   string        `json:"situation"`
	Difficulty  int           `json:"difficulty"`
	DurationMin int           `json:"durationMin"`
	SkillIDs    []uuid.UUID   `json:"skillIds"`
	Steps       []Step        `json:"-"`
}

// ValidateScript checks that the step graph is well formed: first step exists,
// every transition targets a known step, every non-terminal option leads
// somewhere, all steps are reachable, and at least one terminal step is
// reachable.
func (s Simulation) ValidateScript() error {
	if len(s.Steps) == 0 {
		return fmt.Errorf("%w: no steps", ErrScriptInvalid)
	}
	byID := make(map[uuid.UUID]Step, len(s.Steps))
	positions := map[int]bool{}
	for _, st := range s.Steps {
		if st.ID == uuid.Nil {
			return fmt.Errorf("%w: step id is empty", ErrScriptInvalid)
		}
		if _, dup := byID[st.ID]; dup {
			return fmt.Errorf("%w: duplicate step id %s", ErrScriptInvalid, st.ID)
		}
		if positions[st.Position] {
			return fmt.Errorf("%w: duplicate position %d", ErrScriptInvalid, st.Position)
		}
		positions[st.Position] = true
		if len(st.Options) == 0 {
			return fmt.Errorf("%w: step %s has no options", ErrScriptInvalid, st.ID)
		}
		optIDs := map[string]bool{}
		for _, o := range st.Options {
			if strings.TrimSpace(o.ID) == "" {
				return fmt.Errorf("%w: step %s has an empty option", ErrScriptInvalid, st.ID)
			}
			if optIDs[o.ID] {
				return fmt.Errorf("%w: step %s repeats option %s", ErrScriptInvalid, st.ID, o.ID)
			}
			optIDs[o.ID] = true
		}
		byID[st.ID] = st
	}
	ordered := make([]Step, len(s.Steps))
	copy(ordered, s.Steps)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Position < ordered[j].Position })
	resolve := func(st Step, option string) (uuid.UUID, bool) {
		if next, ok := st.Next[option]; ok && next != uuid.Nil {
			return next, true
		}
		if option != "" {
			if next, ok := st.Next[""]; ok && next != uuid.Nil {
				return next, true
			}
		}
		if st.Terminal {
			return uuid.Nil, false
		}
		for _, candidate := range ordered {
			if candidate.Position > st.Position {
				return candidate.ID, true
			}
		}
		return uuid.Nil, false
	}
	for _, st := range s.Steps {
		if st.Terminal && len(st.Next) > 0 {
			return fmt.Errorf("%w: terminal step %s has transitions", ErrScriptInvalid, st.ID)
		}
		for _, next := range st.Next {
			if _, ok := byID[next]; !ok {
				return fmt.Errorf("%w: step %s points to unknown step %s", ErrScriptInvalid, st.ID, next)
			}
		}
		if st.Terminal {
			continue
		}
		for _, o := range st.Options {
			next, ok := resolve(st, o.ID)
			if !ok {
				return fmt.Errorf("%w: step %s option %s has no next step", ErrScriptInvalid, st.ID, o.ID)
			}
			if _, ok := byID[next]; !ok {
				return fmt.Errorf("%w: step %s points to unknown step %s", ErrScriptInvalid, st.ID, next)
			}
		}
	}
	first := ordered[0]
	reached := map[uuid.UUID]bool{}
	terminalReached := false
	stack := []uuid.UUID{first.ID}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if reached[id] {
			continue
		}
		reached[id] = true
		st := byID[id]
		if st.Terminal {
			terminalReached = true
		}
		for _, o := range st.Options {
			if next, ok := resolve(st, o.ID); ok {
				stack = append(stack, next)
			}
		}
	}
	if len(reached) != len(s.Steps) {
		return fmt.Errorf("%w: %d steps are unreachable", ErrScriptInvalid, len(s.Steps)-len(reached))
	}
	if !terminalReached {
		return fmt.Errorf("%w: no terminal step is reachable", ErrScriptInvalid)
	}
	return nil
}

// NextStepAfter returns the step id that follows the last answered step in
// the script, or the first step when no step was answered yet. It returns
// ErrStepOutOfOrder when no transition exists (for example after a terminal
// step).
func (s Simulation) NextStepAfter(lastStepID uuid.UUID, lastChoice string) (Step, error) {
	if len(s.Steps) == 0 {
		return Step{}, ErrStepNotFound
	}
	ordered := make([]Step, len(s.Steps))
	copy(ordered, s.Steps)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Position < ordered[j].Position })
	if lastStepID == uuid.Nil {
		return ordered[0], nil
	}
	var last *Step
	for i := range ordered {
		if ordered[i].ID == lastStepID {
			last = &ordered[i]
			break
		}
	}
	if last == nil {
		return Step{}, ErrStepNotFound
	}
	if last.Terminal {
		return Step{}, ErrStepOutOfOrder
	}
	if next, ok := last.Next[lastChoice]; ok && next != uuid.Nil {
		for _, st := range ordered {
			if st.ID == next {
				return st, nil
			}
		}
		return Step{}, ErrStepNotFound
	}
	if lastChoice != "" {
		if next, ok := last.Next[""]; ok && next != uuid.Nil {
			for _, st := range ordered {
				if st.ID == next {
					return st, nil
				}
			}
			return Step{}, ErrStepNotFound
		}
	}
	for _, st := range ordered {
		if st.Position > last.Position {
			return st, nil
		}
	}
	return Step{}, ErrStepOutOfOrder
}

// FindStep returns the step with id.
func (s Simulation) FindStep(id uuid.UUID) (Step, bool) {
	for _, st := range s.Steps {
		if st.ID == id {
			return st, true
		}
	}
	return Step{}, false
}

// IsTerminalStep reports whether id is a terminal step of the script.
func (s Simulation) IsTerminalStep(id uuid.UUID) bool {
	st, ok := s.FindStep(id)
	return ok && st.Terminal
}

// RunStatus is the state of a simulation run.
type RunStatus string

// Run statuses.
const (
	RunInProgress RunStatus = "in_progress"
	RunCompleted  RunStatus = "completed"
	RunAbandoned  RunStatus = "abandoned"
)

// Run is one user's execution of a simulation.
type Run struct {
	ID           uuid.UUID  `json:"id"`
	UserID       uuid.UUID  `json:"userId"`
	SimulationID uuid.UUID  `json:"simulationId"`
	SimVersion   int        `json:"simVersion"`
	Status       RunStatus  `json:"status"`
	Score        int        `json:"score"`
	StartedAt    time.Time  `json:"startedAt"`
	CompletedAt  *time.Time `json:"completedAt,omitempty"`
}

// RunStep records one step choice in a run.
type RunStep struct {
	ID        uuid.UUID      `json:"id"`
	RunID     uuid.UUID      `json:"runId"`
	StepID    uuid.UUID      `json:"stepId"`
	StepKey   string         `json:"stepKey"`
	Choice    string         `json:"choice"`
	Result    map[string]any `json:"result,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
}

// Reflection is the one post-run reflection (docs/BE/03-database.md sim).
type Reflection struct {
	RunID     uuid.UUID `json:"runId"`
	Enjoyed   int       `json:"enjoyed"`
	Stress    int       `json:"stress"`
	RepeatIt  bool      `json:"repeatIt"`
	Note      *string   `json:"note,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// Validate checks the reflection ranges.
func (r Reflection) Validate() error {
	if r.RunID == uuid.Nil {
		return errors.New("runId is required")
	}
	if r.Enjoyed < 1 || r.Enjoyed > 5 {
		return errors.New("enjoyed must be between 1 and 5")
	}
	if r.Stress < 1 || r.Stress > 5 {
		return errors.New("stress must be between 1 and 5")
	}
	return nil
}

// CareerFitTrack is one ranked track in the Career Fit Report.
type CareerFitTrack struct {
	TrackID uuid.UUID `json:"trackId"`
	Score   float64   `json:"score"`
}

// CareerFitSituation is one situation type with its averages.
type CareerFitSituation struct {
	Situation  string  `json:"situation"`
	AvgEnjoyed float64 `json:"avgEnjoyed"`
	AvgStress  float64 `json:"avgStress"`
}

// CareerFit is the rules-based report from docs/BE/05-domain-rules.md section 5.
type CareerFit struct {
	Ready               bool                 `json:"ready"`
	RunsNeeded          int                  `json:"runsNeeded,omitempty"`
	BasedOnRuns         int                  `json:"basedOnRuns"`
	Note                string               `json:"note,omitempty"`
	Tracks              []CareerFitTrack     `json:"tracks,omitempty"`
	Situations          []CareerFitSituation `json:"situations,omitempty"`
	LikedSituations     []string             `json:"likedSituations,omitempty"`
	StressfulSituations []string             `json:"stressfulSituations,omitempty"`
}

// ReflectedRun is a completed run joined with its reflection and simulation
// metadata, the input to the Career Fit Report.
type ReflectedRun struct {
	Run        Run
	TrackID    *uuid.UUID
	Situation  string
	Reflection Reflection
}

// BuildCareerFit computes the Career Fit Report. It is pure so it can be
// tested at the boundaries and benchmarked without a database.
func BuildCareerFit(runs []ReflectedRun) CareerFit {
	n := len(runs)
	if n < MinimumCareerFitRuns {
		return CareerFit{Ready: false, RunsNeeded: MinimumCareerFitRuns - n, BasedOnRuns: n}
	}
	type accumulator struct {
		enjoyed, stress, repeats float64
		count                    float64
	}
	trackAcc := map[uuid.UUID]*accumulator{}
	type sitAcc struct {
		enjoyed, stress float64
		count           float64
	}
	sitAccMap := map[string]*sitAcc{}
	for _, rr := range runs {
		if rr.TrackID != nil {
			a := trackAcc[*rr.TrackID]
			if a == nil {
				a = &accumulator{}
				trackAcc[*rr.TrackID] = a
			}
			a.enjoyed += float64(rr.Reflection.Enjoyed)
			a.stress += float64(rr.Reflection.Stress)
			if rr.Reflection.RepeatIt {
				a.repeats++
			}
			a.count++
		}
		situation := strings.TrimSpace(rr.Situation)
		if situation != "" {
			sa := sitAccMap[situation]
			if sa == nil {
				sa = &sitAcc{}
				sitAccMap[situation] = sa
			}
			sa.enjoyed += float64(rr.Reflection.Enjoyed)
			sa.stress += float64(rr.Reflection.Stress)
			sa.count++
		}
	}
	tracks := make([]CareerFitTrack, 0, len(trackAcc))
	for id, a := range trackAcc {
		avgEnjoyed := a.enjoyed / a.count
		avgStress := a.stress / a.count
		repeatRatio := a.repeats / a.count
		fit := avgEnjoyed - 0.5*avgStress + 0.5*repeatRatio*5
		tracks = append(tracks, CareerFitTrack{TrackID: id, Score: round2(fit)})
	}
	sort.Slice(tracks, func(i, j int) bool {
		if tracks[i].Score != tracks[j].Score {
			return tracks[i].Score > tracks[j].Score
		}
		return tracks[i].TrackID.String() < tracks[j].TrackID.String()
	})
	situations := make([]CareerFitSituation, 0, len(sitAccMap))
	liked := make([]string, 0, len(sitAccMap))
	stressful := make([]string, 0, len(sitAccMap))
	for name, a := range sitAccMap {
		avgEnjoyed := round2(a.enjoyed / a.count)
		avgStress := round2(a.stress / a.count)
		situations = append(situations, CareerFitSituation{
			Situation: name, AvgEnjoyed: avgEnjoyed, AvgStress: avgStress,
		})
		if avgEnjoyed >= 4 {
			liked = append(liked, name)
		}
		if avgStress >= 4 {
			stressful = append(stressful, name)
		}
	}
	sort.Slice(situations, func(i, j int) bool { return situations[i].Situation < situations[j].Situation })
	sort.Strings(liked)
	sort.Strings(stressful)
	return CareerFit{
		Ready: true, BasedOnRuns: n,
		Note:                fmt.Sprintf("This is a suggestion based on %d experiences.", n),
		Tracks:              tracks,
		Situations:          situations,
		LikedSituations:     liked,
		StressfulSituations: stressful,
	}
}

// RunScore returns the server-side score of a run: the summed skill weights of
// the steps the student answered. The client never receives the weights.
func RunScore(sim Simulation, answeredStepIDs map[uuid.UUID]bool) int {
	total := 0.0
	for _, st := range sim.Steps {
		if !answeredStepIDs[st.ID] {
			continue
		}
		for _, w := range st.SkillWeights {
			total += w
		}
	}
	return int(math.Round(total))
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
