// Package domain is the learning entities.
package domain

import (
	"errors"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// TopicStatus is the learner's state for one topic.
type TopicStatus string

// Topic statuses.
const (
	TopicNotStarted TopicStatus = "todo"
	TopicInProgress TopicStatus = "doing"
	TopicDone       TopicStatus = "done"
)

// Valid reports whether the status is known.
func (s TopicStatus) Valid() bool {
	switch s {
	case TopicNotStarted, TopicInProgress, TopicDone:
		return true
	}
	return false
}

// TopicProgress is one learner's progress on one topic of a roadmap.
type TopicProgress struct {
	UserID    uuid.UUID
	RoadmapID uuid.UUID
	TopicID   uuid.UUID
	Status    TopicStatus
	Note      string
	Version   int
	UpdatedAt time.Time
}

// ActivityDay records how many topics a learner completed on a calendar day.
type ActivityDay struct {
	UserID uuid.UUID
	Day    time.Time
	Count  int
}

// AdvisorRequest is the input to the rules-based roadmap advisor.
type AdvisorRequest struct {
	TrackID        *uuid.UUID
	TrackInterests []uuid.UUID
	TopTrackID     *uuid.UUID
	Level          string
	Goals          []string
	WeeklyHours    int
	TrackEnjoyment map[uuid.UUID]float64
}

// AdvisorCandidate is one published roadmap with its advisor metadata.
type AdvisorCandidate struct {
	RoadmapID        uuid.UUID
	TrackID          uuid.UUID
	Slug             string
	Title            string
	Levels           []string
	Goals            []string
	WeeklyHoursMin   int
	WeeklyHoursIdeal int
}

// AdvisorRecommendation is one roadmap suggested to a learner.
type AdvisorRecommendation struct {
	RoadmapID uuid.UUID
	Slug      string
	Title     string
	Score     int
	Reasons   []string
}

// Advisor scoring weights from 05-domain-rules section 4.
const (
	advisorTrackMatch = 35.0
	advisorTopTrack   = 20.0
	advisorLevelFit   = 25.0
	advisorGoalFit    = 15.0
	advisorTimeFit    = 15.0
	advisorFitSignals = 10.0
)

var advisorLevelOrder = map[string]int{"beginner": 0, "some": 1, "intermediate": 2}

// RecommendRoadmaps is the pure rules-based roadmap advisor. It scores each
// candidate, returns the top three above 40, or the closest one with a note
// when none pass.
func RecommendRoadmaps(req AdvisorRequest, candidates []AdvisorCandidate) []AdvisorRecommendation {
	if len(candidates) == 0 {
		return []AdvisorRecommendation{}
	}
	interests := map[uuid.UUID]bool{}
	if req.TrackID != nil {
		interests[*req.TrackID] = true
	}
	for _, id := range req.TrackInterests {
		interests[id] = true
	}
	goalSet := map[string]bool{}
	for _, g := range req.Goals {
		goalSet[strings.ToLower(strings.TrimSpace(g))] = true
	}
	type scored struct {
		rec   AdvisorRecommendation
		score float64
	}
	all := make([]scored, 0, len(candidates))
	for _, c := range candidates {
		var score float64
		reasons := make([]string, 0, 5)
		// Track match.
		if interests[c.TrackID] {
			score += advisorTrackMatch
			reasons = append(reasons, "Matches your track interest.")
		} else if req.TopTrackID != nil && *req.TopTrackID == c.TrackID {
			score += advisorTopTrack
			reasons = append(reasons, "Matches your top career fit track.")
		}
		// Level fit.
		level := strings.ToLower(strings.TrimSpace(req.Level))
		if level != "" {
			if containsString(c.Levels, level) {
				score += advisorLevelFit
				reasons = append(reasons, "Fits your "+level+" level.")
			} else if adjacentLevel(level, c.Levels) {
				score += advisorLevelFit / 2
				reasons = append(reasons, "Close to your "+level+" level.")
			}
		}
		// Goal fit.
		for _, g := range c.Goals {
			if goalSet[strings.ToLower(strings.TrimSpace(g))] {
				score += advisorGoalFit
				reasons = append(reasons, "Matches your goal: "+g+".")
				break
			}
		}
		// Time fit.
		if req.WeeklyHours > 0 && (c.WeeklyHoursIdeal > 0 || c.WeeklyHoursMin > 0) {
			var fit float64
			switch {
			case c.WeeklyHoursIdeal > 0 && req.WeeklyHours >= c.WeeklyHoursIdeal:
				fit = advisorTimeFit
			case c.WeeklyHoursIdeal > c.WeeklyHoursMin && req.WeeklyHours > c.WeeklyHoursMin:
				fit = advisorTimeFit * float64(req.WeeklyHours-c.WeeklyHoursMin) / float64(c.WeeklyHoursIdeal-c.WeeklyHoursMin)
			case c.WeeklyHoursIdeal == c.WeeklyHoursMin && req.WeeklyHours >= c.WeeklyHoursMin && c.WeeklyHoursMin > 0:
				fit = advisorTimeFit
			}
			if fit > 0 {
				score += fit
				reasons = append(reasons, "Fits your weekly time budget.")
			}
		}
		// Fit signals from simulation enjoyment in this track.
		if avg := req.TrackEnjoyment[c.TrackID]; avg > 0 {
			if avg > 5 {
				avg = 5
			}
			score += avg / 5 * advisorFitSignals
			reasons = append(reasons, "Your simulation runs in this track were enjoyable.")
		}
		all = append(all, scored{
			rec: AdvisorRecommendation{
				RoadmapID: c.RoadmapID, Slug: c.Slug, Title: c.Title,
				Score: int(math.Round(score)), Reasons: reasons,
			},
			score: score,
		})
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].rec.Slug < all[j].rec.Slug
	})
	out := make([]AdvisorRecommendation, 0, 3)
	for _, s := range all {
		if s.score > 40 {
			out = append(out, s.rec)
			if len(out) == 3 {
				break
			}
		}
	}
	if len(out) == 0 {
		top := all[0].rec
		top.Reasons = append(append([]string{}, top.Reasons...), "Closest match based on your answers.")
		return []AdvisorRecommendation{top}
	}
	return out
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if strings.ToLower(item) == target {
			return true
		}
	}
	return false
}

