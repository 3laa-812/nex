//go:build integration

package postgres

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"

	roomsapp "github.com/3laa-812/nex/backend/internal/modules/rooms/app"
	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

// TestRoomJoinLastSeat proves the guarded seat claim under contention: a
// capacity-10 room has the owner (host) in seat one, so 100 concurrent joins
// yield 9 successes, 91 room_full, and exactly 10 members.
func TestRoomJoinLastSeat(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := NewStore(pool)
	runner := db.NewRunner(pool)
	svc := roomsapp.NewService(roomsapp.Deps{Tx: runner, Repo: store})
	ctx := context.Background()

	owner := uuid.New()
	room, err := svc.CreateRoom(ctx, owner, domain.CreateInput{
		Kind:     domain.KindStudy,
		Title:    "Last seat",
		Capacity: 10,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}

	const n = 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	success, full, other := 0, 0, 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.JoinRoom(ctx, uuid.New(), room.ID, "")
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				success++
			case errors.Is(err, domain.ErrRoomFull):
				full++
			default:
				other++
			}
		}()
	}
	wg.Wait()
	if other != 0 {
		t.Fatalf("unexpected errors: %d", other)
	}
	if success != 9 || full != 91 {
		t.Fatalf("success=%d full=%d, want 9 and 91", success, full)
	}

	got, err := store.GetRoom(ctx, nil, room.ID)
	if err != nil {
		t.Fatalf("GetRoom: %v", err)
	}
	if got.MemberCount != 10 {
		t.Fatalf("member_count = %d, want 10", got.MemberCount)
	}
	var members int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM rooms.members WHERE room_id = $1`, room.ID).Scan(&members); err != nil {
		t.Fatalf("count members: %v", err)
	}
	if members != 10 {
		t.Fatalf("members = %d, want 10", members)
	}
}

// TestMessagesSeqContiguous sends 200 concurrent messages and checks the room
// sequence is unique and gapless; a repeated client id does not add a row.
func TestMessagesSeqContiguous(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := NewStore(pool)
	runner := db.NewRunner(pool)
	svc := roomsapp.NewService(roomsapp.Deps{Tx: runner, Repo: store})
	ctx := context.Background()

	owner := uuid.New()
	room, err := svc.CreateRoom(ctx, owner, domain.CreateInput{
		Kind: domain.KindStudy, Title: "Seq", Capacity: 10,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	const n = 200
	var wg sync.WaitGroup
	var mu sync.Mutex
	seqs := make(map[int64]int)
	clientIDs := make([]uuid.UUID, n)
	for i := range clientIDs {
		clientIDs[i] = uuid.New()
	}
	errCount := 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(cid uuid.UUID) {
			defer wg.Done()
			msg, err := svc.SendMessage(ctx, owner, room.ID, domain.MessageChat, "hello", cid)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errCount++
				return
			}
			seqs[msg.Seq]++
		}(clientIDs[i])
	}
	wg.Wait()
	if errCount != 0 {
		t.Fatalf("send errors: %d", errCount)
	}
	if len(seqs) != n {
		t.Fatalf("unique seqs = %d, want %d", len(seqs), n)
	}
	for s := int64(1); s <= n; s++ {
		if seqs[s] != 1 {
			t.Fatalf("seq %d count = %d, want 1", s, seqs[s])
		}
	}
	dup, err := svc.SendMessage(ctx, owner, room.ID, domain.MessageChat, "again", clientIDs[0])
	if err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	if dup.Seq < 1 || dup.Seq > n {
		t.Fatalf("duplicate seq = %d, want a seq in 1..%d", dup.Seq, n)
	}
	all, err := svc.ListMessages(ctx, owner, room.ID, 0, 1000)
	if err != nil {
		t.Fatalf("ListMessages all: %v", err)
	}
	if len(all) != n {
		t.Fatalf("messages = %d, want %d", len(all), n)
	}
	found := false
	for _, msg := range all {
		if msg.Seq == dup.Seq && msg.ClientID == clientIDs[0] {
			found = true
		}
	}
	if !found {
		t.Fatalf("duplicate seq %d not found in all messages", dup.Seq)
	}
}
