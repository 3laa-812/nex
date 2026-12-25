package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	mentoringdb "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// GetSessionNotes loads notes for a booking.
func (s *Store) GetSessionNotes(ctx context.Context, bookingID uuid.UUID) (domain.SessionNotes, error) {
	r, err := s.q.GetSessionNotes(ctx, bookingID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.SessionNotes{BookingID: bookingID, Version: 0}, nil
		}
		return domain.SessionNotes{}, err
	}
	out := domain.SessionNotes{
		BookingID: r.BookingID,
		Version:   int(r.Version),
		UpdatedAt: r.UpdatedAt.UTC(),
	}
	if r.MentorSummary != nil {
		v := *r.MentorSummary
		out.MentorSummary = &v
	}
	if r.StudentNotes != nil {
		v := *r.StudentNotes
		out.StudentNotes = &v
	}
	return out, nil
}

// UpsertSessionNotes updates notes with optimistic concurrency.
func (s *Store) UpsertSessionNotes(ctx context.Context, bookingID uuid.UUID, mentorSummary, studentNotes *string, expectedVersion int) (int, error) {
	n, err := s.q.UpsertSessionNotes(ctx, mentoringdb.UpsertSessionNotesParams{
		BookingID:       bookingID,
		MentorSummary:   mentorSummary,
		StudentNotes:    studentNotes,
		ExpectedVersion: int32(expectedVersion), //nolint:gosec
	})
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, domain.ErrVersionConflict
	}
	// return new version
	sn, err := s.q.GetSessionNotes(ctx, bookingID)
	if err != nil {
		return 0, err
	}
	return int(sn.Version), nil
}

// GetActionItem loads one action item.
func (s *Store) GetActionItem(ctx context.Context, id uuid.UUID) (domain.ActionItem, error) {
	r, err := s.q.GetActionItem(ctx, id)
	if err != nil {
		return domain.ActionItem{}, err
	}
	ai := domain.ActionItem{
		ID:        r.ID,
		BookingID: r.BookingID,
		StudentID: r.StudentID,
		MentorID:  r.MentorID,
		Title:     r.Title,
		State:     domain.ActionItemState(r.State),
		CreatedAt: r.CreatedAt.UTC(),
	}
	if r.DueAt.Valid {
		t := r.DueAt.Time.UTC()
		ai.DueAt = &t
	}
	if r.TopicID != nil {
		tid := *r.TopicID
		ai.TopicID = &tid
	}
	if r.CompletedAt.Valid {
		t := r.CompletedAt.Time.UTC()
		ai.CompletedAt = &t
	}
	return ai, nil
}

