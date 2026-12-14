package postgres

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	missiondb "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
)

// CreateTeam creates a team for a published team mission and enrolls the creator.
func (s *Store) CreateTeam(ctx context.Context, missionID, creatorID uuid.UUID, name string) (domain.Team, error) {
	mission, err := s.q.GetPublishedMission(ctx, missionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Team{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Team{}, err
	}
	if domain.Kind(mission.Kind) != domain.KindTeam {
		return domain.Team{}, domain.ErrNotTeamMission
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Team{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	team, err := q.InsertTeam(ctx, missiondb.InsertTeamParams{
		ID:         uuid.New(),
		MissionID:  missionID,
		Name:       name,
		CreatedBy:  creatorID,
		MaxMembers: mission.TeamMax,
	})
	if err != nil {
		return domain.Team{}, err
	}
	if err := q.InsertTeamMember(ctx, missiondb.InsertTeamMemberParams{TeamID: team.ID, StudentID: creatorID}); err != nil {
		return domain.Team{}, err
	}
	if err := q.SetEnrollmentTeam(ctx, missiondb.SetEnrollmentTeamParams{
		ID:        uuid.New(),
		MissionID: missionID,
		StudentID: creatorID,
		TeamID:    &team.ID,
	}); err != nil {
		return domain.Team{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Team{}, err
	}
	return toTeam(team), nil
}

// JoinTeam claims a seat with the guarded counter.
func (s *Store) JoinTeam(ctx context.Context, teamID, studentID uuid.UUID) (domain.Team, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Team{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	team, err := q.GetTeamForUpdate(ctx, teamID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Team{}, domain.ErrTeamNotFound
	}
	if err != nil {
		return domain.Team{}, err
	}
	if _, err := q.GetTeamMember(ctx, missiondb.GetTeamMemberParams{TeamID: teamID, StudentID: studentID}); err == nil {
		if err := tx.Commit(ctx); err != nil {
			return domain.Team{}, err
		}
		return toTeam(team), nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Team{}, err
	}
	if frozen, err := q.RosterFrozen(ctx, &teamID); err != nil {
		return domain.Team{}, err
	} else if frozen {
		return domain.Team{}, domain.ErrRosterFrozen
	}

	team, err = q.IncrementTeamMember(ctx, teamID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Team{}, domain.ErrTeamFull
	}
	if err != nil {
		return domain.Team{}, err
	}
	if err := q.InsertTeamMember(ctx, missiondb.InsertTeamMemberParams{TeamID: teamID, StudentID: studentID}); err != nil {
		return domain.Team{}, err
	}
	if err := q.SetEnrollmentTeam(ctx, missiondb.SetEnrollmentTeamParams{
		ID:        uuid.New(),
		MissionID: team.MissionID,
		StudentID: studentID,
		TeamID:    &teamID,
	}); err != nil {
		return domain.Team{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Team{}, err
	}
	return toTeam(team), nil
}

// LeaveTeam frees the seat unless the roster is frozen.
func (s *Store) LeaveTeam(ctx context.Context, teamID, studentID uuid.UUID) (domain.Team, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Team{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)

	team, err := q.GetTeamForUpdate(ctx, teamID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Team{}, domain.ErrTeamNotFound
	}
	if err != nil {
		return domain.Team{}, err
	}
	if frozen, err := q.RosterFrozen(ctx, &teamID); err != nil {
		return domain.Team{}, err
	} else if frozen {
		return domain.Team{}, domain.ErrRosterFrozen
	}

	n, err := q.DeleteTeamMember(ctx, missiondb.DeleteTeamMemberParams{TeamID: teamID, StudentID: studentID})
	if err != nil {
		return domain.Team{}, err
	}
	if n == 0 {
		return domain.Team{}, domain.ErrNotTeamMember
	}
	team, err = q.DecrementTeamMember(ctx, teamID)
	if err != nil {
		return domain.Team{}, err
	}
	if err := q.ClearEnrollmentTeam(ctx, missiondb.ClearEnrollmentTeamParams{MissionID: team.MissionID, StudentID: studentID}); err != nil {
		return domain.Team{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Team{}, err
	}
	return toTeam(team), nil
}

func toTeam(t missiondb.MissionTeam) domain.Team {
	return domain.Team{
		ID:          t.ID,
		MissionID:   t.MissionID,
		Name:        t.Name,
		CreatedBy:   t.CreatedBy,
		MaxMembers:  int(t.MaxMembers),
		MemberCount: int(t.MemberCount),
		CreatedAt:   t.CreatedAt,
	}
}
