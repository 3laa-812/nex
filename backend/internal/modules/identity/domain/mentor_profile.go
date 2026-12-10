package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

// MentorKind is how a mentor qualifies. Academic kinds are ranked by their
// university position; career mentors by industry experience.
type MentorKind string

// Mentor kinds (domain rules §2).
const (
	MentorAcademicAssistant MentorKind = "academic_assistant"
	MentorAcademicDoctor    MentorKind = "academic_doctor"
	MentorAcademicTop       MentorKind = "academic_top_student"
	MentorCareer            MentorKind = "career"
)

// Valid reports whether k is a known kind.
func (k MentorKind) Valid() bool {
	switch k {
	case MentorAcademicAssistant, MentorAcademicDoctor, MentorAcademicTop, MentorCareer:
		return true
	default:
		return false
	}
}

// IsAcademic reports whether k is one of the university kinds.
func (k MentorKind) IsAcademic() bool {
	switch k {
	case MentorAcademicAssistant, MentorAcademicDoctor, MentorAcademicTop:
		return true
	default:
		return false
	}
}

// MentorLevel is a career mentor's seniority.
type MentorLevel string

// Career levels.
const (
	LevelMid    MentorLevel = "mid"
	LevelSenior MentorLevel = "senior"
)

// Valid reports whether l is a known level.
func (l MentorLevel) Valid() bool { return l == LevelMid || l == LevelSenior }

// MentorStatus is the review state of a mentor profile.
type MentorStatus string

// Mentor profile states. Only an admin decision moves a profile out of pending.
const (
	MentorPending   MentorStatus = "pending"
	MentorApproved  MentorStatus = "approved"
	MentorRejected  MentorStatus = "rejected"
	MentorSuspended MentorStatus = "suspended"
)

// Valid reports whether s is a known mentor status.
func (s MentorStatus) Valid() bool {
	switch s {
	case MentorPending, MentorApproved, MentorRejected, MentorSuspended:
		return true
	default:
		return false
	}
}

// VerificationLevel is how the mentor's identity was checked. It is displayed
// and filtered on; it changes no behaviour in the MVP.
type VerificationLevel string

// Verification levels (domain rules §2).
const (
	VerificationEmail        VerificationLevel = "email"
	VerificationUniversity   VerificationLevel = "university"
	VerificationProfessional VerificationLevel = "professional"
)

// Valid reports whether v is a known verification level.
func (v VerificationLevel) Valid() bool {
	switch v {
	case VerificationEmail, VerificationUniversity, VerificationProfessional:
		return true
	default:
		return false
	}
}

// Mentor profile bounds. The database CHECKs enforce the same numbers.
const (
	MaxHeadlineLength     = 120
	MinSessionsPerWeek    = 1
	MaxSessionsPerWeek    = 40
	MaxYearsExperience    = 60
	MaxMentorTopics       = 20
	DefaultSessionsPerWee = 5
)

// MentorProfile is a mentor's public and private profile.
// Version is the ETag source for PUT /v1/me/mentor-profile.
type MentorProfile struct {
	UserID             uuid.UUID
	Kind               MentorKind
	Headline           string
	Bio                *string
	YearsExperience    *int
	Level              *MentorLevel
	Company            *string
	HideCompany        bool
	TrackIDs           []uuid.UUID
	Topics             []string
	Languages          []string
	VerificationLevel  VerificationLevel
	Status             MentorStatus
	MaxSessionsPerWeek int
	Version            int
	UpdatedAt          time.Time
}

// MentorProfileEdit is a full replacement of the mentor-editable fields.
// Status and VerificationLevel are absent on purpose: only an admin sets them.
type MentorProfileEdit struct {
	Kind               MentorKind
	Headline           string
	Bio                *string
	YearsExperience    *int
	Level              *MentorLevel
	Company            *string
	HideCompany        bool
	TrackIDs           []uuid.UUID
	Topics             []string
	Languages          []string
	MaxSessionsPerWeek int
}

// Normalize trims text and de-duplicates the list fields.
func (e MentorProfileEdit) Normalize() MentorProfileEdit {
	out := e
	out.Headline = strings.TrimSpace(e.Headline)
	out.Bio = trimPtr(e.Bio)
	out.Company = trimPtr(e.Company)
	out.Topics = dedupeTrimmed(e.Topics)
	out.Languages = dedupeTrimmed(e.Languages)
	if len(e.TrackIDs) == 0 {
		out.TrackIDs = nil
	}
	if out.MaxSessionsPerWeek == 0 {
		out.MaxSessionsPerWeek = DefaultSessionsPerWee
	}
	return out
}

// Validate checks the kind-specific rules of domain §2: a career mentor needs a
// level and years of experience, an academic mentor needs at least one topic.
func (e MentorProfileEdit) Validate() error {
	if !e.Kind.Valid() {
		return ErrMentorKindInvalid
	}
	headline := strings.TrimSpace(e.Headline)
	if headline == "" || len([]rune(headline)) > MaxHeadlineLength {
		return ErrHeadlineInvalid
	}
	if e.Bio != nil && len([]rune(*e.Bio)) > MaxBioLength {
		return ErrBioTooLong
	}
	if e.MaxSessionsPerWeek < MinSessionsPerWeek || e.MaxSessionsPerWeek > MaxSessionsPerWeek {
		return ErrSessionsInvalid
	}
	if e.Level != nil && !e.Level.Valid() {
		return ErrMentorLevelInvalid
	}
	if e.YearsExperience != nil && (*e.YearsExperience < 0 || *e.YearsExperience > MaxYearsExperience) {
		return ErrCareerFieldsMissing
	}
	if len(e.Topics) > MaxMentorTopics {
		return ErrAcademicProofMissing
	}
	switch {
	case e.Kind == MentorCareer:
		if e.Level == nil || e.YearsExperience == nil {
			return ErrCareerFieldsMissing
		}
	case e.Kind.IsAcademic():
		if len(dedupeTrimmed(e.Topics)) == 0 {
			return ErrAcademicProofMissing
		}
	}
	return nil
}

// Apply returns the profile with the edit applied. It keeps the review state and
// verification level, which the mentor cannot change.
func (p MentorProfile) Apply(e MentorProfileEdit) (MentorProfile, error) {
	n := e.Normalize()
	if err := n.Validate(); err != nil {
		return MentorProfile{}, err
	}
	out := p
	out.Kind = n.Kind
	out.Headline = n.Headline
	out.Bio = n.Bio
	out.YearsExperience = n.YearsExperience
	out.Level = n.Level
	out.Company = n.Company
	out.HideCompany = n.HideCompany
	out.TrackIDs = n.TrackIDs
	out.Topics = n.Topics
	out.Languages = n.Languages
	out.MaxSessionsPerWeek = n.MaxSessionsPerWeek
	return out, nil
}

// PublicCompany returns the company to display. A mentor who hides the company
// still gets a card; the field is simply absent.
func (p MentorProfile) PublicCompany() *string {
	if p.HideCompany {
		return nil
	}
	return p.Company
}

func dedupeTrimmed(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(in))
	out := make([]string, 0, len(in))
	for _, v := range in {
		t := strings.TrimSpace(v)
		if t == "" {
			continue
		}
		if _, dup := seen[t]; dup {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
