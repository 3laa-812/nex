//go:build integration

package flags_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	platformdb "github.com/3laa-812/nex/backend/internal/platform/db/gen"
	"github.com/3laa-812/nex/backend/internal/platform/flags"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestFlagsAgainstPostgres(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	q := platformdb.New(pool)

	rules, err := json.Marshal([]flags.Rule{{Allow: true, Users: []string{"vip-user"}}})
	require.NoError(t, err)
	require.NoError(t, q.UpsertFlag(ctx, platformdb.UpsertFlagParams{
		Key:        "missions.team_sprints",
		Kind:       flags.KindRelease,
		Enabled:    true,
		RolloutBps: 2000,
		Rules:      rules,
		Owner:      "learning-team",
	}))
	require.NoError(t, q.UpsertFlag(ctx, platformdb.UpsertFlagParams{
		Key:     "rooms.video_enabled",
		Kind:    flags.KindOps,
		Enabled: false,
		Owner:   "platform",
	}))

	m := flags.NewManager(flags.NewPostgres(pool), time.Hour, nil)
	require.NoError(t, m.Start(ctx))
	require.EqualValues(t, 1, m.Version(), "both rows start at version 1")

	require.True(t, m.Bool(ctx, "missions.team_sprints", flags.Subject{UserID: "vip-user"}, false),
		"the allow rule applies before the percentage")
	require.False(t, m.Bool(ctx, "rooms.video_enabled", flags.Subject{}, true))

	// Rollout of 100% turns the flag on for everybody, with the same version.
	require.NoError(t, q.UpsertFlag(ctx, platformdb.UpsertFlagParams{
		Key:        "missions.team_sprints",
		Kind:       flags.KindRelease,
		Enabled:    true,
		RolloutBps: flags.BucketCount,
		Rules:      rules,
		Owner:      "learning-team",
	}))
	require.NoError(t, m.Refresh(ctx))
	require.EqualValues(t, 2, m.Version(), "an update bumps the row version")
	require.True(t, m.Bool(ctx, "missions.team_sprints", flags.Subject{UserID: "anyone"}, false))

	resolved := m.Resolve(ctx, flags.Subject{UserID: "anyone"})
	require.Equal(t, map[string]bool{
		"missions.team_sprints": true,
		"rooms.video_enabled":   false,
	}, resolved)
}

func TestFlagsLoaderRejectsBadRows(t *testing.T) {
	pool := testkit.NewPostgres(t)
	ctx := context.Background()
	q := platformdb.New(pool)
	require.NoError(t, q.UpsertFlag(ctx, platformdb.UpsertFlagParams{
		Key:     "broken.rules",
		Kind:    flags.KindRelease,
		Enabled: true,
		Rules:   json.RawMessage(`{"not":"an array"}`),
		Owner:   "o",
	}))

	_, err := flags.NewPostgres(pool).List(ctx)
	require.Error(t, err, "a malformed rules column fails the load instead of applying silently")
}
