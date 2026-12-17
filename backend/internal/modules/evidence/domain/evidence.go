// Package domain holds the evidence entities, value objects and invariants.
// No I/O. The ledger is append-only (03-database §9): corrections are new
// rows that supersede, never mutations.
package domain

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Kind is an evidence.evidence_items.kind value.
type Kind string

// The kinds the check constraint allows.
const (
	KindLiveDefense   Kind = "live_defense"
	KindMentorReview  Kind = "mentor_review"
	KindCompanyReview Kind = "company_review"
	KindPracticalTask Kind = "practical_task"
	KindPeerReview    Kind = "peer_review"
)

// ValidKind reports whether k is one of the ledger kinds.
func ValidKind(k Kind) bool {
	switch k {
	case KindLiveDefense, KindMentorReview, KindCompanyReview,
		KindPracticalTask, KindPeerReview:
		return true
	}
	return false
}

// Level is a competency level 1..4, the same scale the rubric levels use.
type Level int16

// The level band the check constraint allows.
const (
	LevelMin Level = 1
	LevelMax Level = 4
)

// Errors returned by the ledger rules.
var (
	ErrKindInvalid   = errors.New("evidence: kind is not allowed")
	ErrLevelInvalid  = errors.New("evidence: level must be between 1 and 4")
	ErrStudentFailed = errors.New("evidence: student id is required")
	ErrSkillFailed   = errors.New("evidence: skill id is required")
	ErrContentFailed = errors.New("evidence: content is required")
)

// Item is one immutable row of the proof ledger.
type Item struct {
	ID           uuid.UUID
	StudentID    uuid.UUID
	SkillID      uuid.UUID
	Kind         Kind
	ReviewID     *uuid.UUID
	SubmissionID *uuid.UUID
	ReviewerID   *uuid.UUID
	Level        Level
	OccurredAt   time.Time
	// ContentHash is the SHA-256 of the canonical content of the evidence,
	// so storage tampering is detectable (03-database §9).
	ContentHash  []byte
	SupersedesID *uuid.UUID
	CreatedAt    time.Time
}

// RecordInput is what Record receives from the review flow (M8-T3).
// verify decides the verdict, the level and the rubric scores; the evidence
// module only validates and stores what it is handed, in the caller's
// transaction (ADR-0012). ReviewID, SubmissionID and ReviewerID are optional
// because not every evidence kind traces back to a review; peer reviews and
// practical tasks may record none.
type RecordInput struct {
	StudentID    uuid.UUID
	SkillID      uuid.UUID
	Kind         Kind
	ReviewID     *uuid.UUID
	SubmissionID *uuid.UUID
	ReviewerID   *uuid.UUID
	Level        Level
	OccurredAt   *time.Time
	// Content is the canonical serialization of the review outcome; it is
	// hashed into ContentHash and never stored raw.
	Content      []byte
	SupersedesID *uuid.UUID
}

// ValidateRecord checks a RecordInput against the ledger invariants that need
// no I/O.
func ValidateRecord(in RecordInput) error {
	if in.StudentID == uuid.Nil {
		return ErrStudentFailed
	}
	if in.SkillID == uuid.Nil {
		return ErrSkillFailed
	}
	if !ValidKind(in.Kind) {
		return fmt.Errorf("%w: %q", ErrKindInvalid, in.Kind)
	}
	if in.Level < LevelMin || in.Level > LevelMax {
		return fmt.Errorf("%w: got %d", ErrLevelInvalid, in.Level)
	}
	if len(in.Content) == 0 {
		return ErrContentFailed
	}
	if in.SupersedesID != nil && *in.SupersedesID == uuid.Nil {
		return errors.New("evidence: supersedes id must be a real id")
	}
	return nil
}

// Score is one rubric criterion result: a 0..3 score and its weight.
type Score struct {
	Score  int
	Weight float64
}

// LevelFromScores maps rubric criterion scores to a ledger level. The
// weighted mean of the 0..3 scores falls into one of four bands (05-domain-
// rules §8). It reports false when no scored criterion exists, so the caller
// can keep the level it computed instead.
func LevelFromScores(scores []Score) (Level, bool) {
	var totalWeight, weighted float64
	for _, s := range scores {
		if s.Weight <= 0 {
			continue
		}
		totalWeight += s.Weight
		weighted += float64(clampScore(s.Score)) * s.Weight
	}
	if totalWeight == 0 {
		return 0, false
	}
	mean := weighted / totalWeight
	switch {
	case mean < 0.75:
		return LevelMin, true
	case mean < 1.5:
		return 2, true
	case mean < 2.25:
		return 3, true
	default:
		return LevelMax, true
	}
}

func clampScore(v int) int {
	if v < 0 {
		return 0
	}
	if v > 3 {
		return 3
	}
	return v
}
