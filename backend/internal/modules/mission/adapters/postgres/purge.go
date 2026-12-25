package postgres

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes mission data owned by the purged account and clears the
// account id from shared team records.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := s.q.WithTx(tx)
	if err := q.SetMissionPurgeUser(ctx, userID.String()); err != nil {
		return err
	}
	if err := q.DecrementMissionTeamCountsForUser(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMissionTeamMemberships(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMissionEnrollments(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMissionProcessLogByAuthor(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMissionProcessLogForIndividualSubmissions(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMissionArtifactsForIndividualSubmissions(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeMissionIndividualSubmissions(ctx, userID); err != nil {
		return err
	}
	if err := q.EraseMissionTeamSubmitter(ctx, userID); err != nil {
		return err
	}
	return q.EraseMissionTeamCreator(ctx, userID)
}
