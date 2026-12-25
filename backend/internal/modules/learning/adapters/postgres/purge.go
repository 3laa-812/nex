package postgres

import (
	"context"

	"github.com/google/uuid"

	learningdb "github.com/3laa-812/nex/backend/internal/modules/learning/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// EraseUser deletes learning data owned by the purged account.
func (s *Store) EraseUser(ctx context.Context, tx db.Tx, userID uuid.UUID) error {
	q := learningdb.New(tx)
	if err := q.PurgeLearningTopicProgress(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeLearningActivityDays(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeLearningSkillState(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeLearningGapReports(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeLearningStudentRoadmaps(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeLearningTopicNotes(ctx, userID); err != nil {
		return err
	}
	if err := q.PurgeLearningAdvisorAnswers(ctx, userID); err != nil {
		return err
	}
	return q.PurgeLearningStreakState(ctx, userID)
}
