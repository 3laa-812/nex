//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestNotesActionItemsFeedback(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := NewStore(pool)
	runner := db.NewRunner(pool)
	ctx := context.Background()

	mentor := uuid.New()
	student := uuid.New()
	start := time.Date(2027, 2, 2, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)

	var bookingID uuid.UUID
	err := runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		id, err := store.CreateBooking(ctx, tx, mentor, student, start, end, "qna", nil, nil)
		if err != nil {
			return err
		}
		bookingID = id
		return nil
	})
	require.NoError(t, err)

	// notes upsert + read
	ms := "summary"
	sn := "notes"
	ver, err := store.UpsertSessionNotes(ctx, bookingID, &ms, &sn, 0)
	require.NoError(t, err)
	require.Equal(t, 1, ver)
	got, err := store.GetSessionNotes(ctx, bookingID)
	require.NoError(t, err)
	require.Equal(t, "summary", *got.MentorSummary)

	// action item create + update
	aiID, err := store.CreateActionItem(ctx, bookingID, student, mentor, "do thing", nil, nil)
	require.NoError(t, err)
	ok, err := store.UpdateActionItem(ctx, aiID, mentor, domain.ActionItemDone)
	require.NoError(t, err)
	require.True(t, ok)
	items, err := store.ListActionItems(ctx, bookingID)
	require.NoError(t, err)
	require.Len(t, items, 1)
	require.Equal(t, domain.ActionItemDone, items[0].State)

	// feedback create + duplicate
	err = store.CreateFeedback(ctx, bookingID, student, 5, nil, nil)
	require.NoError(t, err)
	err = store.CreateFeedback(ctx, bookingID, student, 4, nil, nil)
	require.ErrorIs(t, err, domain.ErrDuplicateFeedback)
	fbs, err := store.ListFeedback(ctx, bookingID)
	require.NoError(t, err)
	require.Len(t, fbs, 1)
}
