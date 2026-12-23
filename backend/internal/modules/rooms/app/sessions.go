package app

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// TimerPublisher broadcasts authoritative timer events to room sockets. The
// API and worker wire a Redis pub/sub adapter; tests use a fake.
type TimerPublisher interface {
	PublishTimer(ctx context.Context, ev domain.TimerEvent) error
}

// ScheduleSession creates a scheduled session. Only the room host may call it.
func (s *Service) ScheduleSession(ctx context.Context, callerID, roomID uuid.UUID, startsAt time.Time, durationMin int) (domain.Session, error) {
	startsAt = startsAt.UTC()
	if err := domain.ValidateSchedule(startsAt, durationMin); err != nil {
		return domain.Session{}, err
	}
	session := domain.Session{
		ID:          uuid.New(),
		RoomID:      roomID,
		StartsAt:    startsAt,
		DurationMin: durationMin,
		State:       domain.SessionScheduled,
	}
	var out domain.Session
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		room, err := s.repo.GetRoom(ctx, tx, roomID)
		if err != nil {
			return err
		}
		if room.Status != domain.StatusOpen {
			return domain.ErrRoomClosed
		}
		if err := s.requireHost(ctx, tx, roomID, callerID); err != nil {
			return err
		}
		out, err = s.repo.ScheduleSession(ctx, tx, session)
		return err
	})
	if err != nil {
		return domain.Session{}, err
	}
	return out, nil
}

// StartSession moves a scheduled session to running with server time.
func (s *Service) StartSession(ctx context.Context, callerID, sessionID uuid.UUID) (domain.Session, error) {
	now := s.now()
	var out domain.Session
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		session, err := s.repo.GetSession(ctx, tx, sessionID)
		if err != nil {
			return err
		}
		if err := s.requireHost(ctx, tx, session.RoomID, callerID); err != nil {
			return err
		}
		updated, ok, err := s.repo.StartSession(ctx, tx, sessionID, now)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrInvalidSessionState
		}
		out = updated
		return nil
	})
	if err != nil {
		return domain.Session{}, err
	}
	s.publishTimer(ctx, out, now)
	return out, nil
}

// EndSession moves a running session to ended, records attendee minutes and
// appends room.session.ended in the same transaction.
func (s *Service) EndSession(ctx context.Context, callerID, sessionID uuid.UUID) (domain.Session, error) {
	now := s.now()
	var out domain.Session
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		session, err := s.repo.GetSession(ctx, tx, sessionID)
		if err != nil {
			return err
		}
		if err := s.requireHost(ctx, tx, session.RoomID, callerID); err != nil {
			return err
		}
		ended, err := s.endSessionTx(ctx, tx, sessionID, now)
		if err != nil {
			return err
		}
		out = ended
		return nil
	})
	if err != nil {
		return domain.Session{}, err
	}
	s.publishTimer(ctx, out, now)
	return out, nil
}

// endSessionTx applies the guarded running -> ended transition and its event.
func (s *Service) endSessionTx(ctx context.Context, tx db.Tx, sessionID uuid.UUID, now time.Time) (domain.Session, error) {
	ended, ok, err := s.repo.EndSession(ctx, tx, sessionID, now)
	if err != nil {
		return domain.Session{}, err
	}
	if !ok {
		return domain.Session{}, domain.ErrInvalidSessionState
	}
	participants, err := s.repo.ListSessionParticipants(ctx, tx, sessionID)
	if err != nil {
		return domain.Session{}, err
	}
	minutes := 0
	if ended.StartedAt != nil && ended.EndedAt != nil {
		minutes = int(ended.EndedAt.Sub(*ended.StartedAt) / time.Minute)
		if minutes < 0 {
			minutes = 0
		}
	}
	attendees := make([]domain.Attendee, 0, len(participants))
	for _, p := range participants {
		attendees = append(attendees, domain.Attendee{UserID: p.UserID, Minutes: minutes})
	}
	if s.events != nil {
		if err := s.events.Append(ctx, tx, roomSessionEndedEvent(ended, attendees, now)); err != nil {
			return domain.Session{}, err
		}
	}
	return ended, nil
}

