// Package domain holds the notify entities and rules (05-domain-rules §11).
package domain

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Sentinel errors.
var (
	ErrNotFound     = errors.New("notify: not found")
	ErrSyncExpired  = errors.New("notify: sync cursor expired")
	ErrVersionGap   = errors.New("notify: version gap")
	ErrInvalidInput = errors.New("notify: invalid input")
)

// Channels in the rules table.
const (
	ChannelInapp = "inapp"
	ChannelPush  = "push"
	ChannelEmail = "email"
)

// Delivery channels (ws replaces inapp on the wire).
const (
	DeliveryWS    = "ws"
	DeliveryPush  = "push"
	DeliveryEmail = "email"
)

// Notification types from 05-domain-rules §11.
const (
	TypeBookingConfirmed      = "booking.confirmed"
	TypeBookingReminder24h    = "booking.reminder.24h"
	TypeBookingReminder1h     = "booking.reminder.1h"
	TypeBookingCancelled      = "booking.cancelled"
	TypeActionItemCreated     = "action_item.created"
	TypeActionItemCompleted   = "action_item.completed"
	TypeActionItemDue         = "action_item.due"
	TypeReviewAssigned        = "review.assigned"
	TypeVerificationCompleted = "verification.completed"
	TypeMentorApproved        = "mentor.approved"
	TypeStreakAtRisk          = "streak.at_risk"
	TypeRoomSessionStarting   = "room.session.starting"
)

// AllTypes is the stable list used for preference defaults.
var AllTypes = []string{
	TypeBookingConfirmed, TypeBookingReminder24h, TypeBookingReminder1h,
	TypeBookingCancelled, TypeActionItemCreated, TypeActionItemCompleted, TypeActionItemDue,
	TypeReviewAssigned, TypeVerificationCompleted, TypeMentorApproved,
	TypeStreakAtRisk, TypeRoomSessionStarting,
}

// KnownType reports whether t is a registered notification type.
func KnownType(t string) bool {
	for _, v := range AllTypes {
		if v == t {
			return true
		}
	}
	return false
}

// DefaultChannels returns the default channels and whether they are enabled
// by default for t (05-domain-rules §11).
func DefaultChannels(t string) map[string]bool {
	switch t {
	case TypeBookingConfirmed, TypeBookingCancelled, TypeReviewAssigned, TypeVerificationCompleted:
		return map[string]bool{ChannelInapp: true, ChannelPush: true, ChannelEmail: true}
	case TypeMentorApproved:
		return map[string]bool{ChannelInapp: true, ChannelEmail: true}
	case TypeStreakAtRisk:
		return map[string]bool{ChannelPush: false}
	default:
		return map[string]bool{ChannelInapp: true, ChannelPush: true}
	}
}

// Notification is one inbox row.
type Notification struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Seq       int64
	Type      string
	Payload   json.RawMessage
	DedupeKey *string
	CreatedAt time.Time
	ReadAt    *time.Time
}

// SyncChange is one entry in the per-user change feed.
type SyncChange struct {
	UserID    uuid.UUID
	Seq       int64
	Entity    string
	EntityID  uuid.UUID
	Op        string
	Version   int32
	ChangedAt time.Time
}

// Delivery is one delivery attempt record.
type Delivery struct {
	ID             uuid.UUID
	NotificationID uuid.UUID
	UserID         uuid.UUID
	Channel        string
	DeviceID       *uuid.UUID
	State          string
	Attempts       int32
	LastError      *string
	ScheduledAt    time.Time
	SentAt         *time.Time
	CreatedAt      time.Time
}

// Device is a registered Web Push subscription.
type Device struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Platform  string
	Endpoint  string
	P256dh    string
	Auth      string
	LastSeen  time.Time
	CreatedAt time.Time
}

// Preference is one per-type channel setting.
type Preference struct {
	UserID     uuid.UUID
	Type       string
	Channel    string
	Enabled    bool
	QuietStart string // HH:MM, empty when unset
	QuietEnd   string
}

// ValidChannel reports whether channel is a preference channel.
func ValidChannel(c string) bool {
	return c == ChannelInapp || c == ChannelPush || c == ChannelEmail
}

// ParseClock validates HH:MM and returns minutes from midnight.
func ParseClock(s string) (int, bool) {
	if len(s) != 5 || s[2] != ':' {
		return 0, false
	}
	h := int(s[0]-'0')*10 + int(s[1]-'0')
	m := int(s[3]-'0')*10 + int(s[4]-'0')
	if s[0] < '0' || s[0] > '9' || s[1] < '0' || s[1] > '9' ||
		s[3] < '0' || s[3] > '9' || s[4] < '0' || s[4] > '9' {
		return 0, false
	}
	if h > 23 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

// InQuietHours reports whether at is inside [start,end) in loc. A window that
// crosses midnight (start > end) matches the evening and the morning.
func InQuietHours(start, end string, at time.Time, loc *time.Location) bool {
	sm, ok1 := ParseClock(start)
	em, ok2 := ParseClock(end)
	if !ok1 || !ok2 || sm == em {
		return false
	}
	if loc == nil {
		loc = time.UTC
	}
	l := at.In(loc)
	now := l.Hour()*60 + l.Minute()
	if sm < em {
		return now >= sm && now < em
	}
	return now >= sm || now < em
}

// QuietEnd returns the next time the quiet window ends from at in loc.
func QuietEnd(_, end string, at time.Time, loc *time.Location) time.Time {
	em, ok := ParseClock(end)
	if !ok {
		return at
	}
	if loc == nil {
		loc = time.UTC
	}
	l := at.In(loc)
	candidate := time.Date(l.Year(), l.Month(), l.Day(), em/60, em%60, 0, 0, loc)
	if !candidate.After(at) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate
}
