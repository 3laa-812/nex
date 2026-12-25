package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// Goal is what the student is studying for. It steers roadmap and mission
// recommendations, so the set is closed.
type Goal string

// Study goals (backend design §3).
const (
	GoalInternship        Goal = "internship"
	GoalJob               Goal = "job"
	GoalFreelance         Goal = "freelance"
	GoalGraduationProject Goal = "graduation_project"
	GoalExplore           Goal = "explore"
)

// Valid reports whether g is a known goal.
func (g Goal) Valid() bool {
	switch g {
	case GoalInternship, GoalJob, GoalFreelance, GoalGraduationProject, GoalExplore:
		return true
	default:
		return false
	}
}

// Profile bounds. The database CHECKs enforce the same numbers.
const (
	MinStudyYear      = 1
	MaxStudyYear      = 7
	MinGraduationYear = 2000
	MaxGraduationYear = 2100
	MinWeeklyHours    = 1
	MaxWeeklyHours    = 80
	MaxBioLength      = 1000
	MaxProfileLinks   = 5
	MaxTrackInterests = 10
)

// Link is one external profile link on a student profile.
type Link struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// StudentProfile is the onboarding and profile data of a student.
// Version is the ETag source: a PUT must send the version it read.
type StudentProfile struct {
	UserID         uuid.UUID
	University     *string
	Faculty        *string
	StudyYear      *int
	// GraduationYear answers "where are you now?" for a graduate, who has no
	// study year.
	GraduationYear *int
	Goal           *Goal
	// TargetRoleID is the job role the student aims at (catalog.job_roles.id).
	TargetRoleID   *uuid.UUID
	WeeklyHours    *int
	Bio            *string
	Links          []Link
	TrackInterest  []uuid.UUID
	OnboardingDone bool
	Version        int
	UpdatedAt      time.Time
}

// StudentProfileEdit is a full replacement of the editable fields (PUT).
type StudentProfileEdit struct {
	University     *string
	Faculty        *string
	StudyYear      *int
	GraduationYear *int
	Goal           *Goal
	TargetRoleID   *uuid.UUID
	WeeklyHours    *int
	Bio            *string
	Links          []Link
	TrackInterest  []uuid.UUID
	OnboardingDone bool
}

// Normalize trims the free-text fields and drops empty strings to nil, so
// "  " and "" are stored the same way.
func (e StudentProfileEdit) Normalize() StudentProfileEdit {
	out := e
	out.University = trimPtr(e.University)
	out.Faculty = trimPtr(e.Faculty)
	out.Bio = trimPtr(e.Bio)
	if len(e.Links) == 0 {
		out.Links = nil
	}
	if len(e.TrackInterest) == 0 {
		out.TrackInterest = nil
	}
	return out
}

// Validate checks every field against the documented bounds.
func (e StudentProfileEdit) Validate() error {
	if e.StudyYear != nil && (*e.StudyYear < MinStudyYear || *e.StudyYear > MaxStudyYear) {
		return ErrStudyYearInvalid
	}
	if e.GraduationYear != nil && (*e.GraduationYear < MinGraduationYear || *e.GraduationYear > MaxGraduationYear) {
		return ErrGraduationYearInvalid
	}
	if e.WeeklyHours != nil && (*e.WeeklyHours < MinWeeklyHours || *e.WeeklyHours > MaxWeeklyHours) {
		return ErrWeeklyHoursInvalid
	}
	if e.Goal != nil && !e.Goal.Valid() {
		return ErrGoalInvalid
	}
	if e.Bio != nil && len([]rune(*e.Bio)) > MaxBioLength {
		return ErrBioTooLong
	}
	if len(e.Links) > MaxProfileLinks {
		return ErrBioTooLong
	}
	if len(e.TrackInterest) > MaxTrackInterests {
		return ErrBioTooLong
	}
	for _, l := range e.Links {
		if strings.TrimSpace(l.URL) == "" {
			return ErrBioTooLong
		}
	}
	return nil
}

// OnboardingComplete reports whether the minimum onboarding fields are set.
// The student marks it done explicitly; this is what the app checks first.
func (e StudentProfileEdit) OnboardingComplete() bool {
	return e.University != nil && e.StudyYear != nil && e.Goal != nil
}

// Apply returns the profile with the edit applied. It does not mutate the
// receiver and does not bump Version: the database does that.
func (p StudentProfile) Apply(e StudentProfileEdit) (StudentProfile, error) {
	n := e.Normalize()
	if err := n.Validate(); err != nil {
		return StudentProfile{}, err
	}
	if n.OnboardingDone && !n.OnboardingComplete() {
		return StudentProfile{}, ErrOnboardingIncomplete
	}
	out := p
	out.University = n.University
	out.Faculty = n.Faculty
	out.StudyYear = n.StudyYear
	out.GraduationYear = n.GraduationYear
	out.Goal = n.Goal
	out.TargetRoleID = n.TargetRoleID
	out.WeeklyHours = n.WeeklyHours
	out.Bio = n.Bio
	out.Links = n.Links
	out.TrackInterest = n.TrackInterest
	out.OnboardingDone = n.OnboardingDone
	return out, nil
}

func trimPtr(s *string) *string {
	if s == nil {
		return nil
	}
	t := strings.TrimSpace(*s)
	if t == "" {
		return nil
	}
	return &t
}
