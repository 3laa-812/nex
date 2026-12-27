package idempotency

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeCompleter struct {
	calls  int
	status int
	body   []byte
	err    error
}

func (f *fakeCompleter) CompleteTx(_ context.Context, _ db.Tx, _ uuid.UUID, _ string, status int, body []byte) error {
	f.calls++
	f.status = status
	f.body = body
	return f.err
}

func TestCompleteInTx_CommitsAtomicallyAndMarksContext(t *testing.T) {
	k := &Key{UserID: uuid.New(), Key: uuid.NewString(), Route: "/v1/bookings"}
	ctx := WithKey(context.Background(), k)
	comp := &fakeCompleter{}

	require.False(t, k.Committed())
	err := CompleteInTx(ctx, nil, comp, 201, map[string]string{"id": "b1"})
	require.NoError(t, err)
	require.Equal(t, 1, comp.calls)
	require.Equal(t, 201, comp.status)
	require.JSONEq(t, `{"id":"b1"}`, string(comp.body))
	require.True(t, k.Committed())
}

func TestCompleteInTx_DoesNotMarkCommittedOnError(t *testing.T) {
	k := &Key{UserID: uuid.New(), Key: uuid.NewString(), Route: "/v1/bookings"}
	ctx := WithKey(context.Background(), k)
	comp := &fakeCompleter{err: errors.New("tx aborted")}

	err := CompleteInTx(ctx, nil, comp, 201, map[string]string{"id": "b1"})
	require.Error(t, err)
	require.False(t, k.Committed())
}

func TestCompleteInTx_NoopWithoutKey(t *testing.T) {
	comp := &fakeCompleter{}
	err := CompleteInTx(context.Background(), nil, comp, 201, map[string]string{"id": "b1"})
	require.NoError(t, err)
	require.Equal(t, 0, comp.calls)
}
