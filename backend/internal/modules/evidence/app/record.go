package app

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Record appends one evidence item in the caller's transaction and emits
// evidence.added in the same transaction (ADR-0012: verify calls this port
// with its tx handle so a verdict, the submission state and the evidence can
// never diverge). It is the only cross-module write path into evidence.
//
// The level may be mapped from rubric scores (05-domain-rules §8): when
// scores are given they win over the raw level, so callers never hand-pick a
// level that disagrees with the rubric.
func (s *Service) Record(ctx context.Context, tx db.Tx, in domain.RecordInput, scores []domain.Score) (domain.Item, error) {
	if s.opts.Repo == nil {
		return domain.Item{}, apperr.Wrap(apperr.KindInternal, "internal_error", "the evidence ledger is not configured", nil)
	}
	if lvl, ok := domain.LevelFromScores(scores); ok {
		in.Level = lvl
	}
	if err := domain.ValidateRecord(in); err != nil {
		return domain.Item{}, err
	}

	item := domain.Item{
		ID:           s.newID(),
		StudentID:    in.StudentID,
		SkillID:      in.SkillID,
		Kind:         in.Kind,
		ReviewID:     in.ReviewID,
		SubmissionID: in.SubmissionID,
		ReviewerID:   in.ReviewerID,
		Level:        in.Level,
		OccurredAt:   s.occurredAt(in),
		ContentHash:  HashContent(in.Content),
		SupersedesID: in.SupersedesID,
		CreatedAt:    s.now(),
	}
	stored, err := s.opts.Repo.InsertItem(ctx, tx, item)
	if err != nil {
		return domain.Item{}, err
	}
	if err := s.appendEvidenceAdded(ctx, tx, stored); err != nil {
		return domain.Item{}, err
	}
	return stored, nil
}

func (s *Service) occurredAt(in domain.RecordInput) time.Time {
	if in.OccurredAt != nil {
		return in.OccurredAt.UTC()
	}
	return s.now()
}

// appendEvidenceAdded emits evidence.added into the outbox in the same
// transaction. Consumers (evidence.confidence, learning.skillstate,
// learning.gap) react asynchronously; producers only ever append.
func (s *Service) appendEvidenceAdded(ctx context.Context, tx db.Tx, item domain.Item) error {
	if s.opts.Events == nil {
		return nil
	}
	data, err := json.Marshal(map[string]any{
		"evidenceId":   item.ID,
		"studentId":    item.StudentID,
		"skillId":      item.SkillID,
		"kind":         string(item.Kind),
		"level":        int(item.Level),
		"occurredAt":   item.OccurredAt,
		"reviewerId":   item.ReviewerID,
		"submissionId": item.SubmissionID,
	})
	if err != nil {
		return fmt.Errorf("evidence: encode evidence.added: %w", err)
	}
	return s.opts.Events.Append(ctx, tx, Event{
		ID:          s.newID(),
		Type:        "evidence.added",
		Version:     1,
		OccurredAt:  s.now(),
		Aggregate:   "evidence_item",
		AggregateID: item.ID,
		AggVersion:  1,
		Data:        data,
	})
}

// HashContent returns the SHA-256 digest stored as content_hash.
func HashContent(content []byte) []byte {
	sum := sha256.Sum256(content)
	return sum[:]
}
