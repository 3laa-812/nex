//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
)

func seedSubmission(t *testing.T, ctx context.Context, store *Store, missionID, owner uuid.UUID) uuid.UUID {
	t.Helper()
	subID := uuid.New()
	_, err := store.pool.Exec(ctx, `
		INSERT INTO mission.submissions (id, mission_id, submitted_by, state)
		VALUES ($1, $2, $3, 'submitted')`,
		subID, missionID, owner)
	require.NoError(t, err)
	return subID
}

func TestProcessLogAppendReplayAndPage(t *testing.T) {
	store, ctx := newStore(t)
	missionID := uuid.MustParse("01930000-0000-7000-8000-000000000601")
	owner := uuid.New()
	insertMission(t, ctx, store, missionID, "process-log-mission", "published", 1)
	subID := seedSubmission(t, ctx, store, missionID, owner)

	body := domain.ProcessLogBody{Text: "tried the naive join, it timed out"}
	base := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	for i := range 3 {
		_, err := store.InsertProcessLog(ctx, nil, domain.ProcessLogEntry{
			ID: uuid.New(), SubmissionID: subID, AuthorID: owner,
			ClientID: uuid.New(), Kind: domain.ProcessLogNote,
			Body: body, CreatedAt: base.Add(time.Duration(i) * time.Minute),
		})
		require.NoError(t, err)
	}

	// Paging: two pages of two and one.
	first, err := store.ListProcessLog(ctx, nil, subID, nil, uuid.Nil, 2)
	require.NoError(t, err)
	require.Len(t, first, 2)
	after := first[1].CreatedAt
	second, err := store.ListProcessLog(ctx, nil, subID, &after, first[1].ID, 2)
	require.NoError(t, err)
	require.Len(t, second, 1)
	require.Equal(t, base.Add(2*time.Minute), second[0].CreatedAt)

	// A client id replay returns the stored entry, not a new row.
	clientID := uuid.New()
	firstEntry := domain.ProcessLogEntry{
		ID: uuid.New(), SubmissionID: subID, AuthorID: owner,
		ClientID: clientID, Kind: domain.ProcessLogDecision,
		Body: domain.ProcessLogBody{Text: "switched to an index"},
		CreatedAt: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC),
	}
	stored, err := store.InsertProcessLog(ctx, nil, firstEntry)
	require.NoError(t, err)
	found, ok, err := store.FindByClient(ctx, nil, subID, owner, clientID)
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, stored.ID, found.ID)

	_, ok, err = store.FindByClient(ctx, nil, subID, owner, uuid.New())
	require.NoError(t, err)
	require.False(t, ok)
}

func TestProcessLogRejectsUpdateAndDelete(t *testing.T) {
	store, ctx := newStore(t)
	missionID := uuid.MustParse("01930000-0000-7000-8000-000000000602")
	owner := uuid.New()
	insertMission(t, ctx, store, missionID, "process-log-immutable", "published", 1)
	subID := seedSubmission(t, ctx, store, missionID, owner)

	_, err := store.InsertProcessLog(ctx, nil, domain.ProcessLogEntry{
		ID: uuid.New(), SubmissionID: subID, AuthorID: owner,
		ClientID: uuid.New(), Kind: domain.ProcessLogNote,
		Body: domain.ProcessLogBody{Text: "hello"},
	})
	require.NoError(t, err)

	_, err = store.pool.Exec(ctx, `UPDATE mission.process_log SET body = '{}' WHERE submission_id = $1`, subID)
	require.Error(t, err, "the append-only trigger must reject updates")
	_, err = store.pool.Exec(ctx, `DELETE FROM mission.process_log WHERE submission_id = $1`, subID)
	require.Error(t, err, "the append-only trigger must reject deletes")
}