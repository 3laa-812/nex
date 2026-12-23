package app

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeTx struct{ repo *fakeRepo }

// Run snapshots the in-memory repo and restores it when the use case fails,
// so the test checks the same rollback the real transaction gives.
func (t fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	rooms := make(map[uuid.UUID]domain.Room, len(t.repo.rooms))
	for id, r := range t.repo.rooms {
		rooms[id] = r
	}
	members := make(map[uuid.UUID]map[uuid.UUID]domain.MemberRole, len(t.repo.members))
	for rid, m := range t.repo.members {
		cp := make(map[uuid.UUID]domain.MemberRole, len(m))
		for uid, role := range m {
			cp[uid] = role
		}
		members[rid] = cp
	}
	seq := make(map[uuid.UUID]int64, len(t.repo.seq))
	for rid, s := range t.repo.seq {
		seq[rid] = s
	}
	if err := fn(ctx, nil); err != nil {
		t.repo.rooms = rooms
		t.repo.members = members
		t.repo.seq = seq
		return err
	}
	return nil
}

// fakeRepo is an in-memory Repository for the service tests.
type fakeRepo struct {
	rooms    map[uuid.UUID]domain.Room
	members  map[uuid.UUID]map[uuid.UUID]domain.MemberRole
	seq      map[uuid.UUID]int64
	messages []domain.Message
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		rooms:   map[uuid.UUID]domain.Room{},
		members: map[uuid.UUID]map[uuid.UUID]domain.MemberRole{},
		seq:     map[uuid.UUID]int64{},
	}
}

func (r *fakeRepo) CreateRoom(_ context.Context, _ db.Tx, room domain.Room) (domain.Room, error) {
	room.MemberCount = 0
	room.Version = 1
	room.CreatedAt = time.Now().UTC()
	r.rooms[room.ID] = room
	return room, nil
}

func (r *fakeRepo) InsertRoomSeq(_ context.Context, _ db.Tx, roomID uuid.UUID) error {
	r.seq[roomID] = 0
	return nil
}

func (r *fakeRepo) InsertMember(_ context.Context, _ db.Tx, roomID, userID uuid.UUID, role domain.MemberRole) (bool, error) {
	if r.members[roomID] == nil {
		r.members[roomID] = map[uuid.UUID]domain.MemberRole{}
	}
	if _, ok := r.members[roomID][userID]; ok {
		return false, nil
	}
	r.members[roomID][userID] = role
	return true, nil
}

func (r *fakeRepo) GetRoom(_ context.Context, _ db.Tx, id uuid.UUID) (domain.Room, error) {
	room, ok := r.rooms[id]
	if !ok {
		return domain.Room{}, domain.ErrRoomNotFound
	}
	return room, nil
}

func (r *fakeRepo) GetMemberRole(_ context.Context, _ db.Tx, roomID, userID uuid.UUID) (domain.MemberRole, bool, error) {
	role, ok := r.members[roomID][userID]
	return role, ok, nil
}

func (r *fakeRepo) ClaimSeat(_ context.Context, _ db.Tx, id uuid.UUID) (bool, error) {
	room, ok := r.rooms[id]
	if !ok {
		return false, domain.ErrRoomNotFound
	}
	if room.Status != domain.StatusOpen || room.MemberCount >= room.Capacity {
		return false, nil
	}
	room.MemberCount++
	room.Version++
	r.rooms[id] = room
	return true, nil
}

func (r *fakeRepo) ReleaseSeat(_ context.Context, _ db.Tx, id uuid.UUID) (bool, error) {
	room, ok := r.rooms[id]
	if !ok {
		return false, nil
	}
	if room.MemberCount > 0 {
		room.MemberCount--
	}
	room.Version++
	r.rooms[id] = room
	return true, nil
}

func (r *fakeRepo) DeleteMember(_ context.Context, _ db.Tx, roomID, userID uuid.UUID) (bool, error) {
	if _, ok := r.members[roomID][userID]; !ok {
		return false, nil
	}
	delete(r.members[roomID], userID)
	return true, nil
}

