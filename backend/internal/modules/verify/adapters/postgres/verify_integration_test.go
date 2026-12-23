//go:build integration

package postgres

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/verify/app"
	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type fakeClock struct{ now time.Time }

func (c fakeClock) Now() time.Time { return c.now }

type fakeIDs struct {
	mu sync.Mutex
	n  int
}

func (f *fakeIDs) New() uuid.UUID {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.n++
	return uuid.MustParse(fmt.Sprintf("01930000-0000-7000-8000-%012d", f.n))
}

type fakeEvents struct {
	mu    sync.Mutex
	types []string
}

func (f *fakeEvents) Append(_ context.Context, _ db.Tx, e app.Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.types = append(f.types, e.Type)
	return nil
}

func (f *fakeEvents) count(kind string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, t := range f.types {
		if t == kind {
			n++
		}
	}
	return n
}

type fakeMission struct {
	mu        sync.Mutex
	awaiting  []app.SubmissionInfo
	markCalls int
}

type fakePeerDirectory struct {
	ids []uuid.UUID
}

func (f *fakePeerDirectory) EligiblePeers(context.Context, db.Tx, []uuid.UUID, int) ([]uuid.UUID, error) {
	return append([]uuid.UUID(nil), f.ids...), nil
}

func (f *fakeMission) TeamMembers(context.Context, db.Tx, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (f *fakeMission) PreviousSubmissionIDs(context.Context, db.Tx, uuid.UUID, uuid.UUID, uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (f *fakeMission) AwaitingReview(context.Context, db.Tx, int) ([]app.SubmissionInfo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]app.SubmissionInfo(nil), f.awaiting...), nil
}

func (f *fakeMission) MarkInReview(context.Context, db.Tx, uuid.UUID) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.markCalls++
	return true, nil
}

func (f *fakeMission) ResetToSubmitted(context.Context, db.Tx, uuid.UUID) (bool, error) {
	return true, nil
}

func newVerifyTest(t *testing.T) (*Store, db.TxRunner, *app.Service, *fakeEvents, *fakeMission, time.Time) {
	t.Helper()
	return newVerifyTestWithPeers(t, nil)
}

func newVerifyTestWithPeers(t *testing.T, peers app.PeerDirectory) (*Store, db.TxRunner, *app.Service, *fakeEvents, *fakeMission, time.Time) {
	t.Helper()
	pool := testkit.NewPostgres(t)
	store := NewStore(pool)
	runner := db.NewRunner(pool)
	events := &fakeEvents{}
	mission := &fakeMission{}
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	svc := app.New(app.Deps{
		Tx:      runner,
		Store:   store,
		Events:  events,
		Mission: mission,
		Peers:   peers,
		Clock:   fakeClock{now: now},
		IDs:     &fakeIDs{},
	})
	return store, runner, svc, events, mission, now
}

func TestClaimCapacityNeverExceedsMax(t *testing.T) {
	store, runner, svc, _, _, now := newVerifyTest(t)
	ctx := context.Background()
	reviewer := uuid.New()
	_, err := svc.UpdateReviewerSettings(ctx, reviewer, 3, nil)
	require.NoError(t, err)

	week := domain.WeekStart(now)
	const parallel = 20
	var wg sync.WaitGroup
	var mu sync.Mutex
	claimed := 0
	for i := 0; i < parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				ok, err := store.ClaimCapacity(ctx, tx, reviewer, week)
				if err != nil {
					return err
				}
				if ok {
					mu.Lock()
					claimed++
					mu.Unlock()
				}
				return nil
			})
			require.NoError(t, err)
		}()
	}
	wg.Wait()
	require.Equal(t, 3, claimed)

	var assigned int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT assigned FROM verify.reviewer_capacity WHERE reviewer_id = $1 AND week_start = $2`,
		reviewer, week).Scan(&assigned))
	require.Equal(t, 3, assigned)
}

func TestAssignSubmissionNoDoubleAssignment(t *testing.T) {
	store, runner, svc, events, _, _ := newVerifyTest(t)
	ctx := context.Background()
	reviewer := uuid.New()
	_, err := svc.UpdateReviewerSettings(ctx, reviewer, 5, nil)
	require.NoError(t, err)

	sub := app.SubmissionInfo{ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New()}
	const parallel = 10
	var wg sync.WaitGroup
	for i := 0; i < parallel; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				return svc.AssignSubmission(ctx, tx, sub)
			})
			require.NoError(t, err)
		}()
	}
	wg.Wait()

	var count int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.assignments WHERE submission_id = $1`, sub.ID).Scan(&count))
	require.Equal(t, 1, count)
	var assigned int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT assigned FROM verify.reviewer_capacity WHERE reviewer_id = $1 AND week_start = $2`,
		reviewer, domain.WeekStart(time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC))).Scan(&assigned))
	require.Equal(t, 1, assigned)
	require.Equal(t, 1, events.count("review.assigned"))
	require.Equal(t, 0, events.count("review.unassigned"))
}

func TestAssignSubmissionNeverExceedsCapacity(t *testing.T) {
	store, runner, svc, events, _, now := newVerifyTest(t)
	ctx := context.Background()
	reviewer := uuid.New()
	_, err := svc.UpdateReviewerSettings(ctx, reviewer, 2, nil)
	require.NoError(t, err)

	const submissions = 20
	var wg sync.WaitGroup
	for i := 0; i < submissions; i++ {
		wg.Add(1)
		sub := app.SubmissionInfo{ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New()}
		go func() {
			defer wg.Done()
			err := runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				return svc.AssignSubmission(ctx, tx, sub)
			})
			require.NoError(t, err)
		}()
	}
	wg.Wait()

	var assignments, assigned int
	require.NoError(t, store.pool.QueryRow(ctx, `SELECT COUNT(*) FROM verify.assignments`).Scan(&assignments))
	require.Equal(t, 2, assignments)
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT assigned FROM verify.reviewer_capacity WHERE reviewer_id = $1 AND week_start = $2`,
		reviewer, domain.WeekStart(now)).Scan(&assigned))
	require.Equal(t, 2, assigned)
	require.Equal(t, 2, events.count("review.assigned"))
	require.Equal(t, submissions-2, events.count("review.unassigned"))
}