// AutoEndDue ends every running session past its duration. It is called by the
// worker each minute; a session already ended by the host is skipped.
func (s *Service) AutoEndDue(ctx context.Context, now time.Time) ([]domain.Session, error) {
	now = now.UTC()
	var ended []domain.Session
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		due, err := s.repo.ListRunningDueSessions(ctx, tx, now)
		if err != nil {
			return err
		}
		for _, session := range due {
			out, err := s.endSessionTx(ctx, tx, session.ID, now)
			if errors.Is(err, domain.ErrInvalidSessionState) {
				continue
			}
			if err != nil {
				return err
			}
			ended = append(ended, out)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, session := range ended {
		s.publishTimer(ctx, session, now)
	}
	return ended, nil
}

// RemindDue claims scheduled sessions that start within ten minutes and marks
// them reminded. The worker sends the notifications; claiming once makes a
// retry harmless.
func (s *Service) RemindDue(ctx context.Context, now time.Time) ([]domain.Session, error) {
	now = now.UTC()
	var out []domain.Session
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.repo.ClaimDueSessionReminders(ctx, tx, now)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// PutSessionGoal stores the caller's goal for a session. Goals are written at
// the start, so they are accepted while scheduled or running.
func (s *Service) PutSessionGoal(ctx context.Context, callerID, sessionID uuid.UUID, goal string) (domain.SessionGoal, error) {
	clean, err := domain.NormalizeGoal(goal)
	if err != nil {
		return domain.SessionGoal{}, err
	}
	var out domain.SessionGoal
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		session, err := s.repo.GetSession(ctx, tx, sessionID)
		if err != nil {
			return err
		}
		if session.State != domain.SessionScheduled && session.State != domain.SessionRunning {
			return domain.ErrInvalidSessionState
		}
		if _, member, err := s.repo.GetMemberRole(ctx, tx, session.RoomID, callerID); err != nil {
			return err
		} else if !member {
			return domain.ErrNotMember
		}
		out, err = s.repo.UpsertSessionGoal(ctx, tx, sessionID, callerID, clean)
		return err
	})
	if err != nil {
		return domain.SessionGoal{}, err
	}
	return out, nil
}

// SessionCheckin marks the caller's goal achieved or not. It is accepted while
// the session is running or just after it ended.
func (s *Service) SessionCheckin(ctx context.Context, callerID, sessionID uuid.UUID, achieved bool) (domain.SessionGoal, error) {
	var out domain.SessionGoal
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		session, err := s.repo.GetSession(ctx, tx, sessionID)
		if err != nil {
			return err
		}
		if session.State != domain.SessionRunning && session.State != domain.SessionEnded {
			return domain.ErrInvalidSessionState
		}
		if _, member, err := s.repo.GetMemberRole(ctx, tx, session.RoomID, callerID); err != nil {
			return err
		} else if !member {
			return domain.ErrNotMember
		}
		out, err = s.repo.CheckinSessionGoal(ctx, tx, sessionID, callerID, achieved)
		return err
	})
	if err != nil {
		return domain.SessionGoal{}, err
	}
	return out, nil
}

func (s *Service) requireHost(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID) error {
	role, ok, err := s.repo.GetMemberRole(ctx, tx, roomID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotMember
	}
	if role != domain.RoleHost {
		return domain.ErrNotHost
	}
	return nil
}

func (s *Service) publishTimer(ctx context.Context, session domain.Session, now time.Time) {
	if s.realtime == nil {
		return
	}
	ev := domain.TimerEvent{
		SessionID:   session.ID,
		RoomID:      session.RoomID,
		State:       session.State,
		StartedAt:   session.StartedAt,
		DurationSec: session.DurationMin * 60,
		ServerNow:   now.UTC(),
	}
	_ = s.realtime.PublishTimer(ctx, ev)
}
