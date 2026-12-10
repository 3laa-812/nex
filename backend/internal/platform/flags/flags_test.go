package flags_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/flags"
)

func TestBucketIsStableAndSalted(t *testing.T) {
	a := flags.Bucket("missions.team_sprints", "018f-user")
	require.Equal(t, a, flags.Bucket("missions.team_sprints", "018f-user"))
	require.NotEqual(t, a, flags.Bucket("onboarding.simulation_first", "018f-user"),
		"each flag salts its own cohort")
	require.NotEqual(t, a, flags.Bucket("missions.team_sprints", "018f-other"))

	for _, id := range []string{"", "a", "user-1", "0190-7f00-8000-8000-000000000000"} {
		b := flags.Bucket("any.flag", id)
		require.GreaterOrEqual(t, b, 0)
		require.Less(t, b, flags.BucketCount)
	}
}

func TestEvaluateDisabledAndUnknown(t *testing.T) {
	now := time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC)
	off := flags.Flag{Key: "k", Kind: flags.KindRelease, Enabled: false, RolloutBPS: 10000}
	require.False(t, off.Evaluate(flags.Subject{UserID: "u"}, now, true),
		"a disabled flag is always off, even when the caller's default is on")
}

func TestDenyBeatsAllow(t *testing.T) {
	now := time.Now()
	f := flags.Flag{
		Key: "experiment.x", Kind: flags.KindExperiment, Enabled: true, RolloutBPS: 10000,
		Rules: []flags.Rule{
			{Allow: true, Users: []string{"u-1"}},
			{Allow: false, Users: []string{"u-1"}},
		},
	}
	require.False(t, f.Evaluate(flags.Subject{UserID: "u-1"}, now, false),
		"the deny rule wins even when it comes after the allow rule")

	allowed := flags.Flag{
		Key: "experiment.x", Kind: flags.KindExperiment, Enabled: true, RolloutBPS: 0,
		Rules: []flags.Rule{{Allow: true, Users: []string{"u-2"}}},
	}
	require.True(t, allowed.Evaluate(flags.Subject{UserID: "u-2"}, now, false))
	require.False(t, allowed.Evaluate(flags.Subject{UserID: "u-3"}, now, false))
}

func TestRulesMatchAttributes(t *testing.T) {
	now := time.Now()
	f := flags.Flag{
		Key: "k", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 0,
		Rules: []flags.Rule{
			{Allow: true, Roles: []string{"mentor"}, Locales: []string{"ar"}},
			{Allow: true, Orgs: []string{"org-pilot"}},
			{Allow: false, Tracks: []string{"blocked-track"}},
		},
	}
	require.True(t, f.Evaluate(flags.Subject{Roles: []string{"student", "mentor"}, Locale: "ar"}, now, false))
	require.False(t, f.Evaluate(flags.Subject{Roles: []string{"mentor"}, Locale: "en"}, now, false),
		"every present set must match")
	require.True(t, f.Evaluate(flags.Subject{OrgID: "org-pilot"}, now, false))
	require.False(t, f.Evaluate(flags.Subject{OrgID: "org-other"}, now, false))
	require.False(t, f.Evaluate(flags.Subject{Track: "blocked-track", Roles: []string{"mentor"}, Locale: "ar"}, now, false))
	require.False(t, flags.Flag{
		Key: "k", Kind: flags.KindRelease, Enabled: true,
		Rules: []flags.Rule{{Allow: true}},
	}.Evaluate(flags.Subject{UserID: "u"}, now, false), "an empty rule matches nobody")
}

func TestExpiryUsesInclusiveDate(t *testing.T) {
	expires := time.Date(2027, 3, 31, 0, 0, 0, 0, time.UTC)
	f := flags.Flag{Key: "k", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 10000, ExpiresAt: &expires}

	require.True(t, f.Evaluate(flags.Subject{UserID: "u"}, time.Date(2027, 3, 31, 23, 59, 0, 0, time.UTC), false),
		"the flag still runs on its expiry day")
	require.False(t, f.Evaluate(flags.Subject{UserID: "u"}, time.Date(2027, 4, 1, 0, 0, 1, 0, time.UTC), false))
	require.True(t, f.Evaluate(flags.Subject{UserID: "u"}, time.Date(2027, 4, 1, 0, 0, 1, 0, time.UTC), true),
		"an expired flag returns the caller's safe default")
}

func TestRolloutIsMonotonic(t *testing.T) {
	now := time.Now()
	stages := []int{0, 1, 100, 500, 2500, 5000, 7500, 9900, 10000}
	var prev map[string]bool
	for _, bps := range stages {
		f := flags.Flag{Key: "release.x", Kind: flags.KindRelease, Enabled: true, RolloutBPS: bps}
		on := make(map[string]bool)
		for i := range 2000 {
			id := fmt.Sprintf("user-%d", i)
			if f.Evaluate(flags.Subject{UserID: id}, now, false) {
				on[id] = true
			}
		}
		for id := range prev {
			require.True(t, on[id], "subject %s lost access when the rollout rose to %d bps", id, bps)
		}
		prev = on
		if bps == 0 {
			require.Empty(t, on)
		}
		if bps == 10000 {
			require.Len(t, on, 2000)
		}
	}

	f := flags.Flag{Key: "release.x", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 5000}
	on := 0
	const users = 20000
	for i := range users {
		if f.Evaluate(flags.Subject{UserID: fmt.Sprintf("u-%d", i)}, now, false) {
			on++
		}
	}
	share := float64(on) / users
	require.Greater(t, share, 0.47)
	require.Less(t, share, 0.53)
}

