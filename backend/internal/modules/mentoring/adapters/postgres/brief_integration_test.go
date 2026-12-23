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

func TestBookingBriefAndLastSessionSummary(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := NewStore(pool)
	runner := db.NewRunner(pool)
	ctx := context.Background()

	mentor := uuid.New()
	student := uuid.New()
	prevStart := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	curStart := time.Date(2027, 1, 8, 10, 0, 0, 0, time.UTC)

	var prevID, curID uuid.UUID
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		prevID, err = store.CreateBooking(ctx, tx, mentor, student, prevStart, prevStart.Add(time.Hour), "qna", nil, nil)
		if err != nil {
			return err
		}
		curID, err = store.CreateBooking(ctx, tx, mentor, student, curStart, curStart.Add(time.Hour), "qna", nil, []byte(`{"goal":"ship"}`))
		return err
	}))

	// Notes on the completed previous session become the last session summary.
	ok, err := store.UpdateBookingState(ctx, prevID, domain.BookingConfirmed, domain.BookingCompleted, nil)
	require.NoError(t, err)
	require.True(t, ok)
	summary := "went well"
	_, err = store.UpsertSessionNotes(ctx, prevID, &summary, nil, 0)
	require.NoError(t, err)

	last, err := store.LastSessionSummary(ctx, mentor, student, curID)
	require.NoError(t, err)
	require.NotNil(t, last)
	require.Equal(t, prevID, last.BookingID)
	require.Equal(t, "went well", last.Summary)
	require.Equal(t, prevStart.Add(time.Hour).UTC(), last.EndedAt.UTC())

	// Brief round trip and intake mapping on GetBooking.
	raw := []byte(`{"goal":"ship the api"}`)
	require.NoError(t, store.SetBookingBrief(ctx, curID, raw))
	got, err := store.GetBookingBrief(ctx, curID)
	require.NoError(t, err)
	require.JSONEq(t, string(raw), string(got))

	b, err := store.GetBooking(ctx, curID)
	require.NoError(t, err)
	require.NotEmpty(t, b.Intake)
}
