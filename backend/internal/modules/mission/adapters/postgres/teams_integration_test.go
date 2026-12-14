//go:build integration

package postgres

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
)

func insertTeamMission(t *testing.T, ctx context.Context, store *Store, id uuid.UUID, teamMax int) {
	t.Helper()
	_, err := store.pool.Exec(ctx, `
		INSERT INTO mission.missions
			(id, slug, title, brief, kind, team_min, team_max, difficulty,
			 est_hours, skill_ids, rubric_id, deliverables, status)
		VALUES ($1, $2, '{"ar":"عنوان","en":"Title"}', '{"ar":"نبذة","en":"Brief"}',
			'team', 2, $3, 1, 4, ARRAY[]::uuid[], $4,
			'[]', 'published')`,
		id, "team-"+id.String(), teamMax, uuid.New())
	require.NoError(t, err)
}

func TestStoreCreateTeamEnrollsCreator(t *testing.T) {
	store, ctx := newStore(t)
	missionID := uuid.MustParse("01930000-0000-7000-8000-000000000501")
	creator := uuid.New()
	insertTeamMission(t, ctx, store, missionID, 3)

	team, err := store.CreateTeam(ctx, missionID, creator, "Team A")
	require.NoError(t, err)
	require.Equal(t, 1, team.MemberCount)
	require.Equal(t, 3, team.MaxMembers)

	var teamID *uuid.UUID
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT team_id FROM mission.enrollments WHERE mission_id = $1 AND student_id = $2`,
		missionID, creator).Scan(&teamID))
	require.NotNil(t, teamID)
	require.Equal(t, team.ID, *teamID)
}

func TestStoreTeamLastSeatRace(t *testing.T) {
	store, ctx := newStore(t)
	missionID := uuid.MustParse("01930000-0000-7000-8000-000000000502")
	creator := uuid.New()
	insertTeamMission(t, ctx, store, missionID, 2)
	team, err := store.CreateTeam(ctx, missionID, creator, "Team B")
	require.NoError(t, err)

	const joiners = 10
	var wg sync.WaitGroup
	var mu sync.Mutex
	success, full := 0, 0
	for i := 0; i < joiners; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := store.JoinTeam(ctx, team.ID, uuid.New())
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				success++
			case errors.Is(err, domain.ErrTeamFull):
				full++
			default:
				t.Errorf("join: %v", err)
			}
		}()
	}
	wg.Wait()
	require.Equal(t, 1, success)
	require.Equal(t, joiners-1, full)

	var count int
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT member_count FROM mission.teams WHERE id = $1`, team.ID).Scan(&count))
	require.Equal(t, 2, count)
}

func TestStoreLeaveTeamFreesSeat(t *testing.T) {
	store, ctx := newStore(t)
	missionID := uuid.MustParse("01930000-0000-7000-8000-000000000503")
	creator := uuid.New()
	insertTeamMission(t, ctx, store, missionID, 3)
	team, err := store.CreateTeam(ctx, missionID, creator, "Team C")
	require.NoError(t, err)

	after, err := store.LeaveTeam(ctx, team.ID, creator)
	require.NoError(t, err)
	require.Equal(t, 0, after.MemberCount)

	var teamID *uuid.UUID
	require.NoError(t, store.pool.QueryRow(ctx,
		`SELECT team_id FROM mission.enrollments WHERE mission_id = $1 AND student_id = $2`,
		missionID, creator).Scan(&teamID))
	require.Nil(t, teamID)
}

func TestStoreTeamRosterFreezesAfterSubmission(t *testing.T) {
	store, ctx := newStore(t)
	missionID := uuid.MustParse("01930000-0000-7000-8000-000000000504")
	creator := uuid.New()
	insertTeamMission(t, ctx, store, missionID, 3)
	team, err := store.CreateTeam(ctx, missionID, creator, "Team D")
	require.NoError(t, err)

	_, err = store.pool.Exec(ctx, `
		INSERT INTO mission.submissions (id, mission_id, team_id, submitted_by, state)
		VALUES ($1, $2, $3, $4, 'submitted')`,
		uuid.New(), missionID, team.ID, creator)
	require.NoError(t, err)

	_, err = store.LeaveTeam(ctx, team.ID, creator)
	require.ErrorIs(t, err, domain.ErrRosterFrozen)
	_, err = store.JoinTeam(ctx, team.ID, uuid.New())
	require.ErrorIs(t, err, domain.ErrRosterFrozen)
}
