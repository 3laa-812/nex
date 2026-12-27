package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// RecordReassignment appends an immutable reviewer reassignment record (D-33).
func (s *Store) RecordReassignment(ctx context.Context, tx db.Tx, id uuid.UUID, rec domain.ReassignmentRecord) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO verify.reassignments
			(id, submission_id, from_reviewer_id, to_reviewer_id, admin_id, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, id, rec.SubmissionID, rec.FromReviewerID, rec.ToReviewerID, rec.AdminID, rec.Reason, rec.CreatedAt.UTC())
	if err != nil {
		return fmt.Errorf("verify: record reassignment: %w", err)
	}
	return nil
}

// RecordCOIOverride appends an audited conflict-of-interest override (D-34).
func (s *Store) RecordCOIOverride(ctx context.Context, tx db.Tx, id, submissionID, reviewerID, adminID uuid.UUID, reason string, at time.Time) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO verify.coi_overrides (id, submission_id, reviewer_id, admin_id, reason, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, id, submissionID, reviewerID, adminID, reason, at.UTC())
	if err != nil {
		return fmt.Errorf("verify: record coi override: %w", err)
	}
	return nil
}

// RecordAdjudication persists an admin's final adjudication decision on disagreement (D-36).
func (s *Store) RecordAdjudication(ctx context.Context, tx db.Tx, id uuid.UUID, adj domain.Adjudication) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO verify.adjudications
			(id, submission_id, admin_id, final_verdict, reason, deviated_from_first, deviated_from_two, decided_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, id, adj.SubmissionID, adj.AdminID, adj.FinalVerdict, adj.Reason, adj.DeviatedFromFirst, adj.DeviatedFromTwo, adj.DecidedAt.UTC())
	if err != nil {
		return fmt.Errorf("verify: record adjudication: %w", err)
	}
	return nil
}
