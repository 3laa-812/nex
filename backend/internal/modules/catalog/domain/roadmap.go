package domain

import (
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// RoadmapStatus is the lifecycle state of a roadmap working copy
// (domain rules §3):
//
//	draft --submit--> review --publish--> published
//	                     \--reject--> draft
//	published --edit--> draft (new working copy)
//	published --archive--> archived
type RoadmapStatus string

// Roadmap statuses.
const (
	RoadmapDraft     RoadmapStatus = "draft"
	RoadmapReview    RoadmapStatus = "review"
	RoadmapPublished RoadmapStatus = "published"
	RoadmapArchived  RoadmapStatus = "archived"
)

// Valid reports whether s is a known roadmap status.
func (s RoadmapStatus) Valid() bool {
	switch s {
	case RoadmapDraft, RoadmapReview, RoadmapPublished, RoadmapArchived:
		return true
	default:
		return false
	}
}

// AdvisorLevel is the self-rated level the advisor matches on.
type AdvisorLevel string

// Advisor levels.
const (
	AdvisorBeginner     AdvisorLevel = "beginner"
	AdvisorSome         AdvisorLevel = "some"
	AdvisorIntermediate AdvisorLevel = "intermediate"
)

// Valid reports whether l is a known advisor level.
func (l AdvisorLevel) Valid() bool {
	return l == AdvisorBeginner || l == AdvisorSome || l == AdvisorIntermediate
}

// AdvisorMeta is the roadmap input the rules-based advisor matches against.
type AdvisorMeta struct {
	Levels           []AdvisorLevel `json:"levels"`
	Goals            []string       `json:"goals"`
	WeeklyHoursMin   int            `json:"weeklyHoursMin"`
	WeeklyHoursIdeal int            `json:"weeklyHoursIdeal"`
}

// AdvisorCandidate is a published roadmap with the metadata the advisor scores.
type AdvisorCandidate struct {
	ID          uuid.UUID
	TrackID     uuid.UUID
	Slug        string
	Title       LocalizedText
	AdvisorMeta AdvisorMeta
}

// Resource is one external learning link of a topic.
type Resource struct {
	Title LocalizedText `json:"title"`
	URL   string        `json:"url"`
}

// Validate checks that the link is an absolute http(s) URL and the title is set.
func (r Resource) Validate() error {
	if err := r.Title.Validate(MaxTitleLength); err != nil {
		return err
	}
	u, err := url.Parse(r.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ErrResourceURLInvalid
	}
	return nil
}

// Topic is one lesson of a stage. Its id is stable across versions, so a
// student keeps progress when a new version is published.
type Topic struct {
	ID          uuid.UUID     `json:"id"`
	Position    int           `json:"position"`
	Title       LocalizedText `json:"title"`
	Description LocalizedText `json:"description"`
	Outcome     LocalizedText `json:"outcome"`
	EstMinutes  *int          `json:"estMinutes"`
	SkillIDs    []uuid.UUID   `json:"skillIds"`
	Resources   []Resource    `json:"resources"`
}

// Stage groups topics into one phase of a roadmap.
type Stage struct {
	ID       uuid.UUID     `json:"id"`
	Position int           `json:"position"`
	Title    LocalizedText `json:"title"`
	Topics   []Topic       `json:"topics"`
}

// Snapshot is the immutable payload stored in catalog.roadmap_versions.
// Clients read this shape, never the working tables.
type Snapshot struct {
	Title   LocalizedText `json:"title,omitempty"`
	Summary LocalizedText `json:"summary,omitempty"`
	Stages  []Stage       `json:"stages"`
}

// ReviewWindowMonths is how long a published roadmap stays reviewed before it
// needs re-review (domain rules §3 [ASSUMPTION]).
const ReviewWindowMonths = 6

// ReviewExpiry returns the review expiry for a publish at publishedAt.
func ReviewExpiry(publishedAt time.Time) time.Time {
	return publishedAt.UTC().AddDate(0, ReviewWindowMonths, 0)
}

// Roadmap is the working copy that admins author. It is never served to clients.
type Roadmap struct {
	ID              uuid.UUID
	TrackID         uuid.UUID
	Slug            string
	Title           LocalizedText
	Summary         LocalizedText
	AdvisorMeta     AdvisorMeta
	Status          RoadmapStatus
	CurrentVersion  int
	Version         int
	ReviewedBy      *uuid.UUID
	ReviewedAt      *time.Time
	ReviewExpiresAt *time.Time
	UpdatedAt       time.Time
	Stages          []Stage
}

// Validate checks the fields an admin can write.
func (r Roadmap) Validate() error {
	if !ValidSlug(r.Slug) {
		return ErrSlugInvalid
	}
	if r.TrackID == uuid.Nil {
		return ErrTrackInvalid
	}
	if err := r.Title.Validate(MaxTitleLength); err != nil {
		return err
	}
	if !r.Summary.Empty() {
		if err := r.Summary.Validate(MaxDescriptionLength); err != nil {
			return err
		}
	}
	return nil
}

// Submit moves a draft to review and records the reviewing mentor.
func (r Roadmap) Submit(reviewedBy uuid.UUID, now time.Time) (Roadmap, error) {
	if r.Status != RoadmapDraft {
		return Roadmap{}, ErrInvalidState
	}
	if reviewedBy == uuid.Nil {
		return Roadmap{}, ErrReviewerRequired
	}
	out := r
	out.Status = RoadmapReview
	out.ReviewedBy = &reviewedBy
	at := now.UTC()
	out.ReviewedAt = &at
	out.UpdatedAt = at
	out.Version++
	return out, nil
}

// PublishChecks lists every publish precondition that fails. An empty result
// means the roadmap can be published.
func (r Roadmap) PublishChecks() Checks {
	var out Checks
	if r.ReviewedBy == nil {
		out = append(out, Check{Code: "review_missing", Message: "the roadmap has no recorded review"})
	}
	if len(r.Stages) == 0 {
		out = append(out, Check{Code: "stage_without_topics", Message: "the roadmap has no stages"})
	}
	for i, stage := range r.Stages {
		if len(stage.Topics) == 0 {
			out = append(out, Check{Code: "stage_without_topics", Message: "stage " + itoa(i+1) + " has no topics"})
		}
		for j, topic := range stage.Topics {
			where := "stage " + itoa(i+1) + ", topic " + itoa(j+1)
			if topic.Title.Empty() {
				out = append(out, Check{Code: "topic_title_missing", Message: where + " has no title"})
			}
			if topic.Outcome.Empty() {
				out = append(out, Check{Code: "topic_outcome_missing", Message: where + " has no outcome"})
			}
			if topic.EstMinutes == nil || *topic.EstMinutes <= 0 {
				out = append(out, Check{Code: "topic_estimate_missing", Message: where + " has no estimate"})
			}
			if len(topic.SkillIDs) == 0 {
				out = append(out, Check{Code: "topic_skill_missing", Message: where + " is linked to no skill"})
			}
		}
	}
	return out
}

// Publish moves a reviewed roadmap to published, increments the published
// version and sets the re-review date. The caller writes Snapshot() in the same
// transaction.
func (r Roadmap) Publish(now time.Time) (Roadmap, error) {
	if r.Status != RoadmapReview {
		return Roadmap{}, ErrInvalidState
	}
	if checks := r.PublishChecks(); len(checks) > 0 {
		return Roadmap{}, &PublishBlockedError{Checks: checks}
	}
	at := now.UTC()
	out := r
	out.Status = RoadmapPublished
	out.CurrentVersion++
	out.ReviewedAt = &at
	expiry := ReviewExpiry(at)
	out.ReviewExpiresAt = &expiry
	out.UpdatedAt = at
	out.Version++
	return out, nil
}

// Snapshot renders the immutable payload written on publish.
func (r Roadmap) Snapshot() Snapshot {
	return Snapshot{Stages: r.Stages}
}

// Summary is one row of the admin roadmap list.
type Summary struct {
	ID             uuid.UUID
	TrackID        uuid.UUID
	Slug           string
	Title          LocalizedText
	Status         RoadmapStatus
	CurrentVersion int
	Version        int
	UpdatedAt      time.Time
}

// PublishedSummary is one row of the public roadmap list.
type PublishedSummary struct {
	ID              uuid.UUID
	TrackID         uuid.UUID
	Slug            string
	Title           LocalizedText
	Summary         LocalizedText
	Version         int
	ReviewExpiresAt *time.Time
	UpdatedAt       time.Time
}

// Published is one published roadmap snapshot served to clients.
type Published struct {
	ID              uuid.UUID
	TrackID         uuid.UUID
	Slug            string
	Title           LocalizedText
	Summary         LocalizedText
	Version         int
	Stages          []Stage
	PublishedAt     time.Time
	ReviewExpiresAt *time.Time
}

// NormalizeSlug trims and lowercases an authored slug before validation.
func NormalizeSlug(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
