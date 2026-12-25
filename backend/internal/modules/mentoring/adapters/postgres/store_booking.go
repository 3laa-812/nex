package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/3laa-812/nex/backend/internal/platform/db"

	mentoringdb "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
)

// CreateBooking inserts a confirmed booking. Returns ErrSlotTaken on exclusion.
func (s *Store) CreateBooking(ctx context.Context, tx db.Tx, mentorID, studentID uuid.UUID, start, end time.Time, kind string, topic *string, intake []byte) (uuid.UUID, error) {
	id := uuid.New()
	st := "confirmed"
	if intake == nil {
		intake = []byte("{}")
	}
	_, err := s.q.WithTx(tx).InsertBooking(ctx, mentoringdb.InsertBookingParams{
		ID:        id,
		MentorID:  mentorID,
		StudentID: studentID,
		StartAt:   start.UTC(),
		EndAt:     end.UTC(),
		Kind:      kind,
		State:     st,
		Topic:     topic,
		Intake:    intake,
	})
	if err != nil {
		if isExclusionViolation(err) {
			return uuid.Nil, domain.ErrSlotTaken
		}
		return uuid.Nil, err
	}
	return id, nil
}

func isExclusionViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23P01"
	}
	return false
}

// GetBooking loads one booking.
func (s *Store) GetBooking(ctx context.Context, id uuid.UUID) (domain.Booking, error) {
	r, err := s.q.GetBooking(ctx, id)
	if err != nil {
		return domain.Booking{}, err
	}
	b := domain.Booking{
		ID:         r.ID,
		MentorID:   r.MentorID,
		StudentID:  r.StudentID,
		Start:      r.StartAt.UTC(),
		End:        r.EndAt.UTC(),
		Kind:       r.Kind,
		Topic:      r.Topic,
		Intake:     r.Intake,
		State:      domain.BookingState(r.State),
		Version:    int(r.Version),
		CreatedAt:  r.CreatedAt.UTC(),
		MeetingURL: r.MeetingUrl,
	}

	if r.CancelledBy != nil {
		cb := *r.CancelledBy
		b.CancelledBy = &cb
	}
	if r.CancelledAt.Valid {
		ca := r.CancelledAt.Time.UTC()
		b.CancelledAt = &ca
	}
	b.CancelledLate = r.CancelledLate
	if r.HoldExpiresAt.Valid {
		t := r.HoldExpiresAt.Time.UTC()
		b.HoldExpires = &t
	}
	return b, nil
}

