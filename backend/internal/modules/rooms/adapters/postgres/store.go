// Package postgres is the rooms persistence adapter.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	roomsdb "github.com/3laa-812/nex/backend/internal/modules/rooms/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store implements the rooms app repository.
type Store struct {
	pool *pgxpool.Pool
	q    *roomsdb.Queries
}

// NewStore creates a Store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: roomsdb.New(pool)}
}

func (s *Store) qtx(tx db.Tx) *roomsdb.Queries {
	if tx == nil {
		return s.q
	}
	return s.q.WithTx(tx)
}

func toRoom(r roomsdb.RoomsRoom) domain.Room {
	return domain.Room{
		ID:          r.ID,
		OwnerID:     r.OwnerID,
		Kind:        domain.RoomKind(r.Kind),
		Title:       r.Title,
		Subject:     r.Subject,
		Visibility:  domain.Visibility(r.Visibility),
		InviteCode:  r.InviteCode,
		Capacity:    int(r.Capacity),
		MemberCount: int(r.MemberCount),
		Status:      domain.RoomStatus(r.Status),
		Schedule:    r.Schedule,
		Version:     int(r.Version),
		CreatedAt:   r.CreatedAt.UTC(),
	}
}

// CreateRoom inserts a new room.
func (s *Store) CreateRoom(ctx context.Context, tx db.Tx, room domain.Room) (domain.Room, error) {
	subject := room.Subject
	if len(subject) == 0 {
		subject = json.RawMessage(`{}`)
	}
	row, err := s.qtx(tx).CreateRoom(ctx, roomsdb.CreateRoomParams{
		ID:         room.ID,
		OwnerID:    room.OwnerID,
		Kind:       string(room.Kind),
		Title:      room.Title,
		Subject:    subject,
		Visibility: string(room.Visibility),
		InviteCode: room.InviteCode,
		Capacity:   int32(room.Capacity), // #nosec G115 -- bounded by domain validation
	})
	if err != nil {
		return domain.Room{}, err
	}
	return toRoom(row), nil
}

// InsertRoomSeq creates the message sequence row for a room.
func (s *Store) InsertRoomSeq(ctx context.Context, tx db.Tx, roomID uuid.UUID) error {
	return s.qtx(tx).InsertRoomSeq(ctx, roomID)
}

// InsertMember adds a membership membership row; true means it was new.
func (s *Store) InsertMember(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID, role domain.MemberRole) (bool, error) {
	n, err := s.qtx(tx).InsertMember(ctx, roomsdb.InsertMemberParams{
		RoomID: roomID,
		UserID: userID,
		Role:   string(role),
	})
	return n > 0, err
}

