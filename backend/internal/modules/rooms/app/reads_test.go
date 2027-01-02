package app

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
)

type fakeDirectory map[uuid.UUID]string

func (d fakeDirectory) DisplayNames(context.Context, []uuid.UUID) (map[uuid.UUID]string, error) {
	return d, nil
}

func TestListMembersNamesAndVisibility(t *testing.T) {
	repo := newFakeRepo()
	owner, member, outsider := uuid.New(), uuid.New(), uuid.New()
	svc := NewService(Deps{Tx: fakeTx{repo: repo}, Repo: repo, Members: fakeDirectory{owner: "Host", member: "Member"}})
	ctx := context.Background()
	room, err := svc.CreateRoom(ctx, owner, domain.CreateInput{Kind: domain.KindStudy, Title: "Study", Capacity: 3})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if _, err := svc.JoinRoom(ctx, member, room.ID, ""); err != nil {
		t.Fatalf("join: %v", err)
	}

	got, err := svc.ListMembers(ctx, member, room.ID, false)
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if len(got) != 2 || got[0].DisplayName != "Host" || got[1].DisplayName != "Member" {
		t.Fatalf("members = %+v", got)
	}
	// A member sees only their own mute state.
	if got[0].ShowMuted || !got[1].ShowMuted {
		t.Fatalf("mute visibility = %v %v", got[0].ShowMuted, got[1].ShowMuted)
	}
	if _, err := svc.ListMembers(ctx, outsider, room.ID, false); !errors.Is(err, domain.ErrNotMember) {
		t.Fatalf("outsider: err = %v, want ErrNotMember", err)
	}
}

func TestInviteRoomReadsHideTheRoomFromOutsiders(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, nil)
	ctx := context.Background()
	owner, outsider := uuid.New(), uuid.New()
	room, err := svc.CreateRoom(ctx, owner, domain.CreateInput{
		Kind: domain.KindStudy, Title: "Private", Capacity: 3, Visibility: domain.VisibilityInvite,
	})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if _, err := svc.CurrentSession(ctx, outsider, room.ID); !errors.Is(err, domain.ErrRoomNotFound) {
		t.Fatalf("session: err = %v, want ErrRoomNotFound", err)
	}
	mine, err := svc.ListMyRooms(ctx, owner)
	if err != nil || len(mine) != 1 {
		t.Fatalf("my rooms = %v, err = %v", mine, err)
	}
	current, err := svc.CurrentSession(ctx, owner, room.ID)
	if err != nil || current.Session != nil || current.Goals == nil {
		t.Fatalf("current = %+v, err = %v", current, err)
	}
}
