package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// ApplicationState is the review state of a mentor application.
type ApplicationState string

// Mentor application states (domain rules §2): submitted -> approved | rejected.
const (
	ApplicationSubmitted ApplicationState = "submitted"
	ApplicationApproved  ApplicationState = "approved"
	ApplicationRejected  ApplicationState = "rejected"
)

// Valid reports whether s is a known state.
func (s ApplicationState) Valid() bool {
	switch s {
	case ApplicationSubmitted, ApplicationApproved, ApplicationRejected:
		return true
	default:
		return false
	}
}

// IsDecided reports whether the application has left the queue.
func (s ApplicationState) IsDecided() bool {
	return s == ApplicationApproved || s == ApplicationRejected
}

// ApplicationPayload is the evidence a mentor submits. It is stored verbatim so
// a decision can be audited against what the applicant actually sent.
type ApplicationPayload struct {
	Kind            MentorKind `json:"kind"`
	Headline        string     `json:"headline"`
	Bio             *string    `json:"bio,omitempty"`
	YearsExperience *int       `json:"yearsExperience,omitempty"`
	Level           *string    `json:"level,omitempty"`
	Company         *string    `json:"company,omitempty"`
	TrackIDs        []string   `json:"trackIds,omitempty"`
	// Topics are the courses or topics an academic mentor can support. An
	// academic application needs at least one (domain rules §2).
	Topics []string `json:"topics,omitempty"`
	// ProofLinks are portfolio, GitHub, LinkedIn or university pages.
	ProofLinks []string `json:"proofLinks,omitempty"`
}

// Validate checks the kind-specific requirements before the application is
// queued, so an admin never reviews an application that cannot be approved.
func (p ApplicationPayload) Validate() error {
	if !p.Kind.Valid() {
		return ErrMentorKindInvalid
	}
	headline := strings.TrimSpace(p.Headline)
	if headline == "" || len([]rune(headline)) > MaxHeadlineLength {
		return ErrHeadlineInvalid
	}
	if p.Kind == MentorCareer {
		if p.Level == nil || p.YearsExperience == nil {
			return ErrCareerFieldsMissing
		}
		if !MentorLevel(*p.Level).Valid() {
			return ErrMentorLevelInvalid
		}
	}
	if p.Kind.IsAcademic() && len(dedupeTrimmed(p.Topics)) == 0 {
		return ErrAcademicProofMissing
	}
	return nil
}

// MentorApplication is one submission and its decision.
type MentorApplication struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Payload    ApplicationPayload
	State      ApplicationState
	ReviewedBy *uuid.UUID
	ReviewedAt *time.Time
	Reason     *string
	CreatedAt  time.Time
}

// Decision is an admin's verdict. A rejection always carries a reason.
type Decision struct {
	Approve bool
	Reason  string
}

// Validate checks a decision.
func (d Decision) Validate() error {
	if !d.Approve && strings.TrimSpace(d.Reason) == "" {
		return ErrRejectionNeedsCause
	}
	return nil
}

// State returns the state this decision produces.
func (d Decision) State() ApplicationState {
	if d.Approve {
		return ApplicationApproved
	}
	return ApplicationRejected
}

// Decide returns the application with the decision applied. It refuses to
// decide twice, which is what makes two racing admins produce one outcome.
func (a MentorApplication) Decide(d Decision, reviewer uuid.UUID, now time.Time) (MentorApplication, error) {
	if a.State.IsDecided() {
		return MentorApplication{}, ErrApplicationDecided
	}
	if err := d.Validate(); err != nil {
		return MentorApplication{}, err
	}
	out := a
	out.State = d.State()
	out.ReviewedBy = &reviewer
	at := now.UTC()
	out.ReviewedAt = &at
	if reason := strings.TrimSpace(d.Reason); reason != "" {
		out.Reason = &reason
	} else {
		out.Reason = nil
	}
	return out, nil
}

// CanApply reports whether a user may submit a new application. An application
// already in the queue blocks a second one; a decided one does not.
func CanApply(latest *MentorApplication) error {
	if latest != nil && latest.State == ApplicationSubmitted {
		return ErrApplicationDecided
	}
	return nil
}