func TestRolloverCapacityCreatesRowsForActiveReviewers(t *testing.T) {
	store, _, svc, _, _, now := newVerifyTest(t)
	ctx := context.Background()
	active, inactive := uuid.New(), uuid.New()
	_, err := store.pool.Exec(ctx,
		`INSERT INTO verify.reviewers (user_id, weekly_cap, active) VALUES ($1, 4, true), ($2, 6, false)`,
		active, inactive)
	require.NoError(t, err)

	n, err := svc.RolloverCapacity(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(1), n)

	var max int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT max_reviews FROM verify.reviewer_capacity WHERE reviewer_id = $1 AND week_start = $2`,
		active, domain.WeekStart(now)).Scan(&max))
	require.Equal(t, 4, max)

	var inactiveRows int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.reviewer_capacity WHERE reviewer_id = $1`, inactive).Scan(&inactiveRows))
	require.Equal(t, 0, inactiveRows)

	// A second rollover is idempotent.
	n, err = svc.RolloverCapacity(ctx)
	require.NoError(t, err)
	require.Equal(t, int64(0), n)
}

func TestSweepExpiresAndReassigns(t *testing.T) {
	store, _, svc, _, mission, now := newVerifyTest(t)
	ctx := context.Background()
	first, second := uuid.New(), uuid.New()
	_, err := svc.UpdateReviewerSettings(ctx, first, 1, nil)
	require.NoError(t, err)
	_, err = svc.UpdateReviewerSettings(ctx, second, 1, nil)
	require.NoError(t, err)
	// Make the first reviewer sort before the second for the initial assignment.
	if first.String() > second.String() {
		first, second = second, first
	}

	sub := app.SubmissionInfo{ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New()}
	_, err = svc.Sweep(ctx) // no awaiting yet
	require.NoError(t, err)
	mission.mu.Lock()
	mission.awaiting = []app.SubmissionInfo{sub}
	mission.mu.Unlock()
	n, err := svc.Sweep(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	var reviewer uuid.UUID
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT reviewer_id FROM verify.assignments WHERE submission_id = $1 AND state = 'assigned'`, sub.ID).Scan(&reviewer))
	require.Equal(t, first, reviewer)

	// Make the assignment overdue and sweep again: capacity is released and
	// the second reviewer (never assigned) takes the new assignment.
	_, err = store.pool.Exec(ctx,
		`UPDATE verify.assignments SET due_at = $2 WHERE submission_id = $1 AND state = 'assigned'`,
		sub.ID, now.Add(-time.Hour))
	require.NoError(t, err)
	n, err = svc.Sweep(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	var activeReviewer uuid.UUID
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT reviewer_id FROM verify.assignments WHERE submission_id = $1 AND state = 'assigned'`, sub.ID).Scan(&activeReviewer))
	require.Equal(t, second, activeReviewer)
	var expired int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.assignments WHERE submission_id = $1 AND state = 'expired'`, sub.ID).Scan(&expired))
	require.Equal(t, 1, expired)
	var assigned int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT assigned FROM verify.reviewer_capacity WHERE reviewer_id = $1 AND week_start = $2`,
		first, domain.WeekStart(now)).Scan(&assigned))
	require.Equal(t, 0, assigned)
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT assigned FROM verify.reviewer_capacity WHERE reviewer_id = $1 AND week_start = $2`,
		second, domain.WeekStart(now)).Scan(&assigned))
	require.Equal(t, 1, assigned)
}

func TestAssignSubmissionPeerFallback(t *testing.T) {
	peer1, peer2 := uuid.New(), uuid.New()
	store, runner, svc, events, mission, now := newVerifyTestWithPeers(t, &fakePeerDirectory{ids: []uuid.UUID{peer1, peer2}})
	ctx := context.Background()
	sub := app.SubmissionInfo{ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New(), SkillIDs: []uuid.UUID{uuid.New()}}

	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return svc.AssignSubmission(ctx, tx, sub)
	}))

	var count int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.assignments WHERE submission_id = $1 AND state = 'assigned' AND reviewer_kind = 'peer'`, sub.ID).Scan(&count))
	require.Equal(t, 2, count)
	var peerRows int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.reviewers WHERE user_id = ANY($1::uuid[]) AND kind = 'peer' AND active = true`,
		[]uuid.UUID{peer1, peer2}).Scan(&peerRows))
	require.Equal(t, 2, peerRows)
	require.Equal(t, 2, events.count("review.assigned"))
	require.Equal(t, 1, mission.markCalls, "the submission moves to in_review once for the pair")

	// A replay sees two active peers and adds nothing.
	require.NoError(t, runner.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		return svc.AssignSubmission(ctx, tx, sub)
	}))
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM verify.assignments WHERE submission_id = $1`, sub.ID).Scan(&count))
	require.Equal(t, 2, count)
	require.Equal(t, 2, events.count("review.assigned"))

	week := domain.WeekStart(now)
	for _, peer := range []uuid.UUID{peer1, peer2} {
		var assigned int
		require.NoError(t, store.pool.QueryRow(ctx,
			`SELECT assigned FROM verify.reviewer_capacity WHERE reviewer_id = $1 AND week_start = $2`,
			peer, week).Scan(&assigned))
		require.Equal(t, 1, assigned)
	}
}
