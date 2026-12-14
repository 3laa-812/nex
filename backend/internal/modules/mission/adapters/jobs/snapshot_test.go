package jobs

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

type fakeEnqueuer struct {
	args river.JobArgs
	opts *river.InsertOpts
}

func (f *fakeEnqueuer) InsertTx(_ context.Context, _ db.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	f.args = args
	f.opts = opts
	return &rivertype.JobInsertResult{}, nil
}

func TestSubscribeEnqueuesASnapshotForSubmissionCreated(t *testing.T) {
	reg := events.NewRegistry()
	enq := &fakeEnqueuer{}
	require.NoError(t, Subscribe(reg, enq))

	consumers := reg.Consumers("submission.created")
	require.Len(t, consumers, 1)
	require.Equal(t, ConsumerSnapshot, consumers[0].Consumer)

	id := uuid.New()
	data, err := json.Marshal(map[string]any{"submissionId": id})
	require.NoError(t, err)
	require.NoError(t, consumers[0].Handler(context.Background(), nil, events.Event{Type: "submission.created", Data: data}))

	args, ok := enq.args.(SnapshotArgs)
	require.True(t, ok)
	require.Equal(t, id, args.SubmissionID)
	require.NotNil(t, enq.opts)
	require.True(t, enq.opts.UniqueOpts.ByArgs, "a replay must not add a second snapshot job")
}

func TestSubscribeRejectsAnEventWithoutASubmission(t *testing.T) {
	reg := events.NewRegistry()
	require.NoError(t, Subscribe(reg, &fakeEnqueuer{}))

	err := reg.Consumers("submission.created")[0].Handler(context.Background(), nil, events.Event{Data: []byte(`{}`)})
	require.Error(t, err)
}
