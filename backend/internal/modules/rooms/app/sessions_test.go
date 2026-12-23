package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

type fakeEvents struct{ got []events.Event }

func (f *fakeEvents) Append(_ context.Context, _ db.Tx, e events.Event) error {
	f.got = append(f.got, e)
	return nil
}

type fakeTimer struct{ got []domain.TimerEvent }

func (f *fakeTimer) PublishTimer(_ context.Context, ev domain.TimerEvent) error {
	f.got = append(f.got, ev)
	return nil
}

func TestSessionLifecycleTimerAndAttendanceEvent(t *testing.T) {
	repo := newFakeRepo()
	clockNow := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	ev := &fakeEvents{}
	timer := &fakeTimer{}
	svc := NewService(Deps{
		Tx: fakeTx{repo: repo}, Repo: repo, Events: ev, Realtime: timer,
		Now: func() time.Time { return clockNow },
	})
	ctx := context.Background()
	owner, member := uuid.New(), uuid.New()
	room, err := svc.CreateRoom(ctx, owner, domain.CreateInput{Kind: domain.KindFocus, Title: "Focus", Capacity: 3})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	if len(ev.got) != 1 || ev.got[0].Type != EventRoomCreated {
		t.Fatalf("events after create = %+v, want room.created", ev.got)
	}
	if _, err := svc.JoinRoom(ctx, member, room.ID, ""); err != nil {
		t.Fatalf("join: %v", err)
	}
	startsAt := clockNow.Add(time.Hour)
	if _, err := svc.ScheduleSession(ctx, owner, room.ID, startsAt, 4); !errors.Is(err, domain.ErrInvalidSession) {
		t.Fatalf("short duration: err = %v, want ErrInvalidSession", err)
	}
	if _, err := svc.ScheduleSession(ctx, member, room.ID, startsAt, 30); !errors.Is(err, domain.ErrNotHost) {
		t.Fatalf("member schedule: err = %v, want ErrNotHost", err)
	}
	sess, err := svc.ScheduleSession(ctx, owner, room.ID, startsAt, 30)
	if err != nil {
		t.Fatalf("ScheduleSession: %v", err)
	}
	if sess.State != domain.SessionScheduled || sess.StartsAt != startsAt {
		t.Fatalf("scheduled = %+v", sess)
	}
	if _, err := svc.StartSession(ctx, member, sess.ID); !errors.Is(err, domain.ErrNotHost) {
		t.Fatalf("member start: err = %v, want ErrNotHost", err)
	}
	if _, err := svc.EndSession(ctx, owner, sess.ID); !errors.Is(err, domain.ErrInvalidSessionState) {
		t.Fatalf("end scheduled: err = %v, want ErrInvalidSessionState", err)
	}
	started, err := svc.StartSession(ctx, owner, sess.ID)
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if started.State != domain.SessionRunning || started.StartedAt == nil || !started.StartedAt.Equal(clockNow) {
		t.Fatalf("started = %+v, startedAt must be server time", started)
	}
	if len(timer.got) != 1 || timer.got[0].State != domain.SessionRunning || timer.got[0].DurationSec != 1800 {
		t.Fatalf("timer after start = %+v", timer.got)
	}
	if _, err := svc.StartSession(ctx, owner, sess.ID); !errors.Is(err, domain.ErrInvalidSessionState) {
		t.Fatalf("double start: err = %v, want ErrInvalidSessionState", err)
	}
	if _, err := svc.PutSessionGoal(ctx, uuid.New(), sess.ID, "outsider"); !errors.Is(err, domain.ErrNotMember) {
		t.Fatalf("outsider goal: err = %v, want ErrNotMember", err)
	}
	goal, err := svc.PutSessionGoal(ctx, member, sess.ID, "  finish the chapter  ")
	if err != nil || goal.Goal != "finish the chapter" {
		t.Fatalf("PutSessionGoal: %+v err=%v", goal, err)
	}
	clockNow = clockNow.Add(12 * time.Minute)
	ended, err := svc.EndSession(ctx, owner, sess.ID)
	if err != nil {
		t.Fatalf("EndSession: %v", err)
	}
	if ended.State != domain.SessionEnded || ended.EndedAt == nil || !ended.EndedAt.Equal(clockNow) {
		t.Fatalf("ended = %+v", ended)
	}
	if len(timer.got) != 2 || timer.got[1].State != domain.SessionEnded {
		t.Fatalf("timer after end = %+v", timer.got)
	}
	if len(ev.got) != 2 || ev.got[1].Type != EventRoomSessionEnded {
		t.Fatalf("events = %+v, want room.session.ended", ev.got)
	}
	var payload struct {
		SessionID uuid.UUID `json:"sessionId"`
		RoomID    uuid.UUID `json:"roomId"`
		Attendees []struct {
			UserID  uuid.UUID `json:"userId"`
			Minutes int       `json:"minutes"`
		} `json:"attendees"`
	}
	if err := json.Unmarshal(ev.got[1].Data, &payload); err != nil {
		t.Fatalf("event data: %v", err)
	}
	if payload.SessionID != sess.ID || payload.RoomID != room.ID || len(payload.Attendees) != 1 {
		t.Fatalf("event payload = %+v", payload)
	}
	if payload.Attendees[0].UserID != member || payload.Attendees[0].Minutes != 12 {
		t.Fatalf("attendee = %+v, want member with 12 minutes", payload.Attendees[0])
	}
	checked, err := svc.SessionCheckin(ctx, member, sess.ID, true)
	if err != nil || checked.Achieved == nil || !*checked.Achieved || checked.Goal != "finish the chapter" {
		t.Fatalf("SessionCheckin: %+v err=%v", checked, err)
	}
	if _, err := svc.PutSessionGoal(ctx, member, sess.ID, "late"); !errors.Is(err, domain.ErrInvalidSessionState) {
		t.Fatalf("goal after end: err = %v, want ErrInvalidSessionState", err)
	}
}

