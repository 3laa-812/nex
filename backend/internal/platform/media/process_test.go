package media

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/stretchr/testify/require"
)

type fakeRepo struct {
	obj       Object
	getErr    error
	available bool
	rejected  bool
}

func (f *fakeRepo) Get(_ context.Context, id uuid.UUID) (Object, error) {
	if f.getErr != nil {
		return Object{}, f.getErr
	}
	if f.obj.ID != id {
		return Object{}, ErrNotFound
	}
	return f.obj, nil
}

func (f *fakeRepo) MarkAvailable(_ context.Context, id uuid.UUID, scan ScanState) (bool, error) {
	if f.obj.State != StatePending || f.obj.ID != id {
		return false, nil
	}
	f.obj.State = StateAvailable
	f.obj.ScanState = scan
	f.available = true
	return true, nil
}

func (f *fakeRepo) MarkRejected(_ context.Context, id uuid.UUID, scan ScanState) (bool, error) {
	if f.obj.State != StatePending || f.obj.ID != id {
		return false, nil
	}
	f.obj.State = StateRejected
	f.obj.ScanState = scan
	f.rejected = true
	return true, nil
}

func (f *fakeRepo) UpdateSizeBytes(_ context.Context, _ uuid.UUID, size int64) error {
	f.obj.SizeBytes = size
	return nil
}

func (f *fakeRepo) SetThumbnail(_ context.Context, _ uuid.UUID, key string) error {
	f.obj.ThumbnailKey = &key
	return nil
}

type fakeStore struct {
	info ObjectInfo
	err  error
}

func (f *fakeStore) Stat(_ context.Context, _ string) (ObjectInfo, error) { return f.info, f.err }

type fakeScanner struct {
	err error
	key string
}

func (f *fakeScanner) Scan(_ context.Context, key string) error {
	f.key = key
	return f.err
}

func pendingObject() Object {
	return Object{
		ID:          uuid.MustParse("018f0000-0000-7000-8000-0000000000aa"),
		OwnerID:     uuid.MustParse("018f0000-0000-7000-8000-000000000001"),
		Kind:        KindAvatar,
		ObjectKey:   "u/018f0000-0000-7000-8000-000000000001/2027/03/018f0000-0000-7000-8000-0000000000aa",
		ContentType: "image/png",
		SizeBytes:   4096,
		State:       StatePending,
		CreatedAt:   time.Date(2027, 3, 1, 10, 0, 0, 0, time.UTC),
	}
}

func run(t *testing.T, p *Processor, id uuid.UUID) error {
	t.Helper()
	return p.Work(context.Background(), &river.Job[ProcessArgs]{Args: ProcessArgs{MediaID: id}})
}

func TestProcessorMarksAvailable(t *testing.T) {
	obj := pendingObject()
	repo := &fakeRepo{obj: obj}
	store := &fakeStore{info: ObjectInfo{Size: obj.SizeBytes, ContentType: "image/png"}}

	require.NoError(t, run(t, NewProcessor(repo, store, nil, nil), obj.ID))
	require.Equal(t, StateAvailable, repo.obj.State)
	require.Equal(t, ScanSkipped, repo.obj.ScanState)

	// A replay reads the available row and changes nothing.
	require.NoError(t, run(t, NewProcessor(repo, store, nil, nil), obj.ID))
	require.Equal(t, StateAvailable, repo.obj.State)
}

func TestProcessorRejects(t *testing.T) {
	t.Run("object missing", func(t *testing.T) {
		obj := pendingObject()
		repo := &fakeRepo{obj: obj}
		store := &fakeStore{err: ErrNotFound}
		require.NoError(t, run(t, NewProcessor(repo, store, nil, nil), obj.ID))
		require.Equal(t, StateRejected, repo.obj.State)
	})

	t.Run("size mismatch", func(t *testing.T) {
		obj := pendingObject()
		repo := &fakeRepo{obj: obj}
		store := &fakeStore{info: ObjectInfo{Size: obj.SizeBytes + 1}}
		require.NoError(t, run(t, NewProcessor(repo, store, nil, nil), obj.ID))
		require.Equal(t, StateRejected, repo.obj.State)
	})

	t.Run("verifier", func(t *testing.T) {
		obj := pendingObject()
		repo := &fakeRepo{obj: obj}
		store := &fakeStore{info: ObjectInfo{Size: obj.SizeBytes}}
		verifier := VerifierFunc(func(context.Context, Object, ObjectInfo) error {
			return ErrRejected
		})
		require.NoError(t, run(t, NewProcessor(repo, store, verifier, nil), obj.ID))
		require.Equal(t, StateRejected, repo.obj.State)
	})
}

func TestProcessorRunsScanner(t *testing.T) {
	obj := pendingObject()
	repo := &fakeRepo{obj: obj}
	store := &fakeStore{info: ObjectInfo{Size: obj.SizeBytes}}
	scanner := &fakeScanner{}

	require.NoError(t, run(t, NewProcessor(repo, store, nil, nil).WithScanner(scanner), obj.ID))
	require.Equal(t, obj.ObjectKey, scanner.key)
	require.Equal(t, StateAvailable, repo.obj.State)
	require.Equal(t, ScanPassed, repo.obj.ScanState)
}

func TestProcessorRejectsVirus(t *testing.T) {
	obj := pendingObject()
	repo := &fakeRepo{obj: obj}
	store := &fakeStore{info: ObjectInfo{Size: obj.SizeBytes}}
	scanner := &fakeScanner{err: ErrRejected}

	require.NoError(t, run(t, NewProcessor(repo, store, nil, nil).WithScanner(scanner), obj.ID))
	require.Equal(t, StateRejected, repo.obj.State)
	require.Equal(t, ScanFailed, repo.obj.ScanState)
}

func TestProcessorRetriesOnStorageError(t *testing.T) {
	obj := pendingObject()
	repo := &fakeRepo{obj: obj}
	store := &fakeStore{err: errors.New("connection refused")}

	err := run(t, NewProcessor(repo, store, nil, nil), obj.ID)
	require.Error(t, err)
	require.Equal(t, StatePending, repo.obj.State, "a storage blip keeps the row pending for the retry")
	require.False(t, repo.rejected)
}

func TestProcessorSkipsMissingRow(t *testing.T) {
	repo := &fakeRepo{getErr: ErrNotFound}
	store := &fakeStore{}
	require.NoError(t, run(t, NewProcessor(repo, store, nil, nil), uuid.New()))
}

func TestProcessArgsKind(t *testing.T) {
	require.Equal(t, "media.process", ProcessArgs{}.Kind())
	require.Equal(t, "media.process", ProcessJobKind)
}
