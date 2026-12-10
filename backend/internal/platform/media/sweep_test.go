package media

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type sweepRepo struct {
	items   []Object
	deleted []uuid.UUID
}

func (r *sweepRepo) ListPendingBefore(_ context.Context, _ time.Time, limit int32) ([]Object, error) {
	var out []Object
	for _, o := range r.items {
		if o.State != StatePending {
			continue
		}
		out = append(out, o)
		if len(out) == int(limit) {
			break
		}
	}
	return out, nil
}

func (r *sweepRepo) MarkDeleted(_ context.Context, id uuid.UUID) (bool, error) {
	for i := range r.items {
		if r.items[i].ID == id && r.items[i].State == StatePending {
			r.items[i].State = StateDeleted
			r.deleted = append(r.deleted, id)
			return true, nil
		}
	}
	return false, nil
}

type sweepStore struct {
	keys []string
	err  error
}

func (s *sweepStore) Delete(_ context.Context, key string) error {
	if s.err != nil {
		return s.err
	}
	s.keys = append(s.keys, key)
	return nil
}

func staleObject(n int) Object {
	return Object{
		ID:        uuid.New(),
		ObjectKey: "u/018f0000-0000-7000-8000-000000000001/2027/01/" + uuid.NewString(),
		State:     StatePending,
		CreatedAt: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(n) * time.Minute),
	}
}

func TestSweepDeletesStaleUploads(t *testing.T) {
	a, b := staleObject(1), staleObject(2)
	repo := &sweepRepo{items: []Object{a, b}}
	store := &sweepStore{}

	n, err := NewSweeper(repo, store, nil).SweepBefore(context.Background(), time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Equal(t, 2, n)
	require.Equal(t, []string{a.ObjectKey, b.ObjectKey}, store.keys)
	require.Equal(t, []uuid.UUID{a.ID, b.ID}, repo.deleted)
	require.Equal(t, StateDeleted, repo.items[0].State)
}

func TestSweepKeepsRowsWhenStorageFails(t *testing.T) {
	a := staleObject(1)
	repo := &sweepRepo{items: []Object{a}}
	store := &sweepStore{err: errors.New("connection refused")}

	_, err := NewSweeper(repo, store, nil).SweepBefore(context.Background(), time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC))
	require.Error(t, err)
	require.Empty(t, repo.deleted)
	require.Equal(t, StatePending, repo.items[0].State, "the row stays pending for the retry")
}

func TestSweepPagesThroughManyRows(t *testing.T) {
	items := make([]Object, 0, int(sweepPage)+1)
	for i := range int(sweepPage) + 1 {
		items = append(items, staleObject(i))
	}
	repo := &sweepRepo{items: items}
	store := &sweepStore{}

	n, err := NewSweeper(repo, store, nil).SweepBefore(context.Background(), time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	require.Equal(t, int(sweepPage)+1, n)
	require.Len(t, store.keys, int(sweepPage)+1)
}

func TestSweepArgsKind(t *testing.T) {
	require.Equal(t, "platform.media.sweep", SweepArgs{}.Kind())
	require.Equal(t, "platform.media.sweep", SweepJobKind)
}
