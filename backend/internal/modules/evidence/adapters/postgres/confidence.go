package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	evidencedb "github.com/3laa-812/nex/backend/internal/modules/evidence/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// The projection methods of the Store.

// ListStudentSkill implements app.ConfidenceRepository.
func (s *Store) ListStudentSkill(ctx context.Context, tx db.Tx, studentID, skillID uuid.UUID) ([]domain.Item, error) {
	rows, err := s.q.WithTx(tx).ListEvidenceByStudentSkill(ctx, evidencedb.ListEvidenceByStudentSkillParams{
		StudentID: studentID,
		SkillID:   skillID,
	})
	if err != nil {
		return nil, err
	}
	return toItems(rows), nil
}

// LockPair takes the per-(student, skill) advisory lock for the transaction
// (05-domain-rules §8). The key hashes both ids so the lock is stable across
// processes and never collides with other lock users in a meaningful way.
func (s *Store) LockPair(ctx context.Context, tx db.Tx, studentID, skillID uuid.UUID) error {
	key := "evidence_confidence:" + studentID.String() + ":" + skillID.String()
	return s.q.WithTx(tx).LockConfidencePair(ctx, key)
}

// SaveConfidence upserts the projection row. The SQL guard keeps an older
// computed_at from overwriting a newer row, so a replayed recompute is a
// no-op.
func (s *Store) SaveConfidence(ctx context.Context, tx db.Tx, state domain.ConfidenceState) error {
	reasons := []byte(`{}`)
	if state.Reasons != nil {
		b, err := json.Marshal(state.Reasons)
		if err != nil {
			return fmt.Errorf("evidence: encode confidence reasons: %w", err)
		}
		reasons = b
	}
	return s.q.WithTx(tx).UpsertSkillConfidence(ctx, evidencedb.UpsertSkillConfidenceParams{
		StudentID:  state.StudentID,
		SkillID:    state.SkillID,
		Level:      int16(state.Level),
		Confidence: string(state.Confidence),
		Reasons:    reasons,
		ComputedAt: state.ComputedAt,
	})
}

// ListStudentConfidence implements app.ConfidenceRepository.
func (s *Store) ListStudentConfidence(ctx context.Context, tx db.Tx, studentID uuid.UUID) ([]domain.ConfidenceState, error) {
	rows, err := s.q.WithTx(tx).ListConfidenceByStudent(ctx, studentID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.ConfidenceState, 0, len(rows))
	for _, r := range rows {
		st, err := toConfidenceState(r)
		if err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, nil
}

// ListStudentSkills returns the distinct skills one student has evidence
// for, newest evidence first.
func (s *Store) ListStudentSkills(ctx context.Context, tx db.Tx, studentID uuid.UUID) ([]uuid.UUID, error) {
	items, err := s.q.WithTx(tx).ListEvidenceByStudent(ctx, studentID)
	if err != nil {
		return nil, err
	}
	seen := make(map[uuid.UUID]struct{}, len(items))
	out := make([]uuid.UUID, 0, len(items))
	for _, it := range items {
		if _, dup := seen[it.SkillID]; dup {
			continue
		}
		seen[it.SkillID] = struct{}{}
		out = append(out, it.SkillID)
	}
	return out, nil
}

// ListStudentsWithEvidence pages distinct students holding evidence.
func (s *Store) ListStudentsWithEvidence(ctx context.Context, after *uuid.UUID, pageSize int32) ([]uuid.UUID, error) {
	return s.q.ListStudentsWithEvidence(ctx, evidencedb.ListStudentsWithEvidenceParams{
		After:    after,
		PageSize: pageSize,
	})
}

func toConfidenceState(r evidencedb.EvidenceSkillConfidence) (domain.ConfidenceState, error) {
	st := domain.ConfidenceState{
		StudentID:  r.StudentID,
		SkillID:    r.SkillID,
		Level:      domain.Level(r.Level),
		Confidence: domain.Confidence(r.Confidence),
		ComputedAt: r.ComputedAt,
		Reasons:    map[string]any{},
	}
	if len(r.Reasons) > 0 {
		if err := json.Unmarshal(r.Reasons, &st.Reasons); err != nil {
			return domain.ConfidenceState{}, fmt.Errorf("evidence: decode confidence reasons: %w", err)
		}
	}
	return st, nil
}
