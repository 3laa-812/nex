//go:build integration

package postgres

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	notifyapp "github.com/3laa-812/nex/backend/internal/modules/notify/app"
	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type fakeLearning struct {
	statusCalls int
	noteCalls   int
	lastStatus  string
}

func (f *fakeLearning) ApplyTopicStatus(_ context.Context, _, _, _ uuid.UUID, status string, _ int) error {
	f.statusCalls++
	f.lastStatus = status
	return nil
}

func (f *fakeLearning) AppendTopicNote(_ context.Context, _, _, _, _ uuid.UUID, _ string) error {
	f.noteCalls++
	return nil
}

type fakeMission struct{ calls int }

func (f *fakeMission) AppendProcessLog(_ context.Context, _, _, _ uuid.UUID, _, _ string) error {
	f.calls++
	return nil
}

type fakeSim struct{ calls int }

func (f *fakeSim) SubmitSimulationStep(_ context.Context, _ uuid.UUID, _ uuid.UUID, _, _ string) error {
	f.calls++
	return nil
}

func newNotifyEnv(t *testing.T, now time.Time, learning notifyapp.LearningPort, mission notifyapp.MissionPort, sim notifyapp.SimPort) (*Store, *db.Runner, *notifyapp.Service, context.Context) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	store := New(pool)
	runner := db.NewRunner(pool)
	nowVar := now
	if nowVar.IsZero() {
		nowVar = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	}
	svc := notifyapp.New(notifyapp.Deps{
		Tx:       runner,
		Store:    store,
		Learning: learning,
		Mission:  mission,
		Sim:      sim,
		Clock:    func() time.Time { return nowVar },
		IDs:      uuid.New,
		Config:   notifyapp.Config{Retention: 30 * 24 * time.Hour, PushDelay: 10 * time.Second, AppURL: "http://localhost:3000"},
	})
	// expose nowVar mutation through closure not possible; return fixed. Tests needing
	// clock advance should construct their own service.
	return store, runner, svc, context.Background()
}

func newNotifyEnvClock(t *testing.T, nowPtr *time.Time, learning notifyapp.LearningPort, mission notifyapp.MissionPort, sim notifyapp.SimPort) (*Store, *db.Runner, *notifyapp.Service, context.Context) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	store := New(pool)
	runner := db.NewRunner(pool)
	if nowPtr == nil {
		v := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
		nowPtr = &v
	}
	svc := notifyapp.New(notifyapp.Deps{
		Tx:       runner,
		Store:    store,
		Learning: learning,
		Mission:  mission,
		Sim:      sim,
		Clock:    func() time.Time { return *nowPtr },
		IDs:      uuid.New,
		Config:   notifyapp.Config{Retention: 30 * 24 * time.Hour, PushDelay: 10 * time.Second, AppURL: "http://localhost:3000"},
	})
	return store, runner, svc, context.Background()
}

func TestNotifyInboxIngestAndRead(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	_, runner, svc, ctx := newNotifyEnv(t, now, nil, nil, nil)

	userID := uuid.New()
	mentorID := uuid.New()
	bookingID := uuid.New()

	data := map[string]any{"bookingId": bookingID, "studentId": userID, "mentorId": mentorID}
	raw, err := json.Marshal(data)
	require.NoError(t, err)

	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return svc.IngestEvent(ctx, tx, domain.TypeBookingConfirmed, raw, now)
	}))

	// unread count
	n, err := svc.UnreadCount(ctx, userID)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	// mentor also gets one
	nm, err := svc.UnreadCount(ctx, mentorID)
	require.NoError(t, err)
	require.Equal(t, 1, nm)

	// list
	page, err := svc.ListNotifications(ctx, userID, "", 20)
	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	require.Equal(t, domain.TypeBookingConfirmed, page.Items[0].Type)
	require.Nil(t, page.Items[0].ReadAt)

	// sync log
	sp, err := svc.SyncSince(ctx, userID, 0, 20)
	require.NoError(t, err)
	require.Len(t, sp.Changes, 1)
	require.Equal(t, "notification", sp.Changes[0].Entity)

	cur, err := svc.SyncCursor(ctx, userID)
	require.NoError(t, err)
	require.Equal(t, sp.Cursor, cur)
	require.Greater(t, cur, int64(0))

	// mark read
	updated, err := svc.MarkNotificationsRead(ctx, userID, page.Items[0].Seq)
	require.NoError(t, err)
	require.Equal(t, int64(1), updated)
	n, _ = svc.UnreadCount(ctx, userID)
	require.Equal(t, 0, n)

	// dedupe: re-ingest same event does not add
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return svc.IngestEvent(ctx, tx, domain.TypeBookingConfirmed, raw, now)
	}))
	page2, _ := svc.ListNotifications(ctx, userID, "", 20)
	require.Len(t, page2.Items, 1)
}

