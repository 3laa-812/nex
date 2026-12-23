//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func newStore(t *testing.T) (*Store, context.Context) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	return NewStore(pool), context.Background()
}

func insertItem(t *testing.T, ctx context.Context, store *Store, studentID, skillID uuid.UUID, kind domain.Kind, level domain.Level) uuid.UUID {
	t.Helper()
	id := uuid.New()
	reviewer := uuid.New()
	require.NoError(t, db.NewRunner(store.pool).Run(ctx, func(ctx context.Context, tx db.Tx) error {
		_, err := store.InsertItem(ctx, tx, domain.Item{
			ID:          id,
			StudentID:   studentID,
			SkillID:     skillID,
			Kind:        kind,
			ReviewerID:  &reviewer,
			Level:       level,
			OccurredAt:  time.Now().UTC(),
			ContentHash: []byte("hash-" + id.String()),
			CreatedAt:   time.Now().UTC(),
		})
		return err
	}))
	return id
}

func TestEvidenceRejectsUpdateAndDelete(t *testing.T) {
	store, ctx := newStore(t)
	student := uuid.New()
	skill := uuid.New()
	id := insertItem(t, ctx, store, student, skill, domain.KindMentorReview, 2)

	_, err := store.pool.Exec(ctx, `UPDATE evidence.evidence_items SET level = 4 WHERE id = $1`, id)
	require.Error(t, err, "the append-only trigger must reject updates")
	_, err = store.pool.Exec(ctx, `DELETE FROM evidence.evidence_items WHERE id = $1`, id)
	require.Error(t, err, "the append-only trigger must reject deletes")
}

func TestEvidenceListsNewestFirst(t *testing.T) {
	store, ctx := newStore(t)
	student := uuid.New()
	skill := uuid.New()
	other := uuid.New()

	insertItem(t, ctx, store, student, skill, domain.KindMentorReview, 2)
	time.Sleep(2 * time.Millisecond)
	insertItem(t, ctx, store, student, skill, domain.KindPeerReview, 1)
	insertItem(t, ctx, store, student, other, domain.KindLiveDefense, 4)

	items, err := store.ListByStudentSkill(ctx, student, skill)
	require.NoError(t, err)
	require.Len(t, items, 2)
	require.False(t, items[0].OccurredAt.Before(items[1].OccurredAt), "newest first")

	all, err := store.ListByStudent(ctx, student)
	require.NoError(t, err)
	require.Len(t, all, 3)
}
