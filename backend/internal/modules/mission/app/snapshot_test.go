package app

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeSnapshots struct {
	stored    domain.Submission
	err       error
	key       string
	setCalled bool
}

func (f *fakeSnapshots) GetSubmission(context.Context, db.Tx, uuid.UUID) (domain.Submission, error) {
	if f.err != nil {
		return domain.Submission{}, f.err
	}
	return f.stored, nil
}

func (f *fakeSnapshots) SetSnapshotKey(_ context.Context, _ db.Tx, _ uuid.UUID, key string) (bool, error) {
	f.setCalled = true
	f.key = key
	return true, nil
}

type fakeArchiver struct {
	body  string
	err   error
	calls int
}

func (f *fakeArchiver) Archive(context.Context, string, string) (io.ReadSeekCloser, int64, error) {
	f.calls++
	if f.err != nil {
		return nil, 0, f.err
	}
	return nopCloser{bytes.NewReader([]byte(f.body))}, int64(len(f.body)), nil
}

type nopCloser struct{ *bytes.Reader }

func (nopCloser) Close() error { return nil }

type fakeStore struct {
	key  string
	body []byte
}

func (f *fakeStore) Put(_ context.Context, key, _ string, body io.ReadSeeker, _ int64) error {
	raw, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	f.key = key
	f.body = raw
	return nil
}

func snapshotService(subs *fakeSnapshots, arch *fakeArchiver, store *fakeStore) *Service {
	return NewService(nil, Options{Tx: fakeTx{}, Snapshots: subs, Archives: arch, SnapshotStore: store})
}

func TestSnapshotStoresTheRepositoryAtTheCommit(t *testing.T) {
	id := uuid.New()
	sha := "abc1234"
	url := "https://github.com/nex/demo"
	subs := &fakeSnapshots{stored: domain.Submission{ID: id, RepoURL: &url, CommitSHA: &sha}}
	arch := &fakeArchiver{body: "tar bytes"}
	store := &fakeStore{}

	stored, err := snapshotService(subs, arch, store).SnapshotSubmission(context.Background(), id)
	require.NoError(t, err)
	require.True(t, stored)
	require.Equal(t, 1, arch.calls)
	require.Equal(t, "snapshots/"+id.String()+"/"+sha+".tar.gz", store.key)
	require.Equal(t, subs.key, store.key)
	require.Equal(t, []byte("tar bytes"), store.body)
}

func TestSnapshotSkipsWhenTheKeyIsSet(t *testing.T) {
	id := uuid.New()
	sha := "abc1234"
	url := "https://github.com/nex/demo"
	key := "snapshots/" + id.String() + "/" + sha + ".tar.gz"
	subs := &fakeSnapshots{stored: domain.Submission{ID: id, RepoURL: &url, CommitSHA: &sha, SnapshotKey: &key}}
	arch := &fakeArchiver{body: "tar bytes"}
	store := &fakeStore{}

	stored, err := snapshotService(subs, arch, store).SnapshotSubmission(context.Background(), id)
	require.NoError(t, err)
	require.False(t, stored)
	require.Zero(t, arch.calls, "a stored snapshot must not download again")
	require.Empty(t, store.key)
	require.False(t, subs.setCalled)
}

func TestSnapshotSkipsASubmissionWithoutARepository(t *testing.T) {
	id := uuid.New()
	subs := &fakeSnapshots{stored: domain.Submission{ID: id}}
	arch := &fakeArchiver{}

	stored, err := snapshotService(subs, arch, &fakeStore{}).SnapshotSubmission(context.Background(), id)
	require.ErrorIs(t, err, domain.ErrNoRepository)
	require.False(t, stored)
	require.Zero(t, arch.calls)
}
