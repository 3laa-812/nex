package media

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

type fakePurgeRepo struct {
	objects []Object
	deleted []uuid.UUID
}

func (f *fakePurgeRepo) ListByOwner(_ context.Context, _ db.Tx, ownerID uuid.UUID) ([]Object, error) {
	var out []Object
	for _, o := range f.objects {
		if o.OwnerID == ownerID {
			out = append(out, o)
		}
	}
	return out, nil
}

func (f *fakePurgeRepo) MarkDeletedTx(_ context.Context, _ db.Tx, id uuid.UUID) error {
	f.deleted = append(f.deleted, id)
	return nil
}

type fakeDeleter struct {
	keys []string
	errs map[string]error
}

func (f *fakeDeleter) Delete(_ context.Context, key string) error {
	f.keys = append(f.keys, key)
	if err, ok := f.errs[key]; ok {
		return err
	}
	return nil
}

func TestSubscribePurge_DeletesObjectsAndThumbnails(t *testing.T) {
	userID := uuid.New()
	thumb := "thumbs/1.webp"
	obj1 := Object{ID: uuid.New(), OwnerID: userID, ObjectKey: "uploads/1.pdf", ThumbnailKey: &thumb}
	obj2 := Object{ID: uuid.New(), OwnerID: userID, ObjectKey: "uploads/2.png"}

	repo := &fakePurgeRepo{objects: []Object{obj1, obj2}}
	deleter := &fakeDeleter{errs: map[string]error{"uploads/2.png": ErrNotFound}}

	reg := events.NewRegistry()
	require.NoError(t, SubscribePurge(reg, repo, deleter, nil))
	handlers := reg.Consumers("user.purge")
	require.NotEmpty(t, handlers)

	payload, _ := json.Marshal(map[string]any{"userId": userID})
	err := handlers[0].Handler(context.Background(), nil, events.Event{Type: "user.purge", Data: payload})
	require.NoError(t, err)
	require.Equal(t, []string{"uploads/1.pdf", "thumbs/1.webp", "uploads/2.png"}, deleter.keys)
	require.Equal(t, []uuid.UUID{obj1.ID, obj2.ID}, repo.deleted)
}

func TestSubscribePurge_FailsClosedOnStorageError(t *testing.T) {
	userID := uuid.New()
	obj := Object{ID: uuid.New(), OwnerID: userID, ObjectKey: "uploads/secret.pdf"}
	repo := &fakePurgeRepo{objects: []Object{obj}}
	deleter := &fakeDeleter{errs: map[string]error{"uploads/secret.pdf": errors.New("s3 timeout")}}

	reg := events.NewRegistry()
	require.NoError(t, SubscribePurge(reg, repo, deleter, nil))
	handlers := reg.Consumers("user.purge")
	payload, _ := json.Marshal(map[string]any{"userId": userID})

	err := handlers[0].Handler(context.Background(), nil, events.Event{Type: "user.purge", Data: payload})
	require.Error(t, err)
	require.Empty(t, repo.deleted)
}
