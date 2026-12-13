package domain

import "errors"

// Domain errors. The app layer maps each one to a problem code; handlers never
// inspect them directly.
var (
	// Content shared by tracks, skills, roles, roadmaps and rubrics.
	ErrSlugInvalid        = errors.New("catalog: slug must be lowercase words joined by single hyphens")
	ErrTextMissing        = errors.New("catalog: at least one language is required")
	ErrTextTooLong        = errors.New("catalog: text is too long")
	ErrTrackInvalid       = errors.New("catalog: unknown track family")
	ErrStatusInvalid      = errors.New("catalog: unknown status")
	ErrLevelInvalid       = errors.New("catalog: unknown role level")
	ErrRoleSkillBad       = errors.New("catalog: a role skill needs a level 1-4 and a weight 1-5")
	ErrResourceURLInvalid = errors.New("catalog: a resource link must be an absolute http(s) URL")
	ErrSlugTaken          = errors.New("catalog: the slug is already in use")

	// Roadmaps.
	ErrRoadmapNotFound  = errors.New("catalog: roadmap not found")
	ErrVersionConflict  = errors.New("catalog: resource version is stale")
	ErrInvalidState     = errors.New("catalog: the roadmap is not in a state that allows this")
	ErrReviewerRequired = errors.New("catalog: a review needs the reviewing mentor")

	// Rubrics.
	ErrRubricNotFound  = errors.New("catalog: rubric not found")
	ErrRubricInvalid   = errors.New("catalog: rubric is invalid")
	ErrRubricImmutable = errors.New("catalog: a published rubric never changes")
)

// PublishBlockedError lists the failed preconditions of a publish. The app maps
// it to 409 publish_blocked with the same codes.
type PublishBlockedError struct {
	Checks Checks
}

// Error implements error.
func (e *PublishBlockedError) Error() string {
	return "catalog: publish blocked by " + itoa(len(e.Checks)) + " check(s)"
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := make([]byte, 0, 4)
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
