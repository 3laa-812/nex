package domain

import (
	"time"

	"github.com/google/uuid"
)

// RubricStatus is the review state of a rubric version.
type RubricStatus string

// Rubric statuses.
const (
	RubricDraft     RubricStatus = "draft"
	RubricPublished RubricStatus = "published"
	RubricArchived  RubricStatus = "archived"
)

// Valid reports whether s is a known rubric status.
func (s RubricStatus) Valid() bool {
	switch s {
	case RubricDraft, RubricPublished, RubricArchived:
		return true
	default:
		return false
	}
}

// Score bounds for one rubric level (domain rules §3).
const (
	MinScore = 0
	MaxScore = 3
)

// Rubric weight bounds.
const (
	MinCriterionWeight = 1
	MaxCriterionWeight = 5
)

// Level is the description of one score of a criterion.
type Level struct {
	Score       int           `json:"score"`
	Description LocalizedText `json:"description"`
}

// Criterion maps one part of the work to a skill and its weight.
type Criterion struct {
	Key     string        `json:"key"`
	Label   LocalizedText `json:"label"`
	SkillID uuid.UUID     `json:"skillId"`
	Weight  int           `json:"weight"`
	Levels  []Level       `json:"levels"`
}

// Rubric is one version of a scoring rubric. A published version never changes.
type Rubric struct {
	ID        uuid.UUID
	Slug      string
	Version   int
	Title     LocalizedText
	Status    RubricStatus
	Criteria  []Criterion
	UpdatedAt time.Time
}

// ValidCriterionKey reports whether key is 2 to 40 characters, starts with a
// lowercase letter and uses lowercase letters, digits and underscores.
func ValidCriterionKey(key string) bool {
	if len(key) < 2 || len(key) > 40 {
		return false
	}
	if key[0] < 'a' || key[0] > 'z' {
		return false
	}
	for i := 1; i < len(key); i++ {
		c := key[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_' {
			continue
		}
		return false
	}
	return true
}

// Validate checks a rubric draft: one or more criteria, unique keys, known
// skills, weights in range and at most one level per score.
func (r Rubric) Validate() error {
	if !ValidSlug(r.Slug) {
		return ErrSlugInvalid
	}
	if err := r.Title.Validate(MaxTitleLength); err != nil {
		return err
	}
	if len(r.Criteria) == 0 {
		return ErrRubricInvalid
	}
	seen := make(map[string]bool, len(r.Criteria))
	for _, c := range r.Criteria {
		if !ValidCriterionKey(c.Key) || seen[c.Key] {
			return ErrRubricInvalid
		}
		seen[c.Key] = true
		if c.SkillID == uuid.Nil || c.Weight < MinCriterionWeight || c.Weight > MaxCriterionWeight {
			return ErrRubricInvalid
		}
		if err := c.Label.Validate(MaxTitleLength); err != nil {
			return err
		}
		if len(c.Levels) > MaxScore-MinScore+1 {
			return ErrRubricInvalid
		}
		scores := make(map[int]bool, len(c.Levels))
		for _, l := range c.Levels {
			if l.Score < MinScore || l.Score > MaxScore || scores[l.Score] {
				return ErrRubricInvalid
			}
			scores[l.Score] = true
			if !l.Description.Empty() {
				if err := l.Description.Validate(MaxDescriptionLength); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// PublishChecks lists every publish precondition that fails. Every criterion
// must describe all four scores (0..3).
func (r Rubric) PublishChecks() Checks {
	var out Checks
	if len(r.Criteria) == 0 {
		out = append(out, Check{Code: "criterion_missing", Message: "the rubric has no criteria"})
	}
	for _, c := range r.Criteria {
		seen := make(map[int]bool, len(c.Levels))
		for _, l := range c.Levels {
			seen[l.Score] = true
		}
		for score := MinScore; score <= MaxScore; score++ {
			if !seen[score] {
				out = append(out, Check{
					Code:    "criterion_level_missing",
					Message: "criterion " + c.Key + " has no description for score " + itoa(score),
				})
			}
		}
	}
	return out
}

// Publish moves a draft rubric to published. A published rubric never changes.
func (r Rubric) Publish(now time.Time) (Rubric, error) {
	if r.Status != RubricDraft {
		return Rubric{}, ErrRubricImmutable
	}
	if checks := r.PublishChecks(); len(checks) > 0 {
		return Rubric{}, &PublishBlockedError{Checks: checks}
	}
	out := r
	out.Status = RubricPublished
	out.UpdatedAt = now.UTC()
	return out, nil
}
