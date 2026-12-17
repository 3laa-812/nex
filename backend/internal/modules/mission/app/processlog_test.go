package app

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeProcessLog struct {
	entries  []domain.ProcessLogEntry
	inserted domain.ProcessLogEntry
	err      error
}

func (f *fakeProcessLog) FindByClient(_ context.Context, _ db.Tx, submissionID, authorID, clientID uuid.UUID) (domain.ProcessLogEntry, bool, error) {
	for _, e := range f.entries {
		if e.SubmissionID == submissionID && e.AuthorID == authorID && e.ClientID == clientID {
			return e, true, nil
		}
	}
	return domain.ProcessLogEntry{}, false, nil
}

func (f *fakeProcessLog) InsertProcessLog(_ context.Context, _ db.Tx, e domain.ProcessLogEntry) (domain.ProcessLogEntry, error) {
	f.inserted = e
	f.entries = append(f.entries, e)
	return e, f.err
}

func (f *fakeProcessLog) ListProcessLog(_ context.Context, _ db.Tx, _ uuid.UUID, after *time.Time, afterID uuid.UUID, limit int32) ([]domain.ProcessLogEntry, error) {
	rows := f.entries
	if after != nil {
		kept := rows[:0:0]
		for _, e := range f.entries {
			if afterID == uuid.Nil {
				if e.CreatedAt.After(*after) || e.CreatedAt.Equal(*after) {
					kept = append(kept, e)
				}
				continue
			}
			if e.CreatedAt.After(*after) || (e.CreatedAt.Equal(*after) && bytes.Compare(e.ID[:], afterID[:]) > 0) {
				kept = append(kept, e)
			}
		}
		rows = kept
	}
	if len(rows) > int(limit) {
		return rows[:limit], nil
	}
	return rows, nil
}

func processLogDeps(t *testing.T, owner uuid.UUID, state domain.SubmissionState) (*fakeRepo, *fakeSubmissions, *fakeProcessLog) {
	t.Helper()
	repo := &fakeRepo{missions: []domain.Mission{{ID: uuid.New(), Kind: domain.KindIndividual}}}
	subs := &fakeSubmissions{
		enrollment: domain.Enrollment{MissionID: repo.missions[0].ID},
		stored:     domain.Submission{ID: uuid.New(), MissionID: repo.missions[0].ID, SubmittedBy: owner, State: state},
	}
	pl := &fakeProcessLog{}
	return repo, subs, pl
}

func newProcessLogService(repo Repository, subs *fakeSubmissions, pl *fakeProcessLog) *Service {
	return NewService(repo, Options{
		Tx:          fakeTx{},
		Submissions: subs,
		ProcessLog:  pl,
		Clock:       fixedClock{},
		IDs:         uuidGen{},
	})
}

func TestAppendProcessLogStoresAndReplaysByClient(t *testing.T) {
	owner := uuid.New()
	repo, subs, pl := processLogDeps(t, owner, domain.SubmissionSubmitted)
	svc := newProcessLogService(repo, subs, pl)
	clientID := uuid.New()
	in := domain.ProcessLogInput{ClientID: clientID, Kind: domain.ProcessLogNote, Text: "  hit a lock timeout, added a retry  "}

	_, err := svc.AppendProcessLog(context.Background(), subs.stored.ID, owner, in)
	require.NoError(t, err)
	require.Equal(t, pl.inserted.Body.Text, strings.TrimSpace(in.Text), "the entry is stored trimmed")

	// A second append with the same client id is the stored replay, not a
	// second row.
	again, err := svc.AppendProcessLog(context.Background(), subs.stored.ID, owner, in)
	require.NoError(t, err)
	require.Equal(t, pl.inserted.ID, again.ID)
	require.Len(t, pl.entries, 1)
}

func TestAppendProcessLogRejectsForeignAndClosed(t *testing.T) {
	owner, stranger := uuid.New(), uuid.New()
	repo, subs, pl := processLogDeps(t, owner, domain.SubmissionSubmitted)
	svc := newProcessLogService(repo, subs, pl)
	in := domain.ProcessLogInput{ClientID: uuid.New(), Kind: domain.ProcessLogNote, Text: "hello"}

	_, err := svc.AppendProcessLog(context.Background(), subs.stored.ID, stranger, in)
	require.ErrorIs(t, err, domain.ErrSubmissionForbidden)

	subs.stored.State = domain.SubmissionVerified
	_, err = svc.AppendProcessLog(context.Background(), subs.stored.ID, owner, in)
	require.ErrorIs(t, err, domain.ErrProcessLogClosed)

	subs.stored.State = domain.SubmissionSubmitted
	bad := in
	bad.Kind = "guess"
	_, err = svc.AppendProcessLog(context.Background(), subs.stored.ID, owner, bad)
	require.ErrorIs(t, err, domain.ErrProcessLogKindInvalid)
}

func TestListProcessLogPages(t *testing.T) {
	owner := uuid.New()
	repo, subs, pl := processLogDeps(t, owner, domain.SubmissionSubmitted)
	svc := newProcessLogService(repo, subs, pl)
	base := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	for i := range 3 {
		pl.entries = append(pl.entries, domain.ProcessLogEntry{
			ID: uuid.New(), AuthorID: owner, CreatedAt: base.Add(time.Duration(i) * time.Minute),
		})
	}

	page, err := svc.ListProcessLog(context.Background(), subs.stored.ID, owner, false, "", 2)
	require.NoError(t, err)
	require.Len(t, page.Items, 2)
	require.NotNil(t, page.NextCursor)

	page2, err := svc.ListProcessLog(context.Background(), subs.stored.ID, owner, false, *page.NextCursor, 2)
	require.NoError(t, err)
	require.Len(t, page2.Items, 1)
	require.Nil(t, page2.NextCursor)

	_, err = svc.ListProcessLog(context.Background(), subs.stored.ID, uuid.New(), false, "", 20)
	require.ErrorIs(t, err, domain.ErrSubmissionForbidden)
}
