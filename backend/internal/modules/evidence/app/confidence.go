package app

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/evidence/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ConfidenceRepository is the projection side of the ledger: it reads one
// student's evidence and writes the skill_confidence row. The postgres
// adapter implements it; the advisory lock is taken inside the transaction.
type ConfidenceRepository interface {
	// ListStudentSkill returns the student's evidence for one skill, newest
	// first. Superseded rows are included; the domain function excludes them.
	ListStudentSkill(ctx context.Context, tx db.Tx, studentID, skillID uuid.UUID) ([]domain.Item, error)
	// LockPair serialises recomputation for one (student, skill) for the
	// life of the transaction.
	LockPair(ctx context.Context, tx db.Tx, studentID, skillID uuid.UUID) error
	// SaveConfidence upserts the projection row, guarded by computed_at.
	SaveConfidence(ctx context.Context, tx db.Tx, state domain.ConfidenceState) error
	// ListStudentConfidence returns the projection rows of one student.
	ListStudentConfidence(ctx context.Context, tx db.Tx, studentID uuid.UUID) ([]domain.ConfidenceState, error)
	// ListStudentsWithEvidence pages the distinct students holding evidence,
	// keyset over student_id. A nil after starts from the beginning.
	ListStudentsWithEvidence(ctx context.Context, after *uuid.UUID, pageSize int32) ([]uuid.UUID, error)
	// ListStudentSkills returns the distinct skills one student has evidence
	// for.
	ListStudentSkills(ctx context.Context, tx db.Tx, studentID uuid.UUID) ([]uuid.UUID, error)
	// ListEvidenceByStudent returns all of one student's evidence rows.
	ListEvidenceByStudent(ctx context.Context, tx db.Tx, studentID uuid.UUID) ([]domain.Item, error)
	// GetProfileSettings returns the student's visibility preference.
	GetProfileSettings(ctx context.Context, tx db.Tx, studentID uuid.UUID) (domain.ProfileSettings, error)
	// UpsertProfileSettings writes the visibility preference.
	UpsertProfileSettings(ctx context.Context, tx db.Tx, settings domain.ProfileSettings) (domain.ProfileSettings, error)
}

// RecomputeConfidence is the evidence.confidence consumer's effect (06 §5):
// recompute the confidence of every skill the student holds evidence for,
// serialised per (student, skill) with an advisory lock, and emit
// skill_confidence.updated for each row written. It runs natural: the
// projection is a pure function of the ledger, so a retry changes nothing.
func (s *Service) RecomputeConfidence(ctx context.Context, tx db.Tx, studentID uuid.UUID) error {
	if s.opts.Confidence == nil {
		return apperr.Wrap(apperr.KindInternal, "internal_error", "the confidence projection is not configured", nil)
	}
	if studentID == uuid.Nil {
		return domain.ErrStudentFailed
	}
	skills, err := s.opts.Confidence.ListStudentSkills(ctx, tx, studentID)
	if err != nil {
		return err
	}
	for _, skillID := range skills {
		if err := s.recomputePair(ctx, tx, studentID, skillID); err != nil {
			return err
		}
	}
	return nil
}

// RecomputePair recomputes one (student, skill) confidence row under its
// advisory lock and emits skill_confidence.updated when the row changed.
func (s *Service) RecomputePair(ctx context.Context, tx db.Tx, studentID, skillID uuid.UUID) error {
	return s.recomputePair(ctx, tx, studentID, skillID)
}

func (s *Service) recomputePair(ctx context.Context, tx db.Tx, studentID, skillID uuid.UUID) error {
	if err := s.opts.Confidence.LockPair(ctx, tx, studentID, skillID); err != nil {
		return err
	}
	items, err := s.opts.Confidence.ListStudentSkill(ctx, tx, studentID, skillID)
	if err != nil {
		return err
	}
	state := domain.ComputeConfidence(items, s.now())
	state.StudentID = studentID
	state.SkillID = skillID
	state.ComputedAt = s.now()

	// A zero evidence count still writes the row (the projection mirrors the
	// ledger, and reasons carries the counts for the read paths).
	if err := s.opts.Confidence.SaveConfidence(ctx, tx, state); err != nil {
		return err
	}
	return s.appendConfidenceUpdated(ctx, tx, state)
}

// appendConfidenceUpdated emits skill_confidence.updated in the same
// transaction. learning.skillstate consumes it to upsert local skill state.
func (s *Service) appendConfidenceUpdated(ctx context.Context, tx db.Tx, state domain.ConfidenceState) error {
	if s.opts.Events == nil {
		return nil
	}
	data, err := json.Marshal(map[string]any{
		"studentId":  state.StudentID,
		"skillId":    state.SkillID,
		"level":      int(state.Level),
		"confidence": string(state.Confidence),
	})
	if err != nil {
		return fmt.Errorf("evidence: encode skill_confidence.updated: %w", err)
	}
	return s.opts.Events.Append(ctx, tx, Event{
		ID:          s.newID(),
		Type:        "skill_confidence.updated",
		Version:     1,
		OccurredAt:  s.now(),
		Aggregate:   "skill_confidence",
		AggregateID: state.StudentID,
		AggVersion:  1,
		Data:        data,
	})
}

// RebuildConfidence replays every student's evidence through
// RecomputeConfidence in keyset chunks (the admin rebuild job, 06 §8).
func (s *Service) RebuildConfidence(ctx context.Context) (int, error) {
	if s.opts.Tx == nil || s.opts.Confidence == nil {
		return 0, apperr.Wrap(apperr.KindInternal, "internal_error", "the confidence projection is not configured", nil)
	}
	var after *uuid.UUID
	count := 0
	for {
		students, err := s.opts.Confidence.ListStudentsWithEvidence(ctx, after, 1000)
		if err != nil {
			return count, err
		}
		if len(students) == 0 {
			return count, nil
		}
		for _, studentID := range students {
			err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				return s.RecomputeConfidence(ctx, tx, studentID)
			})
			if err != nil {
				return count, fmt.Errorf("evidence: rebuild %s: %w", studentID, err)
			}
			count++
		}
		last := students[len(students)-1]
		after = &last
		if len(students) < 1000 {
			return count, nil
		}
	}
}
