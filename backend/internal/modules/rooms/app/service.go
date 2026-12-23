// Package app is the rooms use cases.
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Repository is the rooms persistence port.
type Repository interface {
	CreateRoom(ctx context.Context, tx db.Tx, room domain.Room) (domain.Room, error)
	InsertRoomSeq(ctx context.Context, tx db.Tx, roomID uuid.UUID) error
	InsertMember(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID, role domain.MemberRole) (bool, error)
	GetRoom(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Room, error)
	GetMemberRole(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID) (domain.MemberRole, bool, error)
	ClaimSeat(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	ReleaseSeat(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	DeleteMember(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID) (bool, error)
	CountUserMemberships(ctx context.Context, tx db.Tx, userID uuid.UUID) (int, error)
	LockUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error
	ListPublicRooms(ctx context.Context, tx db.Tx, kind, subject string, cursorTime time.Time, cursorID uuid.UUID, cursorSet bool, limit int) ([]domain.Room, error)
	LastSeq(ctx context.Context, tx db.Tx, roomID uuid.UUID) (int64, error)
	SendMessage(ctx context.Context, tx db.Tx, msg domain.Message) (domain.Message, error)
	ListMessagesAfter(ctx context.Context, tx db.Tx, roomID uuid.UUID, afterSeq int64, limit int) ([]domain.Message, error)
}

// TicketIssuer mints a single-use realtime ticket bound to a room.
type TicketIssuer interface {
	IssueRoomTicket(ctx context.Context, userID, roomID uuid.UUID) (value string, expiresAt time.Time, err error)
}

// Deps wires a Service.
type Deps struct {
	Tx      db.TxRunner
	Repo    Repository
	Tickets TicketIssuer
}

// Service implements the rooms use cases.
type Service struct {
	tx      db.TxRunner
	repo    Repository
	tickets TicketIssuer
}

// NewService creates a Service.
func NewService(deps Deps) *Service {
	return &Service{tx: deps.Tx, repo: deps.Repo, tickets: deps.Tickets}
}

// JoinResult is what a successful join returns.
type JoinResult struct {
	WSTicket  string
	ExpiresAt time.Time
	LastSeq   int64
}

// CreateRoom creates a room and adds the caller as host.
func (s *Service) CreateRoom(ctx context.Context, ownerID uuid.UUID, in domain.CreateInput) (domain.Room, error) {
	in = in.Normalize()
	if err := in.Validate(); err != nil {
		return domain.Room{}, err
	}
	room := domain.Room{
		ID:         uuid.New(),
		OwnerID:    ownerID,
		Kind:       in.Kind,
		Title:      in.Title,
		Subject:    in.Subject,
		Visibility: in.Visibility,
		Capacity:   in.Capacity,
		Status:     domain.StatusOpen,
	}
	if in.Visibility == domain.VisibilityInvite {
		code, err := inviteCode()
		if err != nil {
			return domain.Room{}, err
		}
		room.InviteCode = &code
	}
	var out domain.Room
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.repo.LockUser(ctx, tx, ownerID); err != nil {
			return err
		}
		n, err := s.repo.CountUserMemberships(ctx, tx, ownerID)
		if err != nil {
			return err
		}
		if n >= domain.MaxRoomsPerUser {
			return domain.ErrTooManyRooms
		}
		if _, err := s.repo.CreateRoom(ctx, tx, room); err != nil {
			return err
		}
		if err := s.repo.InsertRoomSeq(ctx, tx, room.ID); err != nil {
			return err
		}
		if _, err := s.repo.InsertMember(ctx, tx, room.ID, ownerID, domain.RoleHost); err != nil {
			return err
		}
		claimed, err := s.repo.ClaimSeat(ctx, tx, room.ID)
		if err != nil {
			return err
		}
		if !claimed {
			return domain.ErrRoomFull
		}
		out, err = s.repo.GetRoom(ctx, tx, room.ID)
		return err
	})
	if err != nil {
		return domain.Room{}, err
	}
	return out, nil
}

// GetRoom returns a room if the caller may see it. Invite rooms are hidden
// (404) from non-members.
func (s *Service) GetRoom(ctx context.Context, callerID, roomID uuid.UUID, isAdmin bool) (domain.Room, error) {
	room, err := s.repo.GetRoom(ctx, nil, roomID)
	if err != nil {
		return domain.Room{}, err
	}
	if room.Visibility == domain.VisibilityInvite && !isAdmin && callerID != room.OwnerID {
		if _, ok, err := s.repo.GetMemberRole(ctx, nil, roomID, callerID); err != nil {
			return domain.Room{}, err
		} else if !ok {
			return domain.Room{}, domain.ErrRoomNotFound
		}
	}
	return room, nil
}

// ListRooms lists open public rooms with a keyset cursor.
func (s *Service) ListRooms(ctx context.Context, kind, subject string, cursorTime time.Time, cursorID uuid.UUID, cursorSet bool, limit int) ([]domain.Room, *uuid.UUID, *time.Time, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	items, err := s.repo.ListPublicRooms(ctx, nil, kind, subject, cursorTime, cursorID, cursorSet, limit+1)
	if err != nil {
		return nil, nil, nil, err
	}
	var nextTime *time.Time
	var nextID *uuid.UUID
	if len(items) > limit {
		items = items[:limit]
		last := items[len(items)-1]
		t := last.CreatedAt
		id := last.ID
		nextTime = &t
		nextID = &id
	}
	return items, nextID, nextTime, nil
}

