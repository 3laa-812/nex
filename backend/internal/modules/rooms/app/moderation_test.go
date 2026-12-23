package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
)

func setupModerationRoom(t *testing.T) (*fakeRepo, *Service, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	host, member, roomID := uuid.New(), uuid.New(), uuid.New()
	repo.rooms[roomID] = domain.Room{
		ID: roomID, OwnerID: host, Kind: domain.KindFocus, Title: "Focus",
		Visibility: domain.VisibilityPublic, Capacity: 2, MemberCount: 2,
		Status: domain.StatusOpen, Subject: []byte(`{}`), Schedule: []byte(`[]`), Version: 1,
	}
	repo.members[roomID] = map[uuid.UUID]domain.MemberRole{
		host: domain.RoleHost, member: domain.RoleMember,
	}
	return repo, svc, roomID, host, member
}

func TestMuteBlocksMessagesAndRemoveFreesSeat(t *testing.T) {
	ctx := context.Background()
	repo, svc, roomID, host, member := setupModerationRoom(t)
	other := uuid.New()

	if _, err := svc.SendMessage(ctx, member, roomID, domain.MessageChat, "hello", uuid.New()); err != nil {
		t.Fatalf("send before mute: %v", err)
	}
	if err := svc.SetMemberMuted(ctx, member, roomID, host, true); !errors.Is(err, domain.ErrNotHost) {
		t.Fatalf("member mute err = %v, want ErrNotHost", err)
	}
	if err := svc.SetMemberMuted(ctx, host, roomID, host, true); !errors.Is(err, domain.ErrCannotModerateHost) {
		t.Fatalf("host self mute err = %v, want ErrCannotModerateHost", err)
	}
	if err := svc.SetMemberMuted(ctx, host, roomID, other, true); !errors.Is(err, domain.ErrMemberNotFound) {
		t.Fatalf("missing member mute err = %v, want ErrMemberNotFound", err)
	}
	if err := svc.SetMemberMuted(ctx, host, roomID, member, true); err != nil {
		t.Fatalf("mute: %v", err)
	}
	if _, err := svc.SendMessage(ctx, member, roomID, domain.MessageChat, "blocked", uuid.New()); !errors.Is(err, domain.ErrMuted) {
		t.Fatalf("send while muted err = %v, want ErrMuted", err)
	}
	if _, err := svc.SendMessage(ctx, host, roomID, domain.MessageChat, "host", uuid.New()); err != nil {
		t.Fatalf("host send while member is muted: %v", err)
	}
	if err := svc.SetMemberMuted(ctx, host, roomID, member, false); err != nil {
		t.Fatalf("unmute: %v", err)
	}
	if _, err := svc.SendMessage(ctx, member, roomID, domain.MessageChat, "back", uuid.New()); err != nil {
		t.Fatalf("send after unmute: %v", err)
	}

	if err := svc.RemoveMember(ctx, member, roomID, host); !errors.Is(err, domain.ErrNotHost) {
		t.Fatalf("member remove err = %v, want ErrNotHost", err)
	}
	if err := svc.RemoveMember(ctx, host, roomID, host); !errors.Is(err, domain.ErrCannotModerateHost) {
		t.Fatalf("host self remove err = %v, want ErrCannotModerateHost", err)
	}
	if err := svc.RemoveMember(ctx, host, roomID, member); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if repo.rooms[roomID].MemberCount != 1 {
		t.Fatalf("member_count = %d, want 1", repo.rooms[roomID].MemberCount)
	}
	if _, err := svc.SendMessage(ctx, member, roomID, domain.MessageChat, "removed", uuid.New()); !errors.Is(err, domain.ErrNotMember) {
		t.Fatalf("send after remove err = %v, want ErrNotMember", err)
	}
	if err := svc.RemoveMember(ctx, host, roomID, member); err != nil {
		t.Fatalf("remove non-member should be a no-op: %v", err)
	}
}

func TestReconcileCountersRepairsDriftInBatches(t *testing.T) {
	ctx := context.Background()
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	mk := func(hexID string, capacity, stored, actual int) uuid.UUID {
		id := uuid.MustParse(hexID)
		members := map[uuid.UUID]domain.MemberRole{}
		for i := 0; i < actual; i++ {
			members[uuid.New()] = domain.RoleMember
		}
		repo.rooms[id] = domain.Room{ID: id, Capacity: capacity, MemberCount: stored, Status: domain.StatusOpen}
		repo.members[id] = members
		return id
	}
	low := mk("00000000-0000-0000-0000-000000000001", 5, 0, 2)
	okRoom := mk("00000000-0000-0000-0000-000000000002", 5, 1, 1)
	high := mk("00000000-0000-0000-0000-000000000003", 5, 3, 0)
	capped := mk("00000000-0000-0000-0000-000000000004", 2, 0, 4)

	repaired, err := svc.ReconcileCounters(ctx, 1)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if repaired != 3 {
		t.Fatalf("repaired = %d, want 3", repaired)
	}
	if got := repo.rooms[low].MemberCount; got != 2 {
		t.Fatalf("low count = %d, want 2", got)
	}
	if got := repo.rooms[okRoom].MemberCount; got != 1 {
		t.Fatalf("ok count = %d, want 1", got)
	}
	if got := repo.rooms[high].MemberCount; got != 0 {
		t.Fatalf("high count = %d, want 0", got)
	}
	if got := repo.rooms[capped].MemberCount; got != 2 {
		t.Fatalf("capped count = %d, want 2", got)
	}
	again, err := svc.ReconcileCounters(ctx, 2)
	if err != nil {
		t.Fatalf("second reconcile: %v", err)
	}
	if again != 0 {
		t.Fatalf("second repaired = %d, want 0", again)
	}
}
