//go:build integration

package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func insertMission(t *testing.T, ctx context.Context, store *Store, id uuid.UUID, slug, status string, difficulty int) {
	t.Helper()
	_, err := store.pool.Exec(ctx, `
		INSERT INTO mission.missions
			(id, slug, title, brief, kind, team_min, team_max, difficulty,
			 est_hours, skill_ids, rubric_id, deliverables, status)
		VALUES ($1, $2, '{"ar":"عنوان","en":"Title"}', '{"ar":"نبذة","en":"Brief"}',
			'individual', 1, 1, $3, 4, ARRAY[]::uuid[], $4,
			'[{"key":"repo","type":"repo","required":true}]', $5)`,
		id, slug, difficulty, uuid.New(), status)
	require.NoError(t, err)
}

func newStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	return NewStore(pool), context.Background()
}

func TestStoreListPublishedOnly(t *testing.T) {
	store, ctx := newStore(t)
	published := uuid.MustParse("01930000-0000-7000-8000-000000000401")
	draft := uuid.MustParse("01930000-0000-7000-8000-000000000402")
	insertMission(t, ctx, store, published, "published-mission", "published", 1)
	insertMission(t, ctx, store, draft, "draft-mission", "draft", 1)

	rows, err := store.ListPublished(ctx, nil, nil, 0, uuid.Nil, 20)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, published, rows[0].ID)
	require.Equal(t, "Title", rows[0].Title["en"])
	require.Len(t, rows[0].Deliverables, 1)
}

func TestStoreCursorPaging(t *testing.T) {
	store, ctx := newStore(t)
	first := uuid.MustParse("01930000-0000-7000-8000-000000000411")
	second := uuid.MustParse("01930000-0000-7000-8000-000000000412")
	insertMission(t, ctx, store, first, "first-mission", "published", 1)
	insertMission(t, ctx, store, second, "second-mission", "published", 1)

	rows, err := store.ListPublished(ctx, nil, nil, 0, uuid.Nil, 2)
	require.NoError(t, err)
	require.Len(t, rows, 2)

	rows, err = store.ListPublished(ctx, nil, nil, 1, first, 2)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, second, rows[0].ID)
}

func TestStoreGetPublishedRejectsDraft(t *testing.T) {
	store, ctx := newStore(t)
	draft := uuid.MustParse("01930000-0000-7000-8000-000000000421")
	insertMission(t, ctx, store, draft, "draft-mission", "draft", 1)

	_, err := store.GetPublished(ctx, draft)
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestStoreEnrollIsIdempotent(t *testing.T) {
	store, ctx := newStore(t)
	missionID := uuid.MustParse("01930000-0000-7000-8000-000000000431")
	studentID := uuid.New()
	insertMission(t, ctx, store, missionID, "enroll-mission", "published", 1)

	first, err := store.Enroll(ctx, missionID, studentID)
	require.NoError(t, err)
	second, err := store.Enroll(ctx, missionID, studentID)
	require.NoError(t, err)
	require.Equal(t, first.ID, second.ID)
	require.Equal(t, studentID, first.StudentID)

	var count int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT count(*) FROM mission.enrollments WHERE mission_id = $1 AND student_id = $2`,
		missionID, studentID).Scan(&count))
	require.Equal(t, 1, count)
}
