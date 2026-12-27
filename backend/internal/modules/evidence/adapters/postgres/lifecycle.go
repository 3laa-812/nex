package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// SetLifecycleState updates archive/withdraw or public visibility state in the
// companion table so evidence.evidence_items remains strictly append-only (D-12, D-41).
func (s *Store) SetLifecycleState(ctx context.Context, tx db.Tx, evidenceID uuid.UUID, state domain.LifecycleState, isPublic bool, at time.Time) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO evidence.item_lifecycle (evidence_id, lifecycle_state, is_public, updated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (evidence_id) DO UPDATE
		SET lifecycle_state = EXCLUDED.lifecycle_state,
		    is_public = EXCLUDED.is_public,
		    updated_at = EXCLUDED.updated_at
	`, evidenceID, string(state), isPublic, at.UTC())
	if err != nil {
		return fmt.Errorf("evidence: set lifecycle state: %w", err)
	}
	return nil
}

// LinkToTarget links one Evidence item to a Career Target without duplicating
// the file or ledger row (D-31).
func (s *Store) LinkToTarget(ctx context.Context, tx db.Tx, link domain.TargetLink) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO evidence.target_links (evidence_id, target_id, relevance, linked_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (evidence_id, target_id) DO UPDATE
		SET relevance = EXCLUDED.relevance
	`, link.EvidenceID, link.TargetID, link.Relevance, link.LinkedAt.UTC())
	if err != nil {
		return fmt.Errorf("evidence: link target: %w", err)
	}
	return nil
}

// UnlinkFromTarget removes a link between an Evidence item and a Career Target.
func (s *Store) UnlinkFromTarget(ctx context.Context, tx db.Tx, evidenceID, targetID uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		DELETE FROM evidence.target_links
		WHERE evidence_id = $1 AND target_id = $2
	`, evidenceID, targetID)
	if err != nil {
		return fmt.Errorf("evidence: unlink target: %w", err)
	}
	return nil
}
