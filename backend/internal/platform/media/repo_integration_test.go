//go:build integration

package media_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/media"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func newInput(t *testing.T) media.CreateInput {
	t.Helper()
	owner := uuid.MustParse("018f0000-0000-7000-8000-000000000001")
	id := uuid.New()
	return media.CreateInput{
		ID:          id,
		OwnerID:     owner,
		Kind:        media.KindMissionArtifact,
		ObjectKey:   media.ObjectKey(owner, id, time.Now()),
		ContentType: "text/plain",
		SizeBytes:   12,
	}
}

func TestRepositoryAgainstPostgres(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	repo := media.NewRepository(pool)
	in := newInput(t)

	var obj media.Object
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		var err error
		obj, err = repo.Create(ctx, tx, in)
		return err
	}))
	require.Equal(t, media.StatePending, obj.State)
	require.Nil(t, obj.AvailableAt)
	require.WithinDuration(t, time.Now(), obj.CreatedAt, time.Minute)

	got, err := repo.Get(ctx, in.ID)
	require.NoError(t, err)
	require.Equal(t, in.ObjectKey, got.ObjectKey)

	changed, err := repo.MarkAvailable(ctx, in.ID, media.ScanPassed)
	require.NoError(t, err)
	require.True(t, changed)
	changed, err = repo.MarkAvailable(ctx, in.ID, media.ScanPassed)
	require.NoError(t, err)
	require.False(t, changed, "a second mark changes nothing")

	got, err = repo.Get(ctx, in.ID)
	require.NoError(t, err)
	require.Equal(t, media.StateAvailable, got.State)
	require.Equal(t, media.ScanPassed, got.ScanState)
	require.NotNil(t, got.AvailableAt)

	_, err = repo.Get(ctx, uuid.New())
	require.ErrorIs(t, err, media.ErrNotFound)
}

func TestRepositoryRejectAndDelete(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	repo := media.NewRepository(pool)

	rejected := newInput(t)
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		_, err := repo.Create(ctx, tx, rejected)
		return err
	}))
	changed, err := repo.MarkRejected(ctx, rejected.ID, media.ScanFailed)
	require.NoError(t, err)
	require.True(t, changed)
	changed, err = repo.MarkAvailable(ctx, rejected.ID, media.ScanPassed)
	require.NoError(t, err)
	require.False(t, changed, "a rejected row cannot become available")

	pending := newInput(t)
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		_, err := repo.Create(ctx, tx, pending)
		return err
	}))
	before := time.Now().Add(time.Hour)
	list, err := repo.ListPendingBefore(ctx, before, 10)
	require.NoError(t, err)
	require.Len(t, list, 1, "the rejected row is not pending")
	require.Equal(t, pending.ID, list[0].ID)

	changed, err = repo.MarkDeleted(ctx, pending.ID)
	require.NoError(t, err)
	require.True(t, changed)
	got, err := repo.Get(ctx, pending.ID)
	require.NoError(t, err)
	require.Equal(t, media.StateDeleted, got.State)
}

func TestRepositoryRejectsDuplicateKey(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	repo := media.NewRepository(pool)
	in := newInput(t)

	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		_, err := repo.Create(ctx, tx, in)
		return err
	}))
	in.ID = uuid.New() // new row, same object key
	err := db.WithTx(ctx, pool, func(tx db.Tx) error {
		_, err := repo.Create(ctx, tx, in)
		return err
	})
	require.True(t, db.IsCode(err, db.CodeUniqueViolation), "object keys are unique: %v", err)
}

func TestProcessorAgainstRealStorage(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := testkit.NewS3(t)
	ctx := context.Background()
	repo := media.NewRepository(pool)
	in := newInput(t)
	in.SizeBytes = 5

	var obj media.Object
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		var err error
		obj, err = repo.Create(ctx, tx, in)
		return err
	}))

	// Upload the object with the size the row declares.
	put, err := store.PresignPut(in.ObjectKey, in.ContentType, 0)
	require.NoError(t, err)
	req, err := http.NewRequestWithContext(ctx, put.Method, put.URL, strings.NewReader("12345"))
	require.NoError(t, err)
	for k, v := range put.Headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	proc := media.NewProcessor(repo, store, nil, nil)
	require.NoError(t, proc.Work(ctx, &river.Job[media.ProcessArgs]{Args: media.ProcessArgs{MediaID: obj.ID}}))

	got, err := repo.Get(ctx, obj.ID)
	require.NoError(t, err)
	require.Equal(t, media.StateAvailable, got.State)
}

func TestProcessorRejectsMissingObject(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := testkit.NewS3(t)
	ctx := context.Background()
	repo := media.NewRepository(pool)
	in := newInput(t)

	var obj media.Object
	require.NoError(t, db.WithTx(ctx, pool, func(tx db.Tx) error {
		var err error
		obj, err = repo.Create(ctx, tx, in)
		return err
	}))

	proc := media.NewProcessor(repo, store, nil, nil)
	require.NoError(t, proc.Work(ctx, &river.Job[media.ProcessArgs]{Args: media.ProcessArgs{MediaID: obj.ID}}))

	got, err := repo.Get(ctx, obj.ID)
	require.NoError(t, err)
	require.Equal(t, media.StateRejected, got.State)
}
