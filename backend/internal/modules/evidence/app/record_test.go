package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeRepo struct {
	inserted []domain.Item
	err      error
}

func (f *fakeRepo) InsertItem(_ context.Context, _ db.Tx, item domain.Item) (domain.Item, error) {
	if f.err != nil {
		return domain.Item{}, f.err
	}
	f.inserted = append(f.inserted, item)
	return item, nil
}

type fakeEvents struct {
	appended []Event
	err      error
}

func (f *fakeEvents) Append(_ context.Context, _ db.Tx, e Event) error {
	if f.err != nil {
		return f.err
	}
	f.appended = append(f.appended, e)
	return nil
}

type fixedClock struct{ t time.Time }

func (c fixedClock) Now() time.Time { return c.t }

type uuidGen struct{}

func (uuidGen) New() uuid.UUID { return uuid.New() }

func testService(repo *fakeRepo, ev *fakeEvents) *Service {
	return NewService(Options{
		Tx:     fakeTx{},
		Repo:   repo,
		Events: ev,
		Clock:  fixedClock{t: time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)},
		IDs:    uuidGen{},
	})
}

func validInput() domain.RecordInput {
	return domain.RecordInput{
		StudentID:  uuid.New(),
		SkillID:    uuid.New(),
		Kind:       domain.KindMentorReview,
		Level:      2,
		Content:    []byte("review-1"),
		ReviewerID: ptr(uuid.New()),
	}
}

func ptr[T any](v T) *T { return &v }

func TestRecordStoresItemAndEmitsEvent(t *testing.T) {
	repo, ev := &fakeRepo{}, &fakeEvents{}
	svc := testService(repo, ev)

	item, err := svc.Record(context.Background(), nil, validInput(), nil)
	require.NoError(t, err)
	require.Len(t, repo.inserted, 1)
	require.Equal(t, repo.inserted[0].ID, item.ID)
	require.Equal(t, domain.Level(2), item.Level)
	require.Len(t, item.ContentHash, 32, "SHA-256 digest")

	require.Len(t, ev.appended, 1)
	require.Equal(t, "evidence.added", ev.appended[0].Type)
	require.Equal(t, "evidence_item", ev.appended[0].Aggregate)
	require.Equal(t, item.ID, ev.appended[0].AggregateID)
}

func TestRecordScoresOverrideLevel(t *testing.T) {
	repo, ev := &fakeRepo{}, &fakeEvents{}
	svc := testService(repo, ev)

	in := validInput()
	in.Level = 1 // would be wrong; the rubric says otherwise
	_, err := svc.Record(context.Background(), nil, in, []domain.Score{
		{Score: 3, Weight: 1}, {Score: 3, Weight: 1},
	})
	require.NoError(t, err)
	require.Equal(t, domain.LevelMax, repo.inserted[0].Level)
}

func TestRecordRejectsInvalidInput(t *testing.T) {
	repo, ev := &fakeRepo{}, &fakeEvents{}
	svc := testService(repo, ev)

	in := validInput()
	in.Kind = "self_declared"
	_, err := svc.Record(context.Background(), nil, in, nil)
	require.ErrorIs(t, err, domain.ErrKindInvalid)

	in = validInput()
	in.Level = 5
	_, err = svc.Record(context.Background(), nil, in, nil)
	require.ErrorIs(t, err, domain.ErrLevelInvalid)

	in = validInput()
	in.Content = nil
	_, err = svc.Record(context.Background(), nil, in, nil)
	require.ErrorIs(t, err, domain.ErrContentFailed)

	require.Empty(t, repo.inserted)
	require.Empty(t, ev.appended)
}
