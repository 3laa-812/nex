package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// CountActiveCareerTargets returns the user's active career target count inside tx (D-30).
func (r *Progress) CountActiveCareerTargets(ctx context.Context, tx db.Tx, userID uuid.UUID) (int, error) {
	var count int
	err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM learning.career_targets
		WHERE user_id = $1 AND active = true
	`, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("learning: count active targets: %w", err)
	}
	return count, nil
}

// ActivateCareerTarget inserts a new active target after enforcing the max-active limit (D-29, D-30).
func (r *Progress) ActivateCareerTarget(ctx context.Context, tx db.Tx, t domain.CareerTarget, maxActive int) error {
	count, err := r.CountActiveCareerTargets(ctx, tx, t.UserID)
	if err != nil {
		return err
	}
	if err := domain.CanActivateCareerTarget(count, maxActive); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO learning.career_targets (id, user_id, role_id, active, activated_at)
		VALUES ($1, $2, $3, true, $4)
	`, t.ID, t.UserID, t.RoleID, t.ActivatedAt.UTC())
	if err != nil {
		return fmt.Errorf("learning: activate career target: %w", err)
	}
	return nil
}

// DeactivateCareerTarget marks a target inactive while preserving history (D-13).
func (r *Progress) DeactivateCareerTarget(ctx context.Context, tx db.Tx, userID, targetID uuid.UUID, at time.Time) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE learning.career_targets
		SET active = false, deactivated_at = $3
		WHERE id = $1 AND user_id = $2 AND active = true
	`, targetID, userID, at.UTC())
	if err != nil {
		return false, fmt.Errorf("learning: deactivate career target: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

// ListCareerTargets lists all active or historical targets for a user.
func (r *Progress) ListCareerTargets(ctx context.Context, tx db.Tx, userID uuid.UUID, activeOnly bool) ([]domain.CareerTarget, error) {
	query := `
		SELECT id, user_id, role_id, active, activated_at, deactivated_at
		FROM learning.career_targets
		WHERE user_id = $1
	`
	if activeOnly {
		query += " AND active = true"
	}
	query += " ORDER BY activated_at DESC"
	rows, err := tx.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("learning: list career targets: %w", err)
	}
	defer rows.Close()
	var out []domain.CareerTarget
	for rows.Next() {
		var t domain.CareerTarget
		if err := rows.Scan(&t.ID, &t.UserID, &t.RoleID, &t.Active, &t.ActivatedAt, &t.DeactivatedAt); err != nil {
			return nil, fmt.Errorf("learning: scan career target: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// InsertRoadmapOverlay appends a personal topic customization or mentor suggestion (D-10).
func (r *Progress) InsertRoadmapOverlay(ctx context.Context, tx db.Tx, e domain.RoadmapOverlayEntry) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO learning.roadmap_overlays
			(id, user_id, roadmap_id, action, topic_id, custom_title, suggested_by, status, created_at, resolved_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, e.ID, e.UserID, e.RoadmapID, string(e.Action), e.TopicID, e.CustomTitle, e.SuggestedBy, string(e.Status), e.CreatedAt.UTC(), e.ResolvedAt)
	if err != nil {
		return fmt.Errorf("learning: insert roadmap overlay: %w", err)
	}
	return nil
}

// ResolveRoadmapOverlay accepts or rejects a pending mentor roadmap suggestion (D-10).
func (r *Progress) ResolveRoadmapOverlay(ctx context.Context, tx db.Tx, userID, overlayID uuid.UUID, status domain.OverlayStatus, at time.Time) (bool, error) {
	tag, err := tx.Exec(ctx, `
		UPDATE learning.roadmap_overlays
		SET status = $3, resolved_at = $4
		WHERE id = $1 AND user_id = $2 AND status = 'pending'
	`, overlayID, userID, string(status), at.UTC())
	if err != nil {
		return false, fmt.Errorf("learning: resolve roadmap overlay: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
