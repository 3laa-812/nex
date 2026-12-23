package jobs

import (
	"context"
	"testing"
)

type fakeCounter struct {
	repaired  int
	batchSize int
}

func (f *fakeCounter) ReconcileCounters(_ context.Context, batchSize int) (int, error) {
	f.batchSize = batchSize
	return f.repaired, nil
}

func TestReconcileCountersWorkerCallsService(t *testing.T) {
	svc := &fakeCounter{repaired: 2}
	w := NewReconcileCountersWorker(svc, nil)
	if err := w.Work(context.Background(), nil); err != nil {
		t.Fatalf("Work: %v", err)
	}
	if svc.batchSize != 500 {
		t.Fatalf("batchSize = %d, want 500", svc.batchSize)
	}
}
