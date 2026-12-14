//go:build integration

package media_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/media"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

// createAvailable writes a pending row and flips it to available.
func createAvailable(t *testing.T, repo *media.Repository, tx db.TxRunner, owner uuid.UUID, size int64) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	id := uuid.New()
	err := tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := repo.Create(ctx, tx, media.CreateInput{
			ID:          id,
			OwnerID:     owner,
			ObjectKey:   media.ObjectKey(owner, id, time.Now()),
			ContentType: "text/plain",
			SizeBytes:   size,
			Kind:        media.KindMissionArtifact,
		})
		return err
	})
	require.NoError(t, err)
	_, err = repo.MarkAvailable(ctx, id, media.ScanPassed)
	require.NoError(t, err)
	return id
}

func TestRepositoryAttachToSubmissionReleasesStagedBytes(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	repo := media.NewRepository(pool)
	tx := db.NewRunner(pool)
	owner := uuid.New()
	submission := uuid.New()

	first := createAvailable(t, repo, tx, owner, 10)
	second := createAvailable(t, repo, tx, owner, 20)

	staged := func() int64 {
		var n int64
		require.NoError(t, tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			v, err := repo.SumStagedBytes(ctx, tx, owner)
			n = v
			return err
		}))
		return n
	}
	require.Equal(t, int64(30), staged())

	var total int64
	require.NoError(t, tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		v, err := repo.AttachToSubmission(ctx, tx, owner, submission, []uuid.UUID{first})
		total = v
		return err
	}))
	require.Equal(t, int64(10), total)
	require.Equal(t, int64(20), staged(), "linked media no longer counts as staged work")

	// The same row cannot join a second submission.
	err := tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := repo.AttachToSubmission(ctx, tx, owner, uuid.New(), []uuid.UUID{first})
		return err
	})
	require.ErrorIs(t, err, media.ErrMediaUnavailable)

	// Nor can another owner claim it.
	err = tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := repo.AttachToSubmission(ctx, tx, uuid.New(), uuid.New(), []uuid.UUID{second})
		return err
	})
	require.ErrorIs(t, err, media.ErrMediaUnavailable)

	// A pending upload is not ready to join a submission.
	pending := uuid.New()
	require.NoError(t, tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := repo.Create(ctx, tx, media.CreateInput{
			ID:          pending,
			OwnerID:     owner,
			ObjectKey:   media.ObjectKey(owner, pending, time.Now()),
			ContentType: "text/plain",
			SizeBytes:   5,
			Kind:        media.KindMissionArtifact,
		})
		return err
	}))
	err = tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := repo.AttachToSubmission(ctx, tx, owner, uuid.New(), []uuid.UUID{pending})
		return err
	})
	require.ErrorIs(t, err, media.ErrMediaUnavailable)
}