// JoinRoom claims a seat atomically. Joining twice is idempotent.
func (s *Service) JoinRoom(ctx context.Context, userID, roomID uuid.UUID) (JoinResult, error) {
	var out JoinResult
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.repo.LockUser(ctx, tx, userID); err != nil {
			return err
		}
		room, err := s.repo.GetRoom(ctx, tx, roomID)
		if err != nil {
			return err
		}
		if room.Status != domain.StatusOpen {
			return domain.ErrRoomClosed
		}
		_, member, err := s.repo.GetMemberRole(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if !member {
			n, err := s.repo.CountUserMemberships(ctx, tx, userID)
			if err != nil {
				return err
			}
			if n >= domain.MaxRoomsPerUser {
				return domain.ErrTooManyRooms
			}
			inserted, err := s.repo.InsertMember(ctx, tx, roomID, userID, domain.RoleMember)
			if err != nil {
				return err
			}
			if inserted {
				claimed, err := s.repo.ClaimSeat(ctx, tx, roomID)
				if err != nil {
					return err
				}
				if !claimed {
					return domain.ErrRoomFull
				}
			}
		}
		seq, err := s.repo.LastSeq(ctx, tx, roomID)
		if err != nil {
			return err
		}
		out.LastSeq = seq
		return nil
	})
	if err != nil {
		return JoinResult{}, err
	}
	if s.tickets != nil {
		value, expiresAt, err := s.tickets.IssueRoomTicket(ctx, userID, roomID)
		if err != nil {
			return JoinResult{}, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Realtime is not available.", err)
		}
		out.WSTicket = value
		out.ExpiresAt = expiresAt
	}
	return out, nil
}

// LeaveRoom removes a member and frees the seat. The host cannot leave.
func (s *Service) LeaveRoom(ctx context.Context, userID, roomID uuid.UUID) error {
	return s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.repo.GetRoom(ctx, tx, roomID); err != nil {
			return err
		}
		role, member, err := s.repo.GetMemberRole(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if !member {
			return nil
		}
		if role == domain.RoleHost {
			return domain.ErrHostCannotLeave
		}
		deleted, err := s.repo.DeleteMember(ctx, tx, roomID, userID)
		if err != nil {
			return err
		}
		if deleted {
			if _, err := s.repo.ReleaseSeat(ctx, tx, roomID); err != nil {
				return err
			}
		}
		return nil
	})
}

// SendMessage stores a room message with a per-room sequence. A repeated
// client id returns the original message instead of a duplicate.
func (s *Service) SendMessage(ctx context.Context, authorID, roomID uuid.UUID, kind domain.MessageKind, body string, clientID uuid.UUID) (domain.Message, error) {
	if kind == "" {
		kind = domain.MessageChat
	}
	if err := domain.ValidateMessage(kind, body); err != nil {
		return domain.Message{}, err
	}
	if clientID == uuid.Nil {
		clientID = uuid.New()
	}
	var out domain.Message
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.repo.GetRoom(ctx, tx, roomID); err != nil {
			return err
		}
		if _, ok, err := s.repo.GetMemberRole(ctx, tx, roomID, authorID); err != nil {
			return err
		} else if !ok {
			return domain.ErrNotMember
		}
		msg := domain.Message{
			ID:        uuid.New(),
			RoomID:    roomID,
			AuthorID:  authorID,
			Kind:      kind,
			Body:      strings.TrimSpace(body),
			ClientID:  clientID,
			CreatedAt: time.Now().UTC(),
		}
		res, err := s.repo.SendMessage(ctx, tx, msg)
		if err != nil {
			return err
		}
		out = res
		return nil
	})
	if err != nil {
		return domain.Message{}, err
	}
	return out, nil
}

// ListMessages replays a room's messages after a sequence number. Only
// members may read the history.
func (s *Service) ListMessages(ctx context.Context, callerID, roomID uuid.UUID, afterSeq int64, limit int) ([]domain.Message, error) {
	if afterSeq < 0 {
		return nil, domain.ErrInvalidMessage
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var out []domain.Message
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if _, err := s.repo.GetRoom(ctx, tx, roomID); err != nil {
			return err
		}
		if _, ok, err := s.repo.GetMemberRole(ctx, tx, roomID, callerID); err != nil {
			return err
		} else if !ok {
			return domain.ErrNotMember
		}
		v, err := s.repo.ListMessagesAfter(ctx, tx, roomID, afterSeq, limit)
		if err != nil {
			return err
		}
		out = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// IsMember reports whether the user is a member of the room. The socket
// gateway uses it to re-check room subscriptions.
func (s *Service) IsMember(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	_, ok, err := s.repo.GetMemberRole(ctx, nil, roomID, userID)
	if err != nil {
		return false, err
	}
	return ok, nil
}

func inviteCode() (string, error) {
	raw := make([]byte, 8)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

// MapError translates domain errors to transport errors.
func MapError(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return err
	}
	switch {
	case errors.Is(err, domain.ErrRoomNotFound):
		return apperr.NotFound("the room does not exist")
	case errors.Is(err, domain.ErrRoomFull):
		return apperr.Conflict("room_full", "The room is full.")
	case errors.Is(err, domain.ErrTooManyRooms):
		return apperr.Conflict("room_limit", "You are in too many rooms.")
	case errors.Is(err, domain.ErrRoomClosed), errors.Is(err, domain.ErrHostCannotLeave):
		return apperr.Conflict("invalid_state", err.Error())
	case errors.Is(err, domain.ErrNotMember):
		return apperr.Wrap(apperr.KindForbidden, "forbidden", "You are not a member of this room.", err)
	case errors.Is(err, domain.ErrInvalidRoom), errors.Is(err, domain.ErrInvalidMessage):
		return apperr.Wrap(apperr.KindValidation, "validation_failed", err.Error(), err)
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "rooms request failed", err)
	}
}
