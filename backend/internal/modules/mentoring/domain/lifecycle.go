package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	// LateCancellationWindow marks cancellations within 24h of session start (D-20).
	LateCancellationWindow = 24 * time.Hour
	// CompletionObjectionWindow is the window after one party confirms completion
	// during which the other party may object before auto-finalization (D-26, D-38).
	CompletionObjectionWindow = 24 * time.Hour
	// NoShowReportWindow is the window after scheduled session start during which
	// either present participant may report a no-show (D-25, D-47).
	NoShowReportWindow = 24 * time.Hour
)

// RescheduleState is the lifecycle state of a mutual-consent reschedule request (D-19).
type RescheduleState string

// Reschedule request states.
const (
	ReschedulePending  RescheduleState = "pending"
	RescheduleAccepted RescheduleState = "accepted"
	RescheduleRejected RescheduleState = "rejected"
	RescheduleExpired  RescheduleState = "expired"
)

// RescheduleRequest represents a participant's proposal to move a confirmed booking (D-19).
type RescheduleRequest struct {
	ID            uuid.UUID
	BookingID     uuid.UUID
	RequestedBy   uuid.UUID
	ProposedStart time.Time
	ProposedEnd   time.Time
	State         RescheduleState
	DecidedBy     *uuid.UUID
	DecidedAt     *time.Time
	CreatedAt     time.Time
}

// CompletionProposal tracks either-party completion confirmation and objection (D-26, D-38).
type CompletionProposal struct {
	BookingID      uuid.UUID
	ConfirmedBy    uuid.UUID
	ConfirmedAt    time.Time
	ObjectionBy    *uuid.UUID
	ObjectionAt    *time.Time
	ObjectionNote  *string
	AutoFinalizeAt time.Time
	FinalizedAt    *time.Time
}

// RatingReply is the single private participant-only mentor reply to a rating (D-08).
type RatingReply struct {
	BookingID uuid.UUID
	MentorID  uuid.UUID
	Body      string
	Hidden    bool
	CreatedAt time.Time
}

// Domain errors for the mentoring lifecycle workflows.
var (
	ErrNoShowWindowClosed      = errors.New("mentoring: no-show report window (24h) has closed")
	ErrSessionNotStarted       = errors.New("mentoring: session has not started yet")
	ErrStudentOnlyRating       = errors.New("mentoring: only the student may rate a completed session")
	ErrMentorOnlyReply         = errors.New("mentoring: only the session mentor may reply to a rating")
	ErrReplyAlreadyExists      = errors.New("mentoring: a reply already exists for this rating")
	ErrReplyBodyInvalid        = errors.New("mentoring: reply body is empty or too long")
	ErrSelfRescheduleDecision  = errors.New("mentoring: requester cannot accept or reject their own reschedule request")
	ErrRescheduleNotPending    = errors.New("mentoring: reschedule request is no longer pending")
	ErrObjectionWindowClosed   = errors.New("mentoring: completion objection window (24h) has closed")
	ErrSelfCompletionObjection = errors.New("mentoring: confirming participant cannot object to their own confirmation")
	ErrObjectionReasonRequired = errors.New("mentoring: an objection reason is required")
)

// IsLateCancellation reports whether cancelling at now is less than 24h before start (D-20).
func IsLateCancellation(start, now time.Time) bool {
	return start.Sub(now) < LateCancellationWindow
}

// CanReportNoShow reports whether now is inside [start, start+24h] (D-25, D-47).
func CanReportNoShow(start, now time.Time) error {
	if now.Before(start) {
		return ErrSessionNotStarted
	}
	if now.After(start.Add(NoShowReportWindow)) {
		return ErrNoShowWindowClosed
	}
	return nil
}

// CanDecideReschedule validates mutual-consent reschedule acceptance/rejection (D-19).
func CanDecideReschedule(req RescheduleRequest, callerID, studentID, mentorID uuid.UUID) error {
	if callerID != studentID && callerID != mentorID {
		return ErrNotParticipant
	}
	if req.State != ReschedulePending {
		return ErrRescheduleNotPending
	}
	if req.RequestedBy == callerID {
		return ErrSelfRescheduleDecision
	}
	return nil
}

// CanObjectCompletion validates a participant's objection inside the 24h window (D-26, D-38).
func CanObjectCompletion(prop CompletionProposal, callerID, studentID, mentorID uuid.UUID, reason string, now time.Time) error {
	if callerID != studentID && callerID != mentorID {
		return ErrNotParticipant
	}
	if prop.ConfirmedBy == callerID {
		return ErrSelfCompletionObjection
	}
	if prop.FinalizedAt != nil || now.After(prop.AutoFinalizeAt) {
		return ErrObjectionWindowClosed
	}
	if strings.TrimSpace(reason) == "" {
		return ErrObjectionReasonRequired
	}
	return nil
}

// ValidateMentorReply validates a single private mentor reply body (D-08).
func ValidateMentorReply(body string) (string, error) {
	trimmed := strings.TrimSpace(body)
	if trimmed == "" || len([]rune(trimmed)) > 1000 {
		return "", ErrReplyBodyInvalid
	}
	return trimmed, nil
}