func TestNotifySyncExpired(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	nowPtr := now
	_, runner, svc, ctx := newNotifyEnvClock(t, &nowPtr, nil, nil, nil)

	userID := uuid.New()
	mid := uuid.New()
	bid := uuid.New()
	data := map[string]any{"bookingId": bid, "studentId": userID, "mentorId": mid}
	raw, _ := json.Marshal(data)

	// two notifications at now
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return svc.IngestEvent(ctx, tx, domain.TypeBookingConfirmed, raw, now)
	}))
	// second with different booking id to avoid dedupe
	bid2 := uuid.New()
	data2 := map[string]any{"bookingId": bid2, "studentId": userID, "mentorId": mid}
	raw2, _ := json.Marshal(data2)
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return svc.IngestEvent(ctx, tx, domain.TypeBookingConfirmed, raw2, now)
	}))

	// cursor at first change: list to get seqs
	sp, err := svc.SyncSince(ctx, userID, 0, 10)
	require.NoError(t, err)
	require.Len(t, sp.Changes, 2)
	firstSeq := sp.Changes[0].Seq

	// advance clock 31 days
	nowPtr = now.Add(31 * 24 * time.Hour)

	// expired
	_, err = svc.SyncSince(ctx, userID, firstSeq, 10)
	require.Error(t, err)
	var ae *interface{ Error() string }
	_ = ae
	// check apperr code via errors.As not needed; ensure ErrSyncExpired translated
	require.Contains(t, err.Error(), "sync_expired")
}

func TestNotifySyncPagination(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	_, runner, svc, ctx := newNotifyEnv(t, now, nil, nil, nil)

	userID := uuid.New()
	mid := uuid.New()
	for i := 0; i < 5; i++ {
		bid := uuid.New()
		data := map[string]any{"bookingId": bid, "studentId": userID, "mentorId": mid}
		raw, _ := json.Marshal(data)
		require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			return svc.IngestEvent(ctx, tx, domain.TypeBookingConfirmed, raw, now)
		}))
	}

	page1, err := svc.SyncSince(ctx, userID, 0, 2)
	require.NoError(t, err)
	require.Len(t, page1.Changes, 2)
	require.True(t, page1.HasMore)

	page2, err := svc.SyncSince(ctx, userID, page1.Cursor, 2)
	require.NoError(t, err)
	require.Len(t, page2.Changes, 2)
	require.True(t, page2.HasMore)

	page3, err := svc.SyncSince(ctx, userID, page2.Cursor, 2)
	require.NoError(t, err)
	require.Len(t, page3.Changes, 1)
	require.False(t, page3.HasMore)
}

