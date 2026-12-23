package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/rooms/domain"
)

type fakeSessions struct {
	autoEnded []domain.Session
	reminded  []domain.Session
	gotNow    time.Time
}

func (f *fakeSessions) AutoEndDue(_ context.Context, now time.Time) ([]domain.Session, error) {
	f.gotNow = now
	return f.autoEnded, nil
}

func (f *fakeSessions) RemindDue(_ context.Context, now time.Time) ([]domain.Session, error) {
	f.gotNow = now
	return f.reminded, nil
}

func TestAutoEndWorkerCallsService(t *testing.T) {
	svc := &fakeSessions{autoEnded: []domain.Session{{ID: uuid.New(), State: domain.SessionEnded}}}
	w := NewAutoEndWorker(svc, nil)
	if err := w.Work(context.Background(), nil); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if svc.gotNow.IsZero() {
		t.Fatal("worker must pass the current time")
	}
}

func TestRemindersWorkerCallsService(t *testing.T) {
	svc := &fakeSessions{reminded: []domain.Session{{ID: uuid.New(), State: domain.SessionScheduled}}}
	w := NewRemindersWorker(svc, nil)
	if err := w.Work(context.Background(), nil); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if svc.gotNow.IsZero() {
		t.Fatal("worker must pass the current time")
	}
}
