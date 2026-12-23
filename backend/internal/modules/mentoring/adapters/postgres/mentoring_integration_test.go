//go:build integration

package postgres

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestBookingSlotExclusion(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := NewStore(pool)
	runner := db.NewRunner(pool)
	ctx := context.Background()

	mentor := uuid.New()
	student := uuid.New()
	start := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	const n = 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	success, slotTaken := 0, 0
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				_, err := store.CreateBooking(ctx, tx, mentor, student, start, end, "qna", nil, nil)
				return err
			})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				success++
			case errors.Is(err, domain.ErrSlotTaken):
				slotTaken++
			default:
				t.Errorf("booking: %v", err)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, 1, success)
	require.Equal(t, n-1, slotTaken)
}