func TestValidate(t *testing.T) {
	require.NoError(t, flags.Flag{Key: "k", Kind: flags.KindOps, Owner: "platform"}.Validate())
	require.Error(t, flags.Flag{Key: "k", Kind: "bogus", Owner: "platform"}.Validate())
	require.Error(t, flags.Flag{Key: "k", Kind: flags.KindOps}.Validate(), "owner is required")
	require.Error(t, flags.Flag{Key: "k", Kind: flags.KindOps, Owner: "o", RolloutBPS: 10001}.Validate())
}

func TestParseRules(t *testing.T) {
	rules, err := flags.ParseRules([]byte(`[{"allow":true,"roles":["mentor"]},{"allow":false,"users":["x"]}]`))
	require.NoError(t, err)
	require.Len(t, rules, 2)
	require.True(t, rules[0].Allow)
	require.Equal(t, []string{"mentor"}, rules[0].Roles)

	_, err = flags.ParseRules([]byte(`[{"allow":`))
	require.Error(t, err)
}

type fakeLoader struct {
	mu    sync.Mutex
	rows  []flags.Flag
	err   error
	calls int
}

func (f *fakeLoader) List(context.Context) ([]flags.Flag, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return append([]flags.Flag(nil), f.rows...), nil
}

func (f *fakeLoader) set(rows []flags.Flag, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rows, f.err = rows, err
}

func (f *fakeLoader) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func TestManagerLoadsAndRefreshes(t *testing.T) {
	loader := &fakeLoader{rows: []flags.Flag{
		{Key: "a", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 10000, Owner: "o", Version: 3},
		{Key: "b", Kind: flags.KindOps, Enabled: false, Owner: "o", Version: 1},
	}}
	m := flags.NewManager(loader, time.Hour, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	require.NoError(t, m.Start(ctx))
	require.EqualValues(t, 3, m.Version())

	require.True(t, m.Bool(ctx, "a", flags.Subject{UserID: "u"}, false))
	require.False(t, m.Bool(ctx, "b", flags.Subject{UserID: "u"}, true), "a disabled kill switch is off")
	require.Equal(t, map[string]bool{"a": true, "b": false}, m.Resolve(ctx, flags.Subject{UserID: "u"}))

	loader.set([]flags.Flag{
		{Key: "a", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 10000, Owner: "o", Version: 4},
	}, nil)
	require.NoError(t, m.Refresh(ctx))
	require.EqualValues(t, 4, m.Version())
}

func TestManagerKeepsSnapshotOnError(t *testing.T) {
	loader := &fakeLoader{rows: []flags.Flag{
		{Key: "a", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 10000, Owner: "o", Version: 1},
	}}
	m := flags.NewManager(loader, time.Hour, nil)
	ctx := context.Background()
	require.NoError(t, m.Start(ctx))
	require.True(t, m.Bool(ctx, "a", flags.Subject{UserID: "u"}, false))

	loader.set(nil, errors.New("db is down"))
	require.Error(t, m.Refresh(ctx))
	require.Error(t, m.LastError())
	require.True(t, m.Bool(ctx, "a", flags.Subject{UserID: "u"}, false), "the last good snapshot stays")
	require.EqualValues(t, 1, m.Version())
}

func TestManagerWithoutSnapshotUsesDefault(t *testing.T) {
	loader := &fakeLoader{err: errors.New("db is down")}
	m := flags.NewManager(loader, time.Hour, nil)
	require.NoError(t, m.Start(context.Background()))
	require.False(t, m.Bool(context.Background(), "rooms.video_enabled", flags.Subject{}, false))
	require.True(t, m.Bool(context.Background(), "rooms.video_enabled", flags.Subject{}, true),
		"a kill switch caller passes its safe default")
	require.Empty(t, m.Resolve(context.Background(), flags.Subject{}))
}

func TestManagerInvalidateReloadsSoon(t *testing.T) {
	loader := &fakeLoader{rows: []flags.Flag{
		{Key: "a", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 10000, Owner: "o", Version: 1},
	}}
	m := flags.NewManager(loader, time.Hour, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	require.NoError(t, m.Start(ctx))

	loader.set([]flags.Flag{
		{Key: "a", Kind: flags.KindRelease, Enabled: false, Owner: "o", Version: 2},
	}, nil)
	m.Invalidate()
	require.Eventually(t, func() bool { return m.Version() == 2 }, 2*time.Second, 10*time.Millisecond)
	require.False(t, m.Bool(ctx, "a", flags.Subject{UserID: "u"}, true))
}

func TestManagerPolls(t *testing.T) {
	loader := &fakeLoader{rows: []flags.Flag{
		{Key: "a", Kind: flags.KindRelease, Enabled: true, RolloutBPS: 10000, Owner: "o", Version: 1},
	}}
	m := flags.NewManager(loader, 10*time.Millisecond, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	require.NoError(t, m.Start(ctx))
	require.Eventually(t, func() bool { return loader.count() >= 3 }, 2*time.Second, 5*time.Millisecond)
}