// GetRoom loads one room.
func (s *Store) GetRoom(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Room, error) {
	row, err := s.qtx(tx).GetRoom(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	if err != nil {
		return domain.Room{}, err
	}
	return toRoom(row), nil
}

// GetMemberRole returns a user's role when they are a member.
func (s *Store) GetMemberRole(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID) (domain.MemberRole, bool, error) {
	role, err := s.qtx(tx).GetMemberRole(ctx, roomsdb.GetMemberRoleParams{
		RoomID: roomID,
		UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return domain.MemberRole(role), true, nil
}

// ClaimSeat increments member_count only when a seat is free.
func (s *Store) ClaimSeat(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	n, err := s.qtx(tx).ClaimSeat(ctx, id)
	return n > 0, err
}

// ReleaseSeat decrements member_count without going below zero.
func (s *Store) ReleaseSeat(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	n, err := s.qtx(tx).ReleaseSeat(ctx, id)
	return n > 0, err
}

// DeleteMember removes a membership row; true means a row was removed.
func (s *Store) DeleteMember(ctx context.Context, tx db.Tx, roomID, userID uuid.UUID) (bool, error) {
	n, err := s.qtx(tx).DeleteMember(ctx, roomsdb.DeleteMemberParams{
		RoomID: roomID,
		UserID: userID,
	})
	return n > 0, err
}

// CloseRoom flips an open room to closed; a closed room is ErrRoomClosed.
func (s *Store) CloseRoom(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Room, error) {
	row, err := s.qtx(tx).CloseRoom(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Room{}, domain.ErrRoomClosed
	}
	if err != nil {
		return domain.Room{}, err
	}
	return toRoom(row), nil
}

// CountUserMemberships counts the rooms a user is currently in.
func (s *Store) CountUserMemberships(ctx context.Context, tx db.Tx, userID uuid.UUID) (int, error) {
	n, err := s.qtx(tx).CountUserMemberships(ctx, userID)
	return int(n), err
}

// LockUser serializes joins for one user inside the transaction.
func (s *Store) LockUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	return s.qtx(tx).LockRoomUser(ctx, userID.String())
}

// ListPublicRooms lists open public rooms with a keyset cursor.
func (s *Store) ListPublicRooms(ctx context.Context, tx db.Tx, kind, subject string, cursorTime time.Time, cursorID uuid.UUID, cursorSet bool, limit int) ([]domain.Room, error) {
	rows, err := s.qtx(tx).ListPublicRooms(ctx, roomsdb.ListPublicRoomsParams{
		Kind:       kind,
		Subject:    subject,
		CursorSet:  cursorSet,
		CursorTime: cursorTime.UTC(),
		CursorID:   cursorID,
		Lim:        int32(limit), // #nosec G115 -- bounded by the app
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Room, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRoom(r))
	}
	return out, nil
}

// LastSeq returns the room's latest message sequence, or 0.
func (s *Store) LastSeq(ctx context.Context, tx db.Tx, roomID uuid.UUID) (int64, error) {
	seq, err := s.qtx(tx).GetRoomLastSeq(ctx, roomID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return seq, err
}

func toMessage(id, roomID uuid.UUID, seq int64, authorID uuid.UUID, kind, body string, clientID uuid.UUID, createdAt time.Time) domain.Message {
	return domain.Message{
		ID:        id,
		RoomID:    roomID,
		Seq:       seq,
		AuthorID:  authorID,
		Kind:      domain.MessageKind(kind),
		Body:      body,
		ClientID:  clientID,
		CreatedAt: createdAt.UTC(),
	}
}

// SendMessage allocates the next room sequence and inserts the message. The
// client id is checked under an advisory lock, so a retry returns the first
// message and never gets a second sequence.
func (s *Store) SendMessage(ctx context.Context, tx db.Tx, msg domain.Message) (domain.Message, error) {
	q := s.qtx(tx)
	if err := q.LockMessageClient(ctx, roomsdb.LockMessageClientParams{
		RoomID:   msg.RoomID.String(),
		ClientID: msg.ClientID.String(),
	}); err != nil {
		return domain.Message{}, err
	}
	existing, err := q.GetMessageByClientID(ctx, roomsdb.GetMessageByClientIDParams{
		RoomID:   msg.RoomID,
		ClientID: msg.ClientID,
	})
	if err == nil {
		return toMessage(existing.ID, existing.RoomID, existing.Seq, existing.AuthorID, existing.Kind, existing.Body, existing.ClientID, existing.CreatedAt), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Message{}, err
	}
	seq, err := q.NextRoomSeq(ctx, msg.RoomID)
	if errors.Is(err, pgx.ErrNoRows) {
		if err := q.InsertRoomSeq(ctx, msg.RoomID); err != nil {
			return domain.Message{}, err
		}
		seq, err = q.NextRoomSeq(ctx, msg.RoomID)
	}
	if err != nil {
		return domain.Message{}, err
	}
	row, err := q.InsertMessage(ctx, roomsdb.InsertMessageParams{
		RoomID:    msg.RoomID,
		Seq:       seq,
		ID:        msg.ID,
		AuthorID:  msg.AuthorID,
		Kind:      string(msg.Kind),
		Body:      msg.Body,
		ClientID:  msg.ClientID,
		CreatedAt: msg.CreatedAt,
	})
	if err != nil {
		return domain.Message{}, err
	}
	return toMessage(row.ID, row.RoomID, row.Seq, row.AuthorID, row.Kind, row.Body, row.ClientID, row.CreatedAt), nil
}

// ListMessagesAfter returns messages with seq greater than afterSeq, oldest
// first.
func (s *Store) ListMessagesAfter(ctx context.Context, tx db.Tx, roomID uuid.UUID, afterSeq int64, limit int) ([]domain.Message, error) {
	rows, err := s.qtx(tx).ListMessagesAfter(ctx, roomsdb.ListMessagesAfterParams{
		RoomID:   roomID,
		AfterSeq: afterSeq,
		Lim:      int32(limit), // #nosec G115 -- bounded by the app
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Message, 0, len(rows))
	for _, r := range rows {
		out = append(out, toMessage(r.ID, r.RoomID, r.Seq, r.AuthorID, r.Kind, r.Body, r.ClientID, r.CreatedAt))
	}
	return out, nil
}

// ListMemberRooms returns the open rooms userID holds a seat in.
func (s *Store) ListMemberRooms(ctx context.Context, tx db.Tx, userID uuid.UUID) ([]domain.Room, error) {
	rows, err := s.qtx(tx).ListMemberRooms(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Room, 0, len(rows))
	for _, r := range rows {
		out = append(out, toRoom(r))
	}
	return out, nil
}

// ListRoomMembers returns a room's members, host first.
func (s *Store) ListRoomMembers(ctx context.Context, tx db.Tx, roomID uuid.UUID) ([]domain.Member, error) {
	rows, err := s.qtx(tx).ListRoomMembers(ctx, roomID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Member, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Member{
			UserID: r.UserID, Role: domain.MemberRole(r.Role), Muted: r.Muted, JoinedAt: r.JoinedAt.UTC(),
		})
	}
	return out, nil
}
