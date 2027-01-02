package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	roomsdb "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

func tsPtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time.UTC()
	return &v
}

func ts(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: t.UTC(), Valid: true}
}

func toSession(s roomsdb.RoomsSession) domain.Session {
	return domain.Session{
		ID:          s.ID,
		RoomID:      s.RoomID,
		StartsAt:    s.StartsAt.UTC(),
		DurationMin: int(s.DurationMin),
		State:       domain.SessionState(s.State),
		StartedAt:   tsPtr(s.StartedAt),
		EndedAt:     tsPtr(s.EndedAt),
		RemindedAt:  tsPtr(s.RemindedAt),
	}
}

func toSessionGoal(g roomsdb.RoomsSessionGoal) domain.SessionGoal {
	return domain.SessionGoal{
		SessionID: g.SessionID,
		UserID:    g.UserID,
		Goal:      g.Goal,
		Achieved:  g.Achieved,
	}
}

// ScheduleSession inserts a scheduled session.
func (s *Store) ScheduleSession(ctx context.Context, tx db.Tx, session domain.Session) (domain.Session, error) {
	row, err := s.qtx(tx).ScheduleSession(ctx, roomsdb.ScheduleSessionParams{
		ID:          session.ID,
		RoomID:      session.RoomID,
		StartsAt:    session.StartsAt.UTC(),
		DurationMin: int16(session.DurationMin), // #nosec G115 -- domain validates 5..240
	})
	if err != nil {
		return domain.Session{}, err
	}
	return toSession(row), nil
}

// GetSession loads one session.
func (s *Store) GetSession(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Session, error) {
	row, err := s.qtx(tx).GetSession(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	return toSession(row), nil
}

// StartSession moves scheduled -> running; false means the state guard missed.
func (s *Store) StartSession(ctx context.Context, tx db.Tx, id uuid.UUID, now time.Time) (domain.Session, bool, error) {
	row, err := s.qtx(tx).StartSession(ctx, roomsdb.StartSessionParams{
		StartedAt: ts(&now),
		ID:        id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, false, nil
	}
	if err != nil {
		return domain.Session{}, false, err
	}
	return toSession(row), true, nil
}

// EndSession moves running -> ended; false means the state guard missed.
func (s *Store) EndSession(ctx context.Context, tx db.Tx, id uuid.UUID, now time.Time) (domain.Session, bool, error) {
	row, err := s.qtx(tx).EndSession(ctx, roomsdb.EndSessionParams{
		EndedAt: ts(&now),
		ID:      id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, false, nil
	}
	if err != nil {
		return domain.Session{}, false, err
	}
	return toSession(row), true, nil
}

// ListRunningDueSessions returns running sessions past their duration.
func (s *Store) ListRunningDueSessions(ctx context.Context, tx db.Tx, now time.Time) ([]domain.Session, error) {
	rows, err := s.qtx(tx).ListRunningDueSessions(ctx, now.UTC())
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, 0, len(rows))
	for _, r := range rows {
		out = append(out, toSession(r))
	}
	return out, nil
}

// ListSessionParticipants returns everyone who wrote a goal or checked in.
func (s *Store) ListSessionParticipants(ctx context.Context, tx db.Tx, sessionID uuid.UUID) ([]domain.SessionGoal, error) {
	rows, err := s.qtx(tx).ListSessionParticipants(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.SessionGoal, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.SessionGoal{
			SessionID: sessionID,
			UserID:    r.UserID,
			Goal:      r.Goal,
			Achieved:  r.Achieved,
		})
	}
	return out, nil
}

// UpsertSessionGoal stores a member's goal without clearing their check-in.
func (s *Store) UpsertSessionGoal(ctx context.Context, tx db.Tx, sessionID, userID uuid.UUID, goal string) (domain.SessionGoal, error) {
	row, err := s.qtx(tx).UpsertSessionGoal(ctx, roomsdb.UpsertSessionGoalParams{
		SessionID: sessionID,
		UserID:    userID,
		Goal:      goal,
	})
	if err != nil {
		return domain.SessionGoal{}, err
	}
	return toSessionGoal(row), nil
}

// CheckinSessionGoal marks a member's goal achieved or not.
func (s *Store) CheckinSessionGoal(ctx context.Context, tx db.Tx, sessionID, userID uuid.UUID, achieved bool) (domain.SessionGoal, error) {
	row, err := s.qtx(tx).CheckinSessionGoal(ctx, roomsdb.CheckinSessionGoalParams{
		SessionID: sessionID,
		UserID:    userID,
		Achieved:  &achieved,
	})
	if err != nil {
		return domain.SessionGoal{}, err
	}
	return toSessionGoal(row), nil
}

// ClaimDueSessionReminders marks sessions starting within ten minutes.
func (s *Store) ClaimDueSessionReminders(ctx context.Context, tx db.Tx, now time.Time) ([]domain.Session, error) {
	rows, err := s.qtx(tx).ClaimDueSessionReminders(ctx, now.UTC())
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, 0, len(rows))
	for _, r := range rows {
		out = append(out, toSession(r))
	}
	return out, nil
}

// CurrentSession returns the running or next session, if there is one.
func (s *Store) CurrentSession(ctx context.Context, tx db.Tx, roomID uuid.UUID, now time.Time) (domain.Session, bool, error) {
	row, err := s.qtx(tx).GetCurrentSession(ctx, roomsdb.GetCurrentSessionParams{RoomID: roomID, Now: now.UTC()})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Session{}, false, nil
	}
	if err != nil {
		return domain.Session{}, false, err
	}
	return toSession(row), true, nil
}
