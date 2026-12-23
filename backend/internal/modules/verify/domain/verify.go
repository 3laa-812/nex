// Package domain holds the verify entities and rules (05-domain-rules §7).
// No I/O. Capacity is claimed by a guarded SQL counter; the pure ordering and
// validation rules live here so they can be table-tested.
package domain

import (
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
)

// ReviewerKind is a verify.reviewers.kind / assignments.reviewer_kind value.
type ReviewerKind string

// Reviewer kinds.
const (
	KindMentor  ReviewerKind = "mentor"
	KindPeer    ReviewerKind = "peer"
	KindCompany ReviewerKind = "company"
)

// Valid reports whether k is one of the reviewer kinds.
func (k ReviewerKind) Valid() bool {
	switch k {
	case KindMentor, KindPeer, KindCompany:
		return true
	}
	return false
}

// AssignmentState is a verify.assignments.state value.
type AssignmentState string

// Assignment states.
const (
	AssignmentAssigned  AssignmentState = "assigned"
	AssignmentCompleted AssignmentState = "completed"
	AssignmentDeclined  AssignmentState = "declined"
	AssignmentExpired   AssignmentState = "expired"
)

// Tunable values (05-domain-rules §14).
const (
	// DefaultWeeklyCap is the default number of reviews one reviewer can take
	// in a week.
	DefaultWeeklyCap = 5
	// MaxWeeklyCap is the upper bound the check constraint allows.
	MaxWeeklyCap = 50
	// ReviewDueDays is how long an assignment may stay unfinished.
	ReviewDueDays = 5 * 24 * time.Hour
	// ConflictWindowDays is the booking conflict window in days.
	ConflictWindowDays = 30
)

// Errors returned by the verify domain and store.
var (
	ErrWeeklyCapInvalid       = errors.New("verify: weekly cap must be between 0 and 50")
	ErrReviewerKindInvalid    = errors.New("verify: reviewer kind is not allowed")
	ErrAssignmentExists       = errors.New("verify: submission already has an active assignment")
	ErrSubmissionNotReady     = errors.New("verify: submission is not waiting for review")
	ErrAssignmentNotFound     = errors.New("verify: assignment not found")
	ErrAssignmentStateInvalid = errors.New("verify: assignment state is not allowed")
)

// Reviewer is a verify.reviewers row.
type Reviewer struct {
	UserID    uuid.UUID
	SkillIDs  []uuid.UUID
	WeeklyCap int
	Active    bool
	Kind      ReviewerKind
}

// Assignment is a verify.assignments row.
type Assignment struct {
	ID           uuid.UUID
	SubmissionID uuid.UUID
	ReviewerID   uuid.UUID
	ReviewerKind ReviewerKind
	State        AssignmentState
	AssignedAt   time.Time
	DueAt        time.Time
}

// Candidate is one active reviewer with current-week capacity. The app
// filters conflicts and the domain orders the remaining candidates.
type Candidate struct {
	UserID         uuid.UUID
	SkillIDs       []uuid.UUID
	Kind           ReviewerKind
	MaxReviews     int
	Assigned       int
	LastAssignedAt time.Time
}

// ValidateSettings checks the reviewer settings input.
func ValidateSettings(weeklyCap int) error {
	if weeklyCap < 0 || weeklyCap > MaxWeeklyCap {
		return fmt.Errorf("%w: got %d", ErrWeeklyCapInvalid, weeklyCap)
	}
	return nil
}

// DeduplicateIDs returns a copy of ids without duplicates and without the
// nil UUID, preserving the first-seen order.
func DeduplicateIDs(ids []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// WeekStart returns the Monday 00:00 UTC date of the ISO week containing t.
// Capacity rows are keyed by this date.
func WeekStart(t time.Time) time.Time {
	u := t.UTC()
	day := time.Date(u.Year(), u.Month(), u.Day(), 0, 0, 0, 0, time.UTC)
	// Go Sunday = 0; shift so Monday = 0.
	offset := (int(day.Weekday()) + 6) % 7
	return day.AddDate(0, 0, -offset)
}

// DueAt returns the assignment due time: now + 5 days.
func DueAt(now time.Time) time.Time {
	return now.UTC().Add(ReviewDueDays)
}

// OrderCandidates removes excluded and full candidates and sorts the rest by
// lowest assigned/max_reviews this week, then earliest last assignment, then
// user id for a deterministic tie break.
func OrderCandidates(candidates []Candidate, exclude map[uuid.UUID]struct{}) []Candidate {
	out := make([]Candidate, 0, len(candidates))
	for _, c := range candidates {
		if c.MaxReviews <= 0 || c.Assigned >= c.MaxReviews {
			continue
		}
		if _, skip := exclude[c.UserID]; skip {
			continue
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		// Compare assigned/max_reviews without floats.
		left := int64(a.Assigned) * int64(b.MaxReviews)
		right := int64(b.Assigned) * int64(a.MaxReviews)
		if left != right {
			return left < right
		}
		if !a.LastAssignedAt.Equal(b.LastAssignedAt) {
			return a.LastAssignedAt.Before(b.LastAssignedAt)
		}
		return a.UserID.String() < b.UserID.String()
	})
	return out
}
