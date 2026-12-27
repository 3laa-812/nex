package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"
)

type fakeDigestRunner struct {
	sent   int
	err    error
	called int
}

func (f *fakeDigestRunner) RunWeeklyDigest(_ context.Context, _ time.Time) (int, error) {
	f.called++
	return f.sent, f.err
}

func TestWeeklyDigestWorker(t *testing.T) {
	r := &fakeDigestRunner{sent: 12}
	w := NewWeeklyDigestWorker(r, nil)
	require.NoError(t, w.Work(context.Background(), &river.Job[WeeklyDigestArgs]{}))
	require.Equal(t, 1, r.called)

	r.err = errors.New("brevo unavailable")
	require.Error(t, w.Work(context.Background(), &river.Job[WeeklyDigestArgs]{}))
}