func adjacentLevel(level string, levels []string) bool {
	want, ok := advisorLevelOrder[level]
	if !ok {
		return false
	}
	for _, l := range levels {
		if have, ok := advisorLevelOrder[strings.ToLower(l)]; ok {
			diff := have - want
			if diff == 1 || diff == -1 {
				return true
			}
		}
	}
	return false
}

// SkillSource identifies where a skill state row came from.
type SkillSource string

const (
	// SkillSourceRoadmap means the state came from roadmap progress.
	SkillSourceRoadmap SkillSource = "roadmap"
	// SkillSourceEvidence means the state came from evidence.
	SkillSourceEvidence SkillSource = "evidence"
)

// SkillState is one learner's derived level for one skill.
type SkillState struct {
	UserID     uuid.UUID
	SkillID    uuid.UUID
	Level      int
	Confidence float64
	Source     SkillSource
	UpdatedAt  time.Time
}

// ConfidenceValue maps a confidence band to a numeric value.
func ConfidenceValue(band string) (float64, bool) {
	switch band {
	case "high":
		return 1.0, true
	case "medium":
		return 0.5, true
	case "low":
		return 0.25, true
	}
	return 0, false
}

// ErrRoleNotFound is returned when a job role cannot be found.
var ErrRoleNotFound = errors.New("learning: role not found")

// GapItem is one skill's gap for a target role.
type GapItem struct {
	SkillID       uuid.UUID
	RequiredLevel int
	CurrentLevel  int
	Gap           int
}

// GapReport is the gap between a learner's skills and a target role.
type GapReport struct {
	RoleID uuid.UUID
	Items  []GapItem
}

// RoleSkillRequirement is one skill required by a target role.
type RoleSkillRequirement struct {
	SkillID       uuid.UUID
	RequiredLevel int
}

// RoleRequirements is the set of skills required by a target role.
type RoleRequirements struct {
	RoleID uuid.UUID
	Skills []RoleSkillRequirement
}

// ActivitySummary is the composed activity view.
type ActivitySummary struct {
	CurrentStreak int
	LongestStreak int
	Days          []ActivityDay
}

// MentoringSession is a compact upcoming mentoring booking for the dashboard.
type MentoringSession struct {
	ID         uuid.UUID
	MentorID   uuid.UUID
	StudentID  uuid.UUID
	Start      time.Time
	End        time.Time
	Kind       string
	State      string
	MeetingURL *string
}

// MentoringActionItem is a compact open action item for the dashboard.
type MentoringActionItem struct {
	ID        uuid.UUID
	BookingID uuid.UUID
	Title     string
	State     string
	DueAt     *time.Time
	CreatedAt time.Time
}

// Dashboard is the composed learning dashboard.
type Dashboard struct {
	Activity          ActivitySummary
	Skills            []SkillState
	Recommendations   []AdvisorRecommendation
	UpcomingMentoring []MentoringSession
	OpenActionItems   []MentoringActionItem
}
