package domain

import "github.com/google/uuid"

// TrackFamily groups the tracks a student can choose (backend design §4).
type TrackFamily string

// Track families.
const (
	FamilySoftware         TrackFamily = "software"
	FamilyEngineeringOther TrackFamily = "engineering_other"
)

// Valid reports whether f is a known family.
func (f TrackFamily) Valid() bool {
	return f == FamilySoftware || f == FamilyEngineeringOther
}

// PublicationStatus is the state of a track in the catalog.
type PublicationStatus string

// Publication statuses.
const (
	PublicationDraft     PublicationStatus = "draft"
	PublicationPublished PublicationStatus = "published"
	PublicationArchived  PublicationStatus = "archived"
)

// Valid reports whether s is a known publication status.
func (s PublicationStatus) Valid() bool {
	switch s {
	case PublicationDraft, PublicationPublished, PublicationArchived:
		return true
	default:
		return false
	}
}

// Track is one learning track, e.g. Backend.
type Track struct {
	ID       uuid.UUID
	Slug     string
	Name     LocalizedText
	Family   TrackFamily
	Status   PublicationStatus
	Position int
}

// Validate checks the track before it is written.
func (t Track) Validate() error {
	if !ValidSlug(t.Slug) {
		return ErrSlugInvalid
	}
	if !t.Family.Valid() {
		return ErrTrackInvalid
	}
	if !t.Status.Valid() {
		return ErrStatusInvalid
	}
	return t.Name.Validate(MaxTitleLength)
}

// Skill is one capability inside a track.
type Skill struct {
	ID          uuid.UUID
	TrackID     uuid.UUID
	Slug        string
	Name        LocalizedText
	Description LocalizedText
}

// Validate checks the skill before it is written.
func (s Skill) Validate() error {
	if !ValidSlug(s.Slug) {
		return ErrSlugInvalid
	}
	if s.TrackID == uuid.Nil {
		return ErrTrackInvalid
	}
	return s.Name.Validate(MaxTitleLength)
}

// RoleLevel is the seniority of a target job role.
type RoleLevel string

// Role levels.
const (
	LevelJunior RoleLevel = "junior"
	LevelMid    RoleLevel = "mid"
)

// Valid reports whether l is a known role level.
func (l RoleLevel) Valid() bool {
	return l == LevelJunior || l == LevelMid
}

// Required level bounds for a role skill (domain rules §3).
const (
	MinRequiredLevel = 1
	MaxRequiredLevel = 4
	MinSkillWeight   = 1
	MaxSkillWeight   = 5
)

// RoleSkill links a skill to a role with a required level and a weight.
type RoleSkill struct {
	SkillID       uuid.UUID
	RequiredLevel int
	Weight        int
}

// Validate checks one role skill.
func (r RoleSkill) Validate() error {
	if r.SkillID == uuid.Nil ||
		r.RequiredLevel < MinRequiredLevel || r.RequiredLevel > MaxRequiredLevel ||
		r.Weight < MinSkillWeight || r.Weight > MaxSkillWeight {
		return ErrRoleSkillBad
	}
	return nil
}

// JobRole is a target role, e.g. Junior Backend Developer, with its skills.
type JobRole struct {
	ID      uuid.UUID
	TrackID uuid.UUID
	Slug    string
	Name    LocalizedText
	Level   RoleLevel
	Skills  []RoleSkill
}

// Validate checks the role before it is written.
func (j JobRole) Validate() error {
	if !ValidSlug(j.Slug) {
		return ErrSlugInvalid
	}
	if !j.Level.Valid() {
		return ErrLevelInvalid
	}
	if err := j.Name.Validate(MaxTitleLength); err != nil {
		return err
	}
	for _, s := range j.Skills {
		if err := s.Validate(); err != nil {
			return err
		}
	}
	return nil
}
