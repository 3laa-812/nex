//go:build integration

package media_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/media"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type recordingDeleter struct{ keys []string }

func (d *recordingDeleter) Delete(_ context.Context, key string) error {
	d.keys = append(d.keys, key)
	return nil
}

func TestSweeperAgainstPostgres(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	repo := media.NewRepository(pool)

	stale := newInput(t)
	fresh := newInput(t)
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		if _, err := repo.Create(ctx, tx, stale); err != nil {
			return err
		}
		_, err := repo.Create(ctx, tx, fresh)
		return err
	}))
	// Age one row past the 24 h window.
	_, err := pool.Exec(ctx, `UPDATE platform.media_objects SET created_at = now() - interval '2 days' WHERE id = $1`, stale.ID)
	require.NoError(t, err)

	store := &recordingDeleter{}
	n, err := media.NewSweeper(repo, store, nil).SweepBefore(ctx, time.Now().UTC().Add(-media.PendingRetention))
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, []string{stale.ObjectKey}, store.keys)

	got, err := repo.Get(ctx, stale.ID)
	require.NoError(t, err)
	require.Equal(t, media.StateDeleted, got.State)
	got, err = repo.Get(ctx, fresh.ID)
	require.NoError(t, err)
	require.Equal(t, media.StatePending, got.State)
}