func TestAutoEndDueAndReminderClaimedOnce(t *testing.T) {
	repo := newFakeRepo()
	clockNow := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	ev := &fakeEvents{}
	timer := &fakeTimer{}
	svc := NewService(Deps{
		Tx: fakeTx{repo: repo}, Repo: repo, Events: ev, Realtime: timer,
		Now: func() time.Time { return clockNow },
	})
	ctx := context.Background()
	owner := uuid.New()
	room, err := svc.CreateRoom(ctx, owner, domain.CreateInput{Kind: domain.KindFocus, Title: "Focus", Capacity: 2})
	if err != nil {
		t.Fatalf("CreateRoom: %v", err)
	}
	due, err := svc.ScheduleSession(ctx, owner, room.ID, clockNow, 5)
	if err != nil {
		t.Fatalf("schedule due: %v", err)
	}
	if _, err := svc.StartSession(ctx, owner, due.ID); err != nil {
		t.Fatalf("start due: %v", err)
	}
	soon, err := svc.ScheduleSession(ctx, owner, room.ID, clockNow.Add(5*time.Minute), 10)
	if err != nil {
		t.Fatalf("schedule soon: %v", err)
	}
	far, err := svc.ScheduleSession(ctx, owner, room.ID, clockNow.Add(30*time.Minute), 10)
	if err != nil {
		t.Fatalf("schedule far: %v", err)
	}
	later := clockNow.Add(6 * time.Minute)
	ended, err := svc.AutoEndDue(ctx, later)
	if err != nil {
		t.Fatalf("AutoEndDue: %v", err)
	}
	if len(ended) != 1 || ended[0].ID != due.ID || ended[0].State != domain.SessionEnded {
		t.Fatalf("auto ended = %+v, want due session", ended)
	}
	// Running the job again is a no-op.
	if again, err := svc.AutoEndDue(ctx, later.Add(time.Minute)); err != nil || len(again) != 0 {
		t.Fatalf("second AutoEndDue: %v n=%d", err, len(again))
	}
	reminders, err := svc.RemindDue(ctx, clockNow)
	if err != nil {
		t.Fatalf("RemindDue: %v", err)
	}
	if len(reminders) != 1 || reminders[0].ID != soon.ID {
		t.Fatalf("reminders = %+v, want only soon session", reminders)
	}
	_ = far
	again, err := svc.RemindDue(ctx, clockNow)
	if err != nil || len(again) != 0 {
		t.Fatalf("second RemindDue: %v n=%d, want 0", err, len(again))
	}
	var endedEvents int
	for _, e := range ev.got {
		if e.Type == EventRoomSessionEnded {
			endedEvents++
		}
	}
	if endedEvents != 1 {
		t.Fatalf("room.session.ended events = %d, want 1", endedEvents)
	}
}
