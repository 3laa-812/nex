package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// MemberDirectory resolves the display names of accounts. Accounts that are no
// longer active are left out of the result.
type MemberDirectory interface {
	DisplayNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// MemberView is a member as one particular caller may see them.
type MemberView struct {
	domain.Member
	DisplayName string
	// ShowMuted is true for the host and for the caller's own entry.
	ShowMuted bool
}

// CurrentSession is the running or next session of a room with its goals.
type CurrentSession struct {
	// Now lets clients correct their own clock against the server's.
	Now     time.Time
	Session *domain.Session
	Goals   []domain.SessionGoal
}

// ListMyRooms returns the open rooms the caller holds a seat in. The seat
// limit keeps the list short, so it is not paginated.
func (s *Service) ListMyRooms(ctx context.Context, userID uuid.UUID) ([]domain.Room, error) {
	return s.repo.ListMemberRooms(ctx, nil, userID)
}

// ListMembers returns the members of a room, host first.
func (s *Service) ListMembers(ctx context.Context, callerID, roomID uuid.UUID, isAdmin bool) ([]MemberView, error) {
	role, err := s.requireMember(ctx, nil, roomID, callerID, isAdmin)
	if err != nil {
		return nil, err
	}
	members, err := s.repo.ListRoomMembers(ctx, nil, roomID)
	if err != nil {
		return nil, err
	}
	names := map[uuid.UUID]string{}
	if s.members != nil {
		ids := make([]uuid.UUID, len(members))
		for i, m := range members {
			ids[i] = m.UserID
		}
		if names, err = s.members.DisplayNames(ctx, ids); err != nil {
			return nil, err
		}
	}
	out := make([]MemberView, len(members))
	for i, m := range members {
		out[i] = MemberView{
			Member:      m,
			DisplayName: names[m.UserID],
			ShowMuted:   role == domain.RoleHost || m.UserID == callerID,
		}
	}
	return out, nil
}

// CurrentSession returns the running session, or else the next scheduled one,
// so that someone who joins late sees the timer.
func (s *Service) CurrentSession(ctx context.Context, callerID, roomID uuid.UUID) (CurrentSession, error) {
	out := CurrentSession{Now: s.now(), Goals: []domain.SessionGoal{}}
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.requireMember(ctx, tx, roomID, callerID, false); err != nil {
			return err
		}
		session, ok, err := s.repo.CurrentSession(ctx, tx, roomID, out.Now)
		if err != nil || !ok {
			return err
		}
		goals, err := s.repo.ListSessionParticipants(ctx, tx, session.ID)
		if err != nil {
			return err
		}
		out.Session, out.Goals = &session, goals
		return nil
	})
	if err != nil {
		return CurrentSession{}, err
	}
	return out, nil
}

// requireMember hides invite rooms from outsiders, the same way GetRoom does.
// An admin who is not a member passes with an empty role.
func (s *Service) requireMember(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID, isAdmin bool) (domain.MemberRole, error) {
	room, err := s.repo.GetRoom(ctx, tx, roomID)
	if err != nil {
		return "", err
	}
	role, ok, err := s.repo.GetMemberRole(ctx, tx, roomID, userID)
	switch {
	case err != nil:
		return "", err
	case ok || isAdmin:
		return role, nil
	case room.Visibility == domain.VisibilityInvite:
		return "", domain.ErrRoomNotFound
	default:
		return "", domain.ErrNotMember
	}
}