func TestNotifyApplyMutations(t *testing.T) {
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	fl := &fakeLearning{}
	fm := &fakeMission{}
	fs := &fakeSim{}
	_, runner, svc, ctx := newNotifyEnv(t, now, fl, fm, fs)

	userID := uuid.New()
	roadmapID := uuid.New()
	topicID := uuid.New()
	submissionID := uuid.New()
	runID := uuid.New()
	mutationID := uuid.New()

	// topic_status
	res, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{MutationID: mutationID, Kind: "topic_status", RoadmapID: roadmapID, TopicID: topicID, Status: "done", BaseVersion: 0},
	})
	require.NoError(t, err)
	require.Len(t, res, 1)
	require.Equal(t, "applied", res[0].Status)
	require.Equal(t, 1, fl.statusCalls)

	// duplicate replay
	res2, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{MutationID: mutationID, Kind: "topic_status", RoadmapID: roadmapID, TopicID: topicID, Status: "done", BaseVersion: 0},
	})
	require.NoError(t, err)
	require.Equal(t, "duplicate", res2[0].Status)
	require.Equal(t, 1, fl.statusCalls)

	// topic_note with note field only
	noteMut := uuid.New()
	res3, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{MutationID: noteMut, Kind: "topic_note", TopicID: topicID, Note: "hi"},
	})
	require.NoError(t, err)
	require.Equal(t, "applied", res3[0].Status)
	require.Equal(t, 1, fl.noteCalls)

	// process_log
	plMut := uuid.New()
	res4, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{MutationID: plMut, Kind: "process_log", SubmissionID: submissionID, Body: "log", EntryKind: "note"},
	})
	require.NoError(t, err)
	require.Equal(t, "applied", res4[0].Status)
	require.Equal(t, 1, fm.calls)

	// simulation_step
	ssMut := uuid.New()
	res5, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{MutationID: ssMut, Kind: "simulation_step", RunID: runID, StepKey: "s1", OptionID: "o1"},
	})
	require.NoError(t, err)
	require.Equal(t, "applied", res5[0].Status)
	require.Equal(t, 1, fs.calls)

	// invalid mutation
	res6, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{MutationID: uuid.New(), Kind: "topic_status", RoadmapID: roadmapID}, // missing topic/status
	})
	require.NoError(t, err)
	require.Equal(t, "failed", res6[0].Status)

	// unknown kind
	res7, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{MutationID: uuid.New(), Kind: "bogus"},
	})
	require.NoError(t, err)
	require.Equal(t, "failed", res7[0].Status)

	// missing mutation id
	res8, err := svc.ApplyMutations(ctx, userID, []notifyapp.Mutation{
		{Kind: "process_log", SubmissionID: submissionID, Body: "x"},
	})
	require.NoError(t, err)
	require.Equal(t, "failed", res8[0].Status)

	// too many
	big := make([]notifyapp.Mutation, 201)
	for i := range big {
		big[i] = notifyapp.Mutation{MutationID: uuid.New(), Kind: "process_log", SubmissionID: submissionID, Body: "x"}
	}
	_, err = svc.ApplyMutations(ctx, userID, big)
	require.Error(t, err)

	// not configured port returns failed (release claim) - test with nil learning
	_, runner2, svc2, ctx2 := newNotifyEnv(t, now, nil, nil, nil)
	mid := uuid.New()
	r, err := svc2.ApplyMutations(ctx2, userID, []notifyapp.Mutation{
		{MutationID: mid, Kind: "topic_status", RoadmapID: roadmapID, TopicID: topicID, Status: "done"},
	})
	require.NoError(t, err)
	require.Equal(t, "failed", r[0].Status)
	// claim released: replay should not be duplicate
	r2, err := svc2.ApplyMutations(ctx2, userID, []notifyapp.Mutation{
		{MutationID: mid, Kind: "topic_status", RoadmapID: roadmapID, TopicID: topicID, Status: "done"},
	})
	require.NoError(t, err)
	require.Equal(t, "failed", r2[0].Status)
	_ = runner
	_ = runner2
}

func TestNotifyMutationIdempotentAcrossClaim(t *testing.T) {
	// store-level claim check
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	pool := testkit.NewPostgres(t)
	store := New(pool)
	runner := db.NewRunner(pool)
	ctx := context.Background()
	userID := uuid.New()
	mid := uuid.New()

	var claimed bool
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := store.ClaimMutation(ctx, tx, userID, mid, "topic_status", now)
		if err != nil {
			return err
		}
		claimed = ok
		return nil
	}))
	require.True(t, claimed)

	var claimed2 bool
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := store.ClaimMutation(ctx, tx, userID, mid, "topic_status", now)
		if err != nil {
			return err
		}
		claimed2 = ok
		return nil
	}))
	require.False(t, claimed2)

	// release then re-claim
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return store.ReleaseMutation(ctx, tx, userID, mid)
	}))
	var claimed3 bool
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := store.ClaimMutation(ctx, tx, userID, mid, "topic_status", now)
		if err != nil {
			return err
		}
		claimed3 = ok
		return nil
	}))
	require.True(t, claimed3)
}
