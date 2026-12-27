package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// GetAttemptPolicy reads the per-mission attempt limit and optional deadline (D-39, D-40).
func (s *Store) GetAttemptPolicy(ctx context.Context, tx db.Tx, missionID uuid.UUID) (domain.AttemptPolicy, error) {
	var p domain.AttemptPolicy
	err := tx.QueryRow(ctx, `
		SELECT max_attempts, deadline_at
		FROM mission.missions
		WHERE id = $1
	`, missionID).Scan(&p.MaxAttempts, &p.DeadlineAt)
	if err != nil {
		return domain.AttemptPolicy{}, fmt.Errorf("mission: get attempt policy: %w", err)
	}
	return p, nil
}

// SetAttemptPolicy updates the admin-configured attempt limit and optional deadline (D-39, D-40).
func (s *Store) SetAttemptPolicy(ctx context.Context, tx db.Tx, missionID uuid.UUID, p domain.AttemptPolicy) error {
	if err := p.Validate(); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		UPDATE mission.missions
		SET max_attempts = $2, deadline_at = $3, updated_at = now()
		WHERE id = $1
	`, missionID, p.MaxAttempts, p.DeadlineAt)
	if err != nil {
		return fmt.Errorf("mission: set attempt policy: %w", err)
	}
	return nil
}

// CountAttempts counts all prior submission attempts by a student for a mission inside tx.
func (s *Store) CountAttempts(ctx context.Context, tx db.Tx, missionID, studentID uuid.UUID) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM mission.submissions
		WHERE mission_id = $1 AND submitted_by = $2
	`, missionID, studentID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("mission: count attempts: %w", err)
	}
	return count, nil
}

// PinSubmissionVersions binds a submission attempt to immutable Mission and Rubric versions (D-43).
func (s *Store) PinSubmissionVersions(ctx context.Context, tx db.Tx, submissionID uuid.UUID, pin domain.VersionPin) error {
	if err := pin.Validate(); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		UPDATE mission.submissions
		SET mission_version = $2, rubric_version = $3
		WHERE id = $1
	`, submissionID, pin.MissionVersion, pin.RubricVersion)
	if err != nil {
		return fmt.Errorf("mission: pin submission versions: %w", err)
	}
	return nil
}
