package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Brief is the mentor's pre-session snapshot stored in bookings.brief.
type Brief struct {
	BookingID        uuid.UUID           `json:"bookingId"`
	Goal             string              `json:"goal,omitempty"`
	Intake           json.RawMessage     `json:"intake,omitempty"`
	RoadmapProgress  []BriefProgressItem `json:"roadmapProgress,omitempty"`
	TopicNotes       []BriefTopicNote    `json:"topicNotes,omitempty"`
	OpenActionItems  []BriefActionItem   `json:"openActionItems,omitempty"`
	LatestGap        *BriefGap           `json:"latestGap,omitempty"`
	LastSession      *BriefLastSession   `json:"lastSession,omitempty"`
	RecentSimulation *BriefSimulation    `json:"recentSimulation,omitempty"`
	GeneratedAt      time.Time           `json:"generatedAt"`
}

// BriefProgressItem is one active roadmap topic in the brief.
type BriefProgressItem struct {
	RoadmapID    uuid.UUID `json:"roadmapId"`
	RoadmapTitle string    `json:"roadmapTitle,omitempty"`
	TopicID      uuid.UUID `json:"topicId"`
	Status       string    `json:"status"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// BriefTopicNote is one recent topic note in the brief.
type BriefTopicNote struct {
	RoadmapID    uuid.UUID `json:"roadmapId"`
	RoadmapTitle string    `json:"roadmapTitle,omitempty"`
	TopicID      uuid.UUID `json:"topicId"`
	Note         string    `json:"note"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// BriefActionItem is one open action item in the brief.
type BriefActionItem struct {
	ID        uuid.UUID       `json:"id"`
	BookingID uuid.UUID       `json:"bookingId"`
	Title     string          `json:"title"`
	State     ActionItemState `json:"state"`
	DueAt     *time.Time      `json:"dueAt,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`
}

// BriefGap is the student's latest gap report summary.
type BriefGap struct {
	RoleID    uuid.UUID      `json:"roleId"`
	RoleTitle string         `json:"roleTitle,omitempty"`
	Items     []BriefGapItem `json:"items"`
}

// BriefGapItem is one skill gap in the brief.
type BriefGapItem struct {
	SkillID       uuid.UUID `json:"skillId"`
	RequiredLevel int       `json:"requiredLevel"`
	CurrentLevel  int       `json:"currentLevel"`
	Gap           int       `json:"gap"`
}

// BriefLastSession is the last completed session summary with the mentor.
type BriefLastSession struct {
	BookingID uuid.UUID `json:"bookingId"`
	Summary   string    `json:"summary"`
	EndedAt   time.Time `json:"endedAt"`
}

// BriefSimulation is the student's latest completed simulation run.
type BriefSimulation struct {
	SimulationID uuid.UUID `json:"simulationId"`
	Score        int       `json:"score"`
	CompletedAt  time.Time `json:"completedAt"`
}