func (r *fakeRepo) CountUserMemberships(_ context.Context, _ db.Tx, userID uuid.UUID) (int, error) {
	n := 0
	for roomID, members := range r.members {
		if room, ok := r.rooms[roomID]; ok && room.Status != domain.StatusOpen {
			continue
		}
		if _, ok := members[userID]; ok {
			n++
		}
	}
	return n, nil
}

func (r *fakeRepo) LockUser(context.Context, db.Tx, uuid.UUID) error { return nil }

func (r *fakeRepo) ListPublicRooms(_ context.Context, _ db.Tx, kind, subject string, cursorTime time.Time, cursorID uuid.UUID, cursorSet bool, limit int) ([]domain.Room, error) {
	out := make([]domain.Room, 0)
	for _, room := range r.rooms {
		if room.Visibility != domain.VisibilityPublic || room.Status != domain.StatusOpen {
			continue
		}
		if kind != "" && string(room.Kind) != kind {
			continue
		}
		if subject != "" && !strings.Contains(string(room.Subject), subject) {
			continue
		}
		if cursorSet {
			if room.CreatedAt.After(cursorTime) || (room.CreatedAt.Equal(cursorTime) && room.ID.String() >= cursorID.String()) {
				continue
			}
		}
		out = append(out, room)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID.String() > out[j].ID.String()
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *fakeRepo) LastSeq(_ context.Context, _ db.Tx, roomID uuid.UUID) (int64, error) {
	return r.seq[roomID], nil
}

func (r *fakeRepo) SendMessage(_ context.Context, _ db.Tx, msg domain.Message) (domain.Message, error) {
	for _, m := range r.messages {
		if m.RoomID == msg.RoomID && m.ClientID == msg.ClientID {
			return m, nil
		}
	}
	r.seq[msg.RoomID]++
	msg.Seq = r.seq[msg.RoomID]
	r.messages = append(r.messages, msg)
	return msg, nil
}

func (r *fakeRepo) ListMessagesAfter(_ context.Context, _ db.Tx, roomID uuid.UUID, afterSeq int64, limit int) ([]domain.Message, error) {
	out := make([]domain.Message, 0)
	for _, m := range r.messages {
		if m.RoomID == roomID && m.Seq > afterSeq {
			out = append(out, m)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

type fakeTickets struct {
	value string
	err   error
	calls int
}

func (f *fakeTickets) IssueRoomTicket(context.Context, uuid.UUID, uuid.UUID) (string, time.Time, error) {
	f.calls++
	if f.err != nil {
		return "", time.Time{}, f.err
	}
	return f.value, time.Now().UTC().Add(time.Minute), nil
}

func newTestService(repo *fakeRepo, tickets TicketIssuer) *Service {
	return NewService(Deps{Tx: fakeTx{repo: repo}, Repo: repo, Tickets: tickets})
}

func TestCreateRoomRejectsInvalidInput(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	cases := []domain.CreateInput{
		{Kind: "unknown", Title: "x", Capacity: 5},
		{Kind: domain.KindStudy, Title: "  ", Capacity: 5},
		{Kind: domain.KindStudy, Title: "x", Capacity: 1},
		{Kind: domain.KindStudy, Title: "x", Capacity: 51},
		{Kind: domain.KindStudy, Title: "x", Capacity: 5, Visibility: "secret"},
	}
	for i, in := range cases {
		if _, err := svc.CreateRoom(context.Background(), owner, in); !errors.Is(err, domain.ErrInvalidRoom) {
			t.Fatalf("case %d: err = %v, want ErrInvalidRoom", i, err)
		}
	}
}

func TestCreateRoomAddsHostAndSeat(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	room, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
		Kind:     domain.KindStudy,
		Title:    "Go study group",
		Capacity: 5,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if room.MemberCount != 1 || room.Version != 2 {
		t.Fatalf("room = %+v, want memberCount 1 version 2", room)
	}
	role, ok, err := repo.GetMemberRole(context.Background(), nil, room.ID, owner)
	if err != nil || !ok || role != domain.RoleHost {
		t.Fatalf("host membership: role=%q ok=%v err=%v", role, ok, err)
	}
	if room.InviteCode != nil {
		t.Fatal("public room must not have an invite code")
	}

	inv, err := svc.CreateRoom(context.Background(), uuid.New(), domain.CreateInput{
		Kind:       domain.KindMockInterview,
		Title:      "Mock interview",
		Capacity:   2,
		Visibility: domain.VisibilityInvite,
	})
	if err != nil {
		t.Fatalf("CreateRoom invite: %v", err)
	}
	if inv.InviteCode == nil || len(*inv.InviteCode) == 0 {
		t.Fatal("invite room needs an invite code")
	}
}

func TestJoinRoomFillsLastSeatAndRollsBackWhenFull(t *testing.T) {
	repo := newFakeRepo()
	tickets := &fakeTickets{value: "ticket-1"}
	svc := newTestService(repo, tickets)
	owner := uuid.New()
	room, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
		Kind: domain.KindFocus, Title: "Pairing", Capacity: 2,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	user2, user3 := uuid.New(), uuid.New()
	res, err := svc.JoinRoom(context.Background(), user2, room.ID)
	if err != nil {
		t.Fatalf("join user2: %v", err)
	}
	if res.WSTicket != "ticket-1" || res.LastSeq != 0 || res.ExpiresAt.IsZero() {
		t.Fatalf("unexpected join result: %+v", res)
	}
	if tickets.calls != 1 {
		t.Fatalf("ticket calls = %d, want 1", tickets.calls)
	}
	if _, err := svc.JoinRoom(context.Background(), user3, room.ID); !errors.Is(err, domain.ErrRoomFull) {
		t.Fatalf("join user3: err = %v, want ErrRoomFull", err)
	}
	got, err := repo.GetRoom(context.Background(), nil, room.ID)
	if err != nil {
		t.Fatalf("GetRoom: %v", err)
	}
	if got.MemberCount != 2 || len(repo.members[room.ID]) != 2 {
		t.Fatalf("memberCount=%d members=%d, want 2 and 2", got.MemberCount, len(repo.members[room.ID]))
	}
	if _, ok := repo.members[room.ID][user3]; ok {
		t.Fatal("full room must roll back the failed membership")
	}
}

func TestJoinRoomIsIdempotent(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	room, err := svc.CreateRoom(context.Background(), uuid.New(), domain.CreateInput{
		Kind: domain.KindStudy, Title: "Group", Capacity: 3,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	user := uuid.New()
	if _, err := svc.JoinRoom(context.Background(), user, room.ID); err != nil {
		t.Fatalf("first join: %v", err)
	}
	if _, err := svc.JoinRoom(context.Background(), user, room.ID); err != nil {
		t.Fatalf("second join: %v", err)
	}
	got, _ := repo.GetRoom(context.Background(), nil, room.ID)
	if got.MemberCount != 2 {
		t.Fatalf("memberCount = %d, want 2", got.MemberCount)
	}
}

func TestJoinRoomHonorsThreeRoomLimit(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	user := uuid.New()
	roomIDs := make([]uuid.UUID, 0, 4)
	for i := 0; i < 4; i++ {
		r, err := svc.CreateRoom(context.Background(), uuid.New(), domain.CreateInput{
			Kind: domain.KindStudy, Title: "Room", Capacity: 2,
		})
		if err != nil {
			t.Fatalf("CreateRoom: %v", err)
		}
		roomIDs = append(roomIDs, r.ID)
	}
	for i := 0; i < 3; i++ {
		if _, err := svc.JoinRoom(context.Background(), user, roomIDs[i]); err != nil {
			t.Fatalf("join %d: %v", i, err)
		}
	}
	if _, err := svc.JoinRoom(context.Background(), user, roomIDs[3]); !errors.Is(err, domain.ErrTooManyRooms) {
		t.Fatalf("fourth join: err = %v, want ErrTooManyRooms", err)
	}
}

func TestLeaveRoomFreesSeatAndHostCannotLeave(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	room, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
		Kind: domain.KindFocus, Title: "Focus", Capacity: 2,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	user := uuid.New()
	if _, err := svc.JoinRoom(context.Background(), user, room.ID); err != nil {
		t.Fatalf("join: %v", err)
	}
	if err := svc.LeaveRoom(context.Background(), user, room.ID); err != nil {
		t.Fatalf("leave: %v", err)
	}
	got, _ := repo.GetRoom(context.Background(), nil, room.ID)
	if got.MemberCount != 1 {
		t.Fatalf("memberCount = %d, want 1", got.MemberCount)
	}
	// Leaving again is a no-op.
	if err := svc.LeaveRoom(context.Background(), user, room.ID); err != nil {
		t.Fatalf("second leave: %v", err)
	}
	if err := svc.LeaveRoom(context.Background(), owner, room.ID); !errors.Is(err, domain.ErrHostCannotLeave) {
		t.Fatalf("host leave: err = %v, want ErrHostCannotLeave", err)
	}
}

func TestGetRoomHidesInviteRoomFromNonmembers(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	room, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
		Kind: domain.KindStudy, Title: "Secret", Capacity: 3, Visibility: domain.VisibilityInvite,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	member := uuid.New()
	if _, err := svc.JoinRoom(context.Background(), member, room.ID); err != nil {
		t.Fatalf("join: %v", err)
	}
	if _, err := svc.GetRoom(context.Background(), member, room.ID, false); err != nil {
		t.Fatalf("member read: %v", err)
	}
	nobody := uuid.New()
	if _, err := svc.GetRoom(context.Background(), nobody, room.ID, false); !errors.Is(err, domain.ErrRoomNotFound) {
		t.Fatalf("non-member read: err = %v, want ErrRoomNotFound", err)
	}
	if _, err := svc.GetRoom(context.Background(), nobody, room.ID, true); err != nil {
		t.Fatalf("admin read: %v", err)
	}
}

func TestListRoomsPaginates(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	for i := 0; i < 3; i++ {
		if _, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
			Kind: domain.KindStudy, Title: "Room", Capacity: 3,
		}); err != nil {
			t.Fatalf("CreateRoom: %v", err)
		}
	}
	// Adjust times to make ordering deterministic.
	base := time.Now().UTC()
	i := 0
	for id, room := range repo.rooms {
		room.CreatedAt = base.Add(time.Duration(i) * time.Minute)
		repo.rooms[id] = room
		i++
	}
	items, nextID, nextTime, err := svc.ListRooms(context.Background(), "study", "", time.Time{}, uuid.Nil, false, 2)
	if err != nil {
		t.Fatalf("ListRooms: %v", err)
	}
	if len(items) != 2 || nextID == nil || nextTime == nil {
		t.Fatalf("page1: items=%d nextID=%v nextTime=%v", len(items), nextID, nextTime)
	}
	items2, nextID2, nextTime2, err := svc.ListRooms(context.Background(), "study", "", *nextTime, *nextID, true, 2)
	if err != nil {
		t.Fatalf("ListRooms page2: %v", err)
	}
	if len(items2) != 1 || nextID2 != nil || nextTime2 != nil {
		t.Fatalf("page2: items=%d nextID=%v nextTime=%v", len(items2), nextID2, nextTime2)
	}
}

func TestSendMessageValidationAndMembership(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	room, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
		Kind: domain.KindStudy, Title: "Chat", Capacity: 5,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if _, err := svc.SendMessage(context.Background(), uuid.New(), room.ID, domain.MessageChat, "hi", uuid.New()); !errors.Is(err, domain.ErrNotMember) {
		t.Fatalf("non-member send: err = %v, want ErrNotMember", err)
	}
	if _, err := svc.SendMessage(context.Background(), owner, room.ID, "bad", "hi", uuid.New()); !errors.Is(err, domain.ErrInvalidMessage) {
		t.Fatalf("bad kind: err = %v, want ErrInvalidMessage", err)
	}
	if _, err := svc.SendMessage(context.Background(), owner, room.ID, domain.MessageChat, "   ", uuid.New()); !errors.Is(err, domain.ErrInvalidMessage) {
		t.Fatalf("empty body: err = %v, want ErrInvalidMessage", err)
	}
	msg, err := svc.SendMessage(context.Background(), owner, room.ID, domain.MessageChat, " hi ", uuid.New())
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if msg.Seq != 1 || msg.Body != "hi" {
		t.Fatalf("message = %+v, want seq 1 and trimmed body", msg)
	}
}

func TestMessagesSequenceDedupeAndReplay(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	member := uuid.New()
	room, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
		Kind: domain.KindStudy, Title: "Chat", Capacity: 5,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if _, err := svc.JoinRoom(context.Background(), member, room.ID); err != nil {
		t.Fatalf("join: %v", err)
	}
	clientIDs := []uuid.UUID{uuid.New(), uuid.New(), uuid.New()}
	for i, cid := range clientIDs {
		msg, err := svc.SendMessage(context.Background(), owner, room.ID, domain.MessageChat, "hello", cid)
		if err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
		if msg.Seq != int64(i+1) {
			t.Fatalf("seq = %d, want %d", msg.Seq, i+1)
		}
	}
	// A duplicate client id returns the original message.
	again, err := svc.SendMessage(context.Background(), owner, room.ID, domain.MessageChat, "changed", clientIDs[1])
	if err != nil {
		t.Fatalf("duplicate send: %v", err)
	}
	if again.Seq != 2 || again.Body != "hello" {
		t.Fatalf("duplicate = %+v, want original seq 2", again)
	}
	if len(repo.messages) != 3 {
		t.Fatalf("stored messages = %d, want 3", len(repo.messages))
	}
	msg, err := svc.SendMessage(context.Background(), member, room.ID, domain.MessageGoal, "goal", uuid.New())
	if err != nil {
		t.Fatalf("member send: %v", err)
	}
	if msg.Seq != 4 {
		t.Fatalf("member seq = %d, want 4", msg.Seq)
	}
	replay, err := svc.ListMessages(context.Background(), member, room.ID, 2, 10)
	if err != nil {
		t.Fatalf("ListMessages: %v", err)
	}
	if len(replay) != 2 || replay[0].Seq != 3 || replay[1].Seq != 4 {
		t.Fatalf("replay = %+v, want seq 3 and 4", replay)
	}
	if _, err := svc.ListMessages(context.Background(), uuid.New(), room.ID, 0, 10); !errors.Is(err, domain.ErrNotMember) {
		t.Fatalf("non-member replay: err = %v, want ErrNotMember", err)
	}
}

func TestRoomLimitCountsOnlyOpenRooms(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	user := uuid.New()
	roomIDs := make([]uuid.UUID, 0, 4)
	for i := 0; i < 4; i++ {
		r, err := svc.CreateRoom(context.Background(), uuid.New(), domain.CreateInput{
			Kind: domain.KindStudy, Title: "Room", Capacity: 3,
		})
		if err != nil {
			t.Fatalf("CreateRoom: %v", err)
		}
		roomIDs = append(roomIDs, r.ID)
	}
	for _, id := range roomIDs[:3] {
		if _, err := svc.JoinRoom(context.Background(), user, id); err != nil {
			t.Fatalf("join: %v", err)
		}
	}
	if _, err := svc.JoinRoom(context.Background(), user, roomIDs[3]); !errors.Is(err, domain.ErrTooManyRooms) {
		t.Fatalf("fourth join: err = %v, want ErrTooManyRooms", err)
	}
	// Closing a room frees its slot in the limit.
	closed := repo.rooms[roomIDs[0]]
	closed.Status = domain.StatusClosed
	repo.rooms[roomIDs[0]] = closed
	if _, err := svc.JoinRoom(context.Background(), user, roomIDs[3]); err != nil {
		t.Fatalf("join after close: %v", err)
	}
}

func TestCreateRoomHonorsThreeRoomLimit(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	owner := uuid.New()
	for i := 0; i < 3; i++ {
		if _, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
			Kind: domain.KindStudy, Title: "Room", Capacity: 3,
		}); err != nil {
			t.Fatalf("CreateRoom %d: %v", i, err)
		}
	}
	if _, err := svc.CreateRoom(context.Background(), owner, domain.CreateInput{
		Kind: domain.KindStudy, Title: "Room", Capacity: 3,
	}); !errors.Is(err, domain.ErrTooManyRooms) {
		t.Fatalf("fourth create: err = %v, want ErrTooManyRooms", err)
	}
}
