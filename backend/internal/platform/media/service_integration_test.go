//go:build integration

package media_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/media"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type fakeInserter struct {
	called bool
	args   river.JobArgs
}

func (f *fakeInserter) InsertTx(_ context.Context, _ db.Tx, args river.JobArgs, _ *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	f.called = true
	f.args = args
	return &rivertype.JobInsertResult{}, nil
}

func TestServicePresignAndComplete(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := testkit.NewS3(t)
	ctx := context.Background()
	tx := db.NewRunner(pool)
	repo := media.NewRepository(pool)
	jobs := &fakeInserter{}
	svc := media.NewService(tx, repo, store, jobs, 40)
	owner := uuid.New()

	id, put, err := svc.Presign(ctx, owner, media.Upload{
		Kind:        media.KindMissionArtifact,
		ContentType: "text/plain",
		SizeBytes:   5,
	})
	require.NoError(t, err)
	require.NotEqual(t, uuid.Nil, id)
	require.Equal(t, "PUT", put.Method)
	require.NotEmpty(t, put.URL)

	obj, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, media.StatePending, obj.State)
	require.Equal(t, media.ScanPending, obj.ScanState)
	require.Equal(t, owner, obj.OwnerID)

	completed, err := svc.Complete(ctx, owner, id)
	require.NoError(t, err)
	require.Equal(t, media.StatePending, completed.State)
	require.True(t, jobs.called)
	require.Equal(t, media.ProcessJobKind, jobs.args.Kind())
}

func TestServiceCompleteRejectsAnotherOwner(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := testkit.NewS3(t)
	ctx := context.Background()
	svc := media.NewService(db.NewRunner(pool), media.NewRepository(pool), store, nil, 40)

	id, _, err := svc.Presign(ctx, uuid.New(), media.Upload{
		Kind:        media.KindMissionArtifact,
		ContentType: "text/plain",
		SizeBytes:   5,
	})
	require.NoError(t, err)

	_, err = svc.Complete(ctx, uuid.New(), id)
	require.ErrorIs(t, err, media.ErrNotFound)
}

func TestServicePresignDailyQuota(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := testkit.NewS3(t)
	ctx := context.Background()
	svc := media.NewService(db.NewRunner(pool), media.NewRepository(pool), store, nil, 1)
	owner := uuid.New()
	in := media.Upload{Kind: media.KindAttachment, ContentType: "text/plain", SizeBytes: 5}

	_, _, err := svc.Presign(ctx, owner, in)
	require.NoError(t, err)

	_, _, err = svc.Presign(ctx, owner, in)
	require.ErrorIs(t, err, media.ErrQuotaExceeded)

	// The quota is per owner.
	_, _, err = svc.Presign(ctx, uuid.New(), in)
	require.NoError(t, err)
}

func TestServicePresignStagedCap(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := testkit.NewS3(t)
	ctx := context.Background()
	svc := media.NewService(db.NewRunner(pool), media.NewRepository(pool), store, nil, 40)
	owner := uuid.New()
	in := media.Upload{Kind: media.KindMissionArtifact, ContentType: "text/plain", SizeBytes: media.MaxFileSize}

	// Four full files fill the 100 MB cap; the fifth cannot join the submission.
	for i := range 4 {
		_, _, err := svc.Presign(ctx, owner, in)
		require.NoError(t, err, "upload %d", i)
	}
	_, _, err := svc.Presign(ctx, owner, in)
	require.ErrorIs(t, err, media.ErrTooLarge)
}
