package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// CreateRescheduleRequest persists a pending mutual-consent reschedule request (D-19).
func (s *Store) CreateRescheduleRequest(ctx context.Context, tx db.Tx, req domain.RescheduleRequest) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO mentoring.reschedule_requests
			(id, booking_id, requested_by, proposed_start, proposed_end, state, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, req.ID, req.BookingID, req.RequestedBy, req.ProposedStart.UTC(), req.ProposedEnd.UTC(), string(req.State), req.CreatedAt.UTC())
	if err != nil {
		return fmt.Errorf("mentoring: create reschedule request: %w", err)
	}
	return nil
}

// GetRescheduleRequest loads one reschedule request inside tx.
func (s *Store) GetRescheduleRequest(ctx context.Context, tx db.Tx, requestID uuid.UUID) (domain.RescheduleRequest, error) {
	var (
		req   domain.RescheduleRequest
		state string
	)
	err := tx.QueryRow(ctx, `
		SELECT id, booking_id, requested_by, proposed_start, proposed_end, state, decided_by, decided_at, created_at
		FROM mentoring.reschedule_requests
		WHERE id = $1
	`, requestID).Scan(&req.ID, &req.BookingID, &req.RequestedBy, &req.ProposedStart, &req.ProposedEnd, &state, &req.DecidedBy, &req.DecidedAt, &req.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.RescheduleRequest{}, domain.ErrRescheduleNotPending
	}
	if err != nil {
		return domain.RescheduleRequest{}, fmt.Errorf("mentoring: get reschedule request: %w", err)
	}
	req.State = domain.RescheduleState(state)
	return req, nil
}

// DecideRescheduleRequest transitions a pending reschedule request atomically.
func (s *Store) DecideRescheduleRequest(ctx context.Context, tx db.Tx, requestID, decidedBy uuid.UUID, next domain.RescheduleState, at time.Time) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE mentoring.reschedule_requests
		SET state = $2, decided_by = $3, decided_at = $4
		WHERE id = $1 AND state = 'pending'
	`, requestID, string(next), decidedBy, at.UTC())
	if err != nil {
		return false, fmt.Errorf("mentoring: decide reschedule request: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// MoveBookingSlot moves a confirmed booking to the accepted slot inside tx.
// The Postgres exclusion constraint rejects overlapping slots with 23P01.
func (s *Store) MoveBookingSlot(ctx context.Context, tx db.Tx, bookingID uuid.UUID, start, end time.Time) error {
	tag, err := tx.Exec(ctx, `
		UPDATE mentoring.bookings
		SET slot_start = $2, slot_end = $3, version = version + 1
		WHERE id = $1 AND state = 'confirmed'
	`, bookingID, start.UTC(), end.UTC())
	if db.IsCode(err, db.CodeExclusionViolation) {
		return domain.ErrSlotTaken
	}
	if err != nil {
		return fmt.Errorf("mentoring: move booking slot: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrInvalidTransition
	}
	return nil
}

// UpsertCompletionProposal stores a completion confirmation and 24h objection deadline (D-26, D-38).
func (s *Store) UpsertCompletionProposal(ctx context.Context, tx db.Tx, prop domain.CompletionProposal) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO mentoring.completion_proposals (booking_id, confirmed_by, confirmed_at, auto_finalize_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (booking_id) DO NOTHING
	`, prop.BookingID, prop.ConfirmedBy, prop.ConfirmedAt.UTC(), prop.AutoFinalizeAt.UTC())
	if err != nil {
		return fmt.Errorf("mentoring: upsert completion proposal: %w", err)
	}
	return nil
}

// GetCompletionProposal fetches the completion proposal for a booking inside tx.
func (s *Store) GetCompletionProposal(ctx context.Context, tx db.Tx, bookingID uuid.UUID) (domain.CompletionProposal, error) {
	var p domain.CompletionProposal
	err := tx.QueryRow(ctx, `
		SELECT booking_id, confirmed_by, confirmed_at, objection_by, objection_at, objection_note, auto_finalize_at, finalized_at
		FROM mentoring.completion_proposals
		WHERE booking_id = $1
	`, bookingID).Scan(&p.BookingID, &p.ConfirmedBy, &p.ConfirmedAt, &p.ObjectionBy, &p.ObjectionAt, &p.ObjectionNote, &p.AutoFinalizeAt, &p.FinalizedAt)
	if err != nil {
		return domain.CompletionProposal{}, fmt.Errorf("mentoring: get completion proposal: %w", err)
	}
	return p, nil
}

// RecordCompletionObjection stores an objection inside the 24h window (D-26, D-38).
func (s *Store) RecordCompletionObjection(ctx context.Context, tx db.Tx, bookingID, callerID uuid.UUID, reason string, at time.Time) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE mentoring.completion_proposals
		SET objection_by = $2, objection_at = $3, objection_note = $4
		WHERE booking_id = $1 AND finalized_at IS NULL AND objection_at IS NULL AND auto_finalize_at >= $3
	`, bookingID, callerID, at.UTC(), reason)
	if err != nil {
		return false, fmt.Errorf("mentoring: record completion objection: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// CreateRatingReply inserts the single private participant-only mentor reply (D-08).
func (s *Store) CreateRatingReply(ctx context.Context, tx db.Tx, reply domain.RatingReply) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO mentoring.rating_replies (booking_id, mentor_id, body, hidden, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, reply.BookingID, reply.MentorID, reply.Body, reply.Hidden, reply.CreatedAt.UTC())
	if db.IsCode(err, db.CodeUniqueViolation) {
		return domain.ErrReplyAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("mentoring: create rating reply: %w", err)
	}
	return nil
}
