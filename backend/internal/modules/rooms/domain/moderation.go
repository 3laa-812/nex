package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Sentinel errors of room moderation.
var (
	ErrMemberNotFound     = errors.New("rooms: member not found")
	ErrCannotModerateHost = errors.New("rooms: the host cannot be muted or removed")
	ErrMuted              = errors.New("rooms: user is muted in this room")
	ErrInviteCodeRequired = errors.New("rooms: a valid invite code is required")
)

// Report target types accepted by the reports stub.
const (
	ReportTargetUser       = "user"
	ReportTargetRoom       = "room"
	ReportTargetMessage    = "message"
	ReportTargetReview     = "review"
	ReportTargetSubmission = "submission"
)

// ReportTargetValid reports whether a report target type is known.
func ReportTargetValid(target string) bool {
	switch target {
	case ReportTargetUser, ReportTargetRoom, ReportTargetMessage, ReportTargetReview, ReportTargetSubmission:
		return true
	}
	return false
}

// Member is one seat in a room.
type Member struct {
	UserID   uuid.UUID
	Role     MemberRole
	Muted    bool
	JoinedAt time.Time
}
