package app

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// LifecycleStore persists reschedule requests, completion objections, and
// private mentor rating replies (D-08, D-19, D-26, D-38).
type LifecycleStore interface {
	CreateRescheduleRequest(ctx context.Context, tx db.Tx, req domain.RescheduleRequest) error
	GetRescheduleRequest(ctx context.Context, tx db.Tx, requestID uuid.UUID) (domain.RescheduleRequest, error)
	DecideRescheduleRequest(ctx context.Context, tx db.Tx, requestID, decidedBy uuid.UUID, next domain.RescheduleState, at time.Time) (bool, error)
	MoveBookingSlot(ctx context.Context, tx db.Tx, bookingID uuid.UUID, start, end time.Time) error
	UpsertCompletionProposal(ctx context.Context, tx db.Tx, prop domain.CompletionProposal) error
	GetCompletionProposal(ctx context.Context, tx db.Tx, bookingID uuid.UUID) (domain.CompletionProposal, error)
	RecordCompletionObjection(ctx context.Context, tx db.Tx, bookingID, callerID uuid.UUID, reason string, at time.Time) (bool, error)
	CreateRatingReply(ctx context.Context, tx db.Tx, reply domain.RatingReply) error
}

// RequestReschedule creates a pending mutual-consent reschedule proposal (D-19).
// The original booking remains confirmed until accepted by the other party.
func (s *Service) RequestReschedule(ctx context.Context, store LifecycleStore, callerID, bookingID uuid.UUID, proposedStart time.Time, minutes int) (domain.RescheduleRequest, error) {
	if minutes != 30 && minutes != 45 && minutes != 60 {
		return domain.RescheduleRequest{}, domain.ErrInvalidAvailability
	}
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.RescheduleRequest{}, err
	}
	if b.StudentID != callerID && b.MentorID != callerID {
		return domain.RescheduleRequest{}, domain.ErrNotParticipant
	}
	if b.State != domain.BookingConfirmed {
		return domain.RescheduleRequest{}, domain.ErrInvalidTransition
	}
	now := time.Now().UTC()
	if proposedStart.Before(now.Add(2 * time.Hour)) {
		return domain.RescheduleRequest{}, domain.ErrInvalidAvailability
	}
	proposedEnd := proposedStart.UTC().Add(time.Duration(minutes) * time.Minute)
	rules, offs, err := s.repo.GetRulesAndOffs(ctx, b.MentorID)
	if err != nil {
		return domain.RescheduleRequest{}, err
	}
	if !domain.FitsAvailability(rules, offs, proposedStart.UTC(), proposedEnd) {
		return domain.RescheduleRequest{}, domain.ErrInvalidAvailability
	}
	req := domain.RescheduleRequest{
		ID:            uuid.New(),
		BookingID:     bookingID,
		RequestedBy:   callerID,
		ProposedStart: proposedStart.UTC(),
		ProposedEnd:   proposedEnd,
		State:         domain.ReschedulePending,
		CreatedAt:     now,
	}
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := store.CreateRescheduleRequest(ctx, tx, req); err != nil {
			return err
		}
		return s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.reschedule.requested",
			TargetType: "booking",
			TargetID:   bookingID,
			Meta:       map[string]any{"requestId": req.ID.String(), "proposedStart": req.ProposedStart.Format(time.RFC3339)},
		})
	})
	if err != nil {
		return domain.RescheduleRequest{}, err
	}
	return req, nil
}

// DecideReschedule accepts or rejects a pending reschedule request atomically (D-19).
func (s *Service) DecideReschedule(ctx context.Context, store LifecycleStore, callerID, bookingID, requestID uuid.UUID, accept bool) (domain.RescheduleRequest, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.RescheduleRequest{}, err
	}
	now := time.Now().UTC()
	next := domain.RescheduleRejected
	if accept {
		next = domain.RescheduleAccepted
	}
	var out domain.RescheduleRequest
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		req, err := store.GetRescheduleRequest(ctx, tx, requestID)
		if err != nil {
			return err
		}
		if req.BookingID != bookingID {
			return domain.ErrRescheduleNotPending
		}
		if err := domain.CanDecideReschedule(req, callerID, b.StudentID, b.MentorID); err != nil {
			return err
		}
		ok, err := store.DecideRescheduleRequest(ctx, tx, requestID, callerID, next, now)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrRescheduleNotPending
		}
		if accept {
			if err := store.MoveBookingSlot(ctx, tx, bookingID, req.ProposedStart, req.ProposedEnd); err != nil {
				return err
			}
		}
		req.State = next
		req.DecidedBy = &callerID
		req.DecidedAt = &now
		out = req
		return s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.reschedule." + string(next),
			TargetType: "booking",
			TargetID:   bookingID,
			Meta:       map[string]any{"requestId": requestID.String()},
		})
	})
	if err != nil {
		return domain.RescheduleRequest{}, err
	}
	return out, nil
}

// ObjectCompletion records a participant's objection within 24h of completion confirmation (D-26, D-38).
func (s *Service) ObjectCompletion(ctx context.Context, store LifecycleStore, callerID, bookingID uuid.UUID, reason string) error {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		prop, err := store.GetCompletionProposal(ctx, tx, bookingID)
		if err != nil {
			return err
		}
		if err := domain.CanObjectCompletion(prop, callerID, b.StudentID, b.MentorID, reason, now); err != nil {
			return err
		}
		ok, err := store.RecordCompletionObjection(ctx, tx, bookingID, callerID, strings.TrimSpace(reason), now)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrObjectionWindowClosed
		}
		return s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.completion.objected",
			TargetType: "booking",
			TargetID:   bookingID,
			Meta:       map[string]any{"reason": strings.TrimSpace(reason)},
		})
	})
}

// ReplyToRating allows the session mentor to post one private participant-only reply (D-08).
func (s *Service) ReplyToRating(ctx context.Context, store LifecycleStore, callerID, bookingID uuid.UUID, rawBody string) (domain.RatingReply, error) {
	b, err := s.repo.GetBooking(ctx, bookingID)
	if err != nil {
		return domain.RatingReply{}, err
	}
	if b.MentorID != callerID {
		return domain.RatingReply{}, domain.ErrMentorOnlyReply
	}
	body, err := domain.ValidateMentorReply(rawBody)
	if err != nil {
		return domain.RatingReply{}, err
	}
	reply := domain.RatingReply{
		BookingID: bookingID,
		MentorID:  callerID,
		Body:      body,
		Hidden:    false,
		CreatedAt: time.Now().UTC(),
	}
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := store.CreateRatingReply(ctx, tx, reply); err != nil {
			return err
		}
		return s.auditRecord(ctx, tx, AuditEntry{
			ActorID:    callerID,
			Action:     "mentoring.rating.replied",
			TargetType: "booking",
			TargetID:   bookingID,
		})
	})
	if err != nil {
		return domain.RatingReply{}, err
	}
	return reply, nil
}