// ListActionItemsForUser returns action items for a user.
func (s *Store) ListActionItemsForUser(ctx context.Context, userID uuid.UUID, state string, limit int) ([]domain.ActionItem, error) {
	rs, err := s.q.ListActionItemsForUser(ctx, mentoringdb.ListActionItemsForUserParams{
		UserID: userID,
		State:  state,
		Lim:    int32(limit), //nolint:gosec
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.ActionItem, 0, len(rs))
	for _, r := range rs {
		ai := domain.ActionItem{
			ID:        r.ID,
			BookingID: r.BookingID,
			StudentID: r.StudentID,
			MentorID:  r.MentorID,
			Title:     r.Title,
			State:     domain.ActionItemState(r.State),
			CreatedAt: r.CreatedAt.UTC(),
		}
		if r.DueAt.Valid {
			t := r.DueAt.Time.UTC()
			ai.DueAt = &t
		}
		if r.CompletedAt.Valid {
			t := r.CompletedAt.Time.UTC()
			ai.CompletedAt = &t
		}
		if r.TopicID != nil {
			v := *r.TopicID
			ai.TopicID = &v
		}
		out = append(out, ai)
	}
	return out, nil
}

// ListActionItems returns action items for a booking.
func (s *Store) ListActionItems(ctx context.Context, bookingID uuid.UUID) ([]domain.ActionItem, error) {
	rows, err := s.q.ListActionItems(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ActionItem, 0, len(rows))
	for _, r := range rows {
		ai := domain.ActionItem{
			ID:        r.ID,
			BookingID: r.BookingID,
			StudentID: r.StudentID,
			MentorID:  r.MentorID,
			Title:     r.Title,
			State:     domain.ActionItemState(r.State),
			CreatedAt: r.CreatedAt.UTC(),
		}
		if r.DueAt.Valid {
			t := r.DueAt.Time.UTC()
			ai.DueAt = &t
		}
		if r.TopicID != nil {
			tid := *r.TopicID
			ai.TopicID = &tid
		}
		if r.CompletedAt.Valid {
			t := r.CompletedAt.Time.UTC()
			ai.CompletedAt = &t
		}
		out = append(out, ai)
	}
	return out, nil
}

// CreateActionItem inserts an action item.
func (s *Store) CreateActionItem(ctx context.Context, bookingID, studentID, mentorID uuid.UUID, title string, dueAt *time.Time, topicID *uuid.UUID) (uuid.UUID, error) {
	return s.CreateActionItemTx(ctx, nil, bookingID, studentID, mentorID, title, dueAt, topicID)
}

// CreateActionItemTx inserts an action item inside the caller's transaction.
func (s *Store) CreateActionItemTx(ctx context.Context, tx db.Tx, bookingID, studentID, mentorID uuid.UUID, title string, dueAt *time.Time, topicID *uuid.UUID) (uuid.UUID, error) {
	id := uuid.New()
	var dueArg pgtype.Timestamptz
	if dueAt != nil {
		dueArg = pgtype.Timestamptz{Time: dueAt.UTC(), Valid: true}
	}
	var topicArg *uuid.UUID
	if topicID != nil {
		t := *topicID
		topicArg = &t
	}
	q := s.q
	if tx != nil {
		q = q.WithTx(tx)
	}
	_, err := q.InsertActionItem(ctx, mentoringdb.InsertActionItemParams{
		ID:        id,
		BookingID: bookingID,
		StudentID: studentID,
		MentorID:  mentorID,
		Title:     title,
		DueAt:     dueArg,
		TopicID:   topicArg,
	})
	if err != nil {
		return uuid.Nil, err
	}
	return id, nil
}

// UpdateActionItem updates state/completed_at.
func (s *Store) UpdateActionItem(ctx context.Context, id, callerID uuid.UUID, state domain.ActionItemState) (bool, error) {
	var completed pgtype.Timestamptz
	if state == domain.ActionItemDone {
		completed = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	}
	n, err := s.q.UpdateActionItem(ctx, mentoringdb.UpdateActionItemParams{
		ID:          id,
		State:       string(state),
		CompletedAt: completed,
		CallerID:    callerID,
	})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ListFeedback returns feedback for a booking.
func (s *Store) ListFeedback(ctx context.Context, bookingID uuid.UUID) ([]domain.Feedback, error) {
	rows, err := s.q.ListFeedback(ctx, bookingID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Feedback, 0, len(rows))
	for _, r := range rows {
		fb := domain.Feedback{
			BookingID: r.BookingID,
			AuthorID:  r.AuthorID,
			Rating:    int(r.Rating),
			CreatedAt: r.CreatedAt.UTC(),
		}
		if r.WouldRebook != nil {
			v := *r.WouldRebook
			fb.WouldRebook = &v
		}
		if r.Comment != nil {
			v := *r.Comment
			fb.Comment = &v
		}
		out = append(out, fb)
	}
	return out, nil
}

// CreateFeedback inserts feedback (duplicate -> error).
func (s *Store) CreateFeedback(ctx context.Context, bookingID, authorID uuid.UUID, rating int, wouldRebook *bool, comment *string) error {
	_, err := s.q.InsertFeedback(ctx, mentoringdb.InsertFeedbackParams{
		BookingID:   bookingID,
		AuthorID:    authorID,
		Rating:      int16(rating), //nolint:gosec
		WouldRebook: wouldRebook,
		Comment:     comment,
	})
	if err != nil {
		// detect unique violation
		if isUniqueViolation(err) {
			return domain.ErrDuplicateFeedback
		}
		return err
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}