// ListBookingsForUser returns bookings for a participant.
func (s *Store) ListBookingsForUser(ctx context.Context, userID uuid.UUID, state string, cursorTime time.Time, cursorID uuid.UUID, cursorSet bool, limit int) ([]domain.Booking, error) {
	rows, err := s.q.ListBookingsForUser(ctx, mentoringdb.ListBookingsForUserParams{
		UserID:     userID,
		State:      state,
		CursorSet:  cursorSet,
		CursorTime: cursorTime.UTC(),
		CursorID:   cursorID,
		Lim:        int32(limit), //nolint:gosec
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Booking, 0, len(rows))
	for _, r := range rows {
		b := domain.Booking{
			ID:         r.ID,
			MentorID:   r.MentorID,
			StudentID:  r.StudentID,
			Start:      r.StartAt.UTC(),
			End:        r.EndAt.UTC(),
			Kind:       r.Kind,
			Topic:      r.Topic,
			Intake:     r.Intake,
			State:      domain.BookingState(r.State),
			Version:    int(r.Version),
			CreatedAt:  r.CreatedAt.UTC(),
			MeetingURL: r.MeetingUrl,
		}
		if r.CancelledBy != nil {
			cb := *r.CancelledBy
			b.CancelledBy = &cb
		}
		if r.CancelledAt.Valid {
			ca := r.CancelledAt.Time.UTC()
			b.CancelledAt = &ca
		}
		b.CancelledLate = r.CancelledLate
		if r.HoldExpiresAt.Valid {
			t := r.HoldExpiresAt.Time.UTC()
			b.HoldExpires = &t
		}
		out = append(out, b)
	}
	return out, nil
}

// UpdateBookingState transitions a booking if current state matches fromState.
func (s *Store) UpdateBookingState(ctx context.Context, id uuid.UUID, from, to domain.BookingState, cancelledBy *uuid.UUID) (bool, error) {
	return s.UpdateBookingStateTx(ctx, nil, id, from, to, cancelledBy)
}

// UpdateBookingStateTx is UpdateBookingState inside the caller's transaction,
// so the state change and its outbox event commit together.
func (s *Store) UpdateBookingStateTx(ctx context.Context, tx db.Tx, id uuid.UUID, from, to domain.BookingState, cancelledBy *uuid.UUID) (bool, error) {
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	n, err := q.UpdateBookingState(ctx, mentoringdb.UpdateBookingStateParams{
		ID:          id,
		State:       string(to),
		FromState:   string(from),
		CancelledBy: cancelledBy,
	})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// FlipExpiredHolds marks expired holds.
func (s *Store) FlipExpiredHolds(ctx context.Context, tx db.Tx) error {
	if tx == nil {
		return s.q.FlipExpiredHolds(ctx)
	}
	return s.q.WithTx(tx).FlipExpiredHolds(ctx)
}

// CountMentorBookingsInWeek counts held/confirmed bookings in [weekStart, weekEnd).
func (s *Store) CountMentorBookingsInWeek(ctx context.Context, tx db.Tx, mentorID uuid.UUID, weekStart, weekEnd time.Time) (int, error) {
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	n, err := q.CountMentorBookingsInWeek(ctx, mentoringdb.CountMentorBookingsInWeekParams{
		MentorID:  mentorID,
		WeekStart: weekStart.UTC(),
		WeekEnd:   weekEnd.UTC(),
	})
	return int(n), err
}

// LockMentor acquires an advisory lock for a mentor.
func (s *Store) LockMentor(ctx context.Context, tx db.Tx, mentorID uuid.UUID) error {
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	return q.LockMentor(ctx, mentorID.String())
}

// SetMeetingURL stores a meeting URL on a booking.
func (s *Store) SetMeetingURL(ctx context.Context, id uuid.UUID, url string) error {
	return s.SetMeetingURLTx(ctx, nil, id, url)
}

// SetMeetingURLTx stores a meeting URL inside the caller's transaction.
func (s *Store) SetMeetingURLTx(ctx context.Context, tx db.Tx, id uuid.UUID, url string) error {
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	return q.SetMeetingURL(ctx, mentoringdb.SetMeetingURLParams{ID: id, Url: &url})
}

// SweepNoShow marks confirmed bookings past cutoff as no-show.
func (s *Store) SweepNoShow(ctx context.Context, cutoff time.Time) error {
	return s.q.SweepNoShow(ctx, cutoff.UTC())
}

// SetBookingBrief stores the pre-session brief snapshot on a booking.
func (s *Store) SetBookingBrief(ctx context.Context, id uuid.UUID, brief []byte) error {
	return s.q.SetBookingBrief(ctx, mentoringdb.SetBookingBriefParams{ID: id, Brief: brief})
}

// GetBookingBrief returns the stored brief JSON, or nil when none is stored.
func (s *Store) GetBookingBrief(ctx context.Context, id uuid.UUID) ([]byte, error) {
	raw, err := s.q.GetBookingBrief(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return raw, nil
}

// LastSessionSummary returns the last completed session summary between a
// mentor and a student, excluding the given booking.
func (s *Store) LastSessionSummary(ctx context.Context, mentorID, studentID, excludeID uuid.UUID) (*domain.BriefLastSession, error) {
	row, err := s.q.LastSessionSummary(ctx, mentoringdb.LastSessionSummaryParams{
		MentorID:  mentorID,
		StudentID: studentID,
		ExcludeID: excludeID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if row.MentorSummary == nil || *row.MentorSummary == "" {
		return nil, nil
	}
	return &domain.BriefLastSession{
		BookingID: row.BookingID,
		Summary:   *row.MentorSummary,
		EndedAt:   row.EndedAt.UTC(),
	}, nil
}
