package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// RubricReader reads one rubric version. The catalog app adapter supplies it.
type RubricReader interface {
	GetRubric(ctx context.Context, id uuid.UUID) (domain.Rubric, error)
}

// ReviewMission is the mission app port for the review transaction and the
// reviewer read model.
type ReviewMission interface {
	ReviewContext(ctx context.Context, tx db.Tx, submissionID uuid.UUID) (domain.ReviewContext, error)
	MarkReviewed(ctx context.Context, tx db.Tx, submissionID uuid.UUID, state string) (bool, error)
	ReviewArtifacts(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Artifact, error)
	ReviewProcessLog(ctx context.Context, tx db.Tx, submissionID uuid.UUID, limit int) ([]domain.ProcessLogEntry, error)
}

// SnapshotLinker signs a temporary download URL for a stored snapshot key.
type SnapshotLinker interface {
	SnapshotURL(ctx context.Context, key string) (url string, expiresAt time.Time, err error)
}

// EvidenceInput is one evidence row the verify review asks evidence.Record to
// append in the same transaction. Level is already capped by mission
// difficulty; Content is hashed by the evidence service.
type EvidenceInput struct {
	StudentID    uuid.UUID
	SkillID      uuid.UUID
	Kind         string
	ReviewID     *uuid.UUID
	SubmissionID *uuid.UUID
	ReviewerID   *uuid.UUID
	Level        int
	OccurredAt   *time.Time
	Content      []byte
}

// EvidenceRecorder adapts to evidence.Record(tx).
type EvidenceRecorder interface {
	Record(ctx context.Context, tx db.Tx, in EvidenceInput) (uuid.UUID, error)
}

// ReviewResult is what the review endpoint returns.
type ReviewResult struct {
	ID              uuid.UUID
	SubmissionState string
	EvidenceCreated int
}

// SubmitReview validates a rubric review, records it, moves the assignment
// and submission, and writes evidence through evidence.Record in one
// transaction (ADR-0012). A failure in either cross-module call rolls back the
// review, assignment, submission state and evidence together.
func (s *Service) SubmitReview(ctx context.Context, submissionID, reviewerID uuid.UUID, in domain.ReviewInput) (ReviewResult, error) {
	if reviewerID == uuid.Nil {
		return ReviewResult{}, fmt.Errorf("review: reviewer id is required: %w", domain.ErrNotAssigned)
	}
	if submissionID == uuid.Nil {
		return ReviewResult{}, fmt.Errorf("%w: submission id is required", domain.ErrSubmissionNotFound)
	}
	if s.tx == nil || s.store == nil || s.rubrics == nil || s.reviewMission == nil || s.evidence == nil {
		return ReviewResult{}, errNotConfigured
	}
	if !in.Verdict.Valid() {
		return ReviewResult{}, Translate(domain.ErrVerdictInvalid)
	}
	if in.Feedback != nil && len(strings.TrimSpace(*in.Feedback)) > 0 && len([]rune(strings.TrimSpace(*in.Feedback))) > domain.MaxFeedbackLength {
		return ReviewResult{}, Translate(domain.ErrFeedbackTooLong)
	}

	var out ReviewResult
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.store.LockSubmission(ctx, tx, submissionID); err != nil {
			return err
		}
		assignment, ok, err := s.store.ActiveAssignmentForReviewer(ctx, tx, submissionID, reviewerID)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrNotAssigned
		}
		exists, err := s.store.ReviewExists(ctx, tx, submissionID, reviewerID)
		if err != nil {
			return err
		}
		if exists {
			return domain.ErrAlreadyReviewed
		}

		rc, err := s.reviewMission.ReviewContext(ctx, tx, submissionID)
		if err != nil {
			return err
		}
		if rc.State != "in_review" {
			return fmt.Errorf("%w: state is %s", domain.ErrInvalidReviewState, rc.State)
		}
		if in.RubricID != rc.RubricID {
			return domain.ErrRubricMismatch
		}
		rubric, err := s.rubrics.GetRubric(ctx, rc.RubricID)
		if err != nil {
			return err
		}
		if rubric.Status != "published" {
			return domain.ErrRubricNotPublished
		}
		verdict, scores, err := domain.ValidateReview(rubric, in)
		if err != nil {
			return err
		}
		now := s.now()
		feedback := cleanFeedback(in.Feedback)
		review := domain.Review{
			ID:           s.newID(),
			SubmissionID: submissionID,
			AssignmentID: assignment.ID,
			ReviewerID:   reviewerID,
			ReviewerKind: assignment.ReviewerKind,
			RubricID:     rubric.ID,
			Scores:       scores,
			Verdict:      verdict,
			Feedback:     feedback,
			CreatedAt:    now,
		}
		if _, err := s.store.InsertReview(ctx, tx, review); err != nil {
			return err
		}
		completed, err := s.store.CompleteAssignment(ctx, tx, assignment.ID)
		if err != nil {
			return err
		}
		if !completed {
			return fmt.Errorf("%w: assignment %s", domain.ErrInvalidReviewState, assignment.ID)
		}

		// A peer verdict is final only when two distinct peers agree. The first
		// peer leaves the submission in review without evidence. A disagreement
		// requests a mentor review.
		if assignment.ReviewerKind == domain.KindPeer {
			peerReviews, err := s.store.PeerReviews(ctx, tx, submissionID)
			if err != nil {
				return err
			}
			if len(peerReviews) < domain.PeerReviewCount {
				out = ReviewResult{ID: review.ID, SubmissionState: "in_review"}
				return nil
			}
			if domain.PeerReviewsDisagree(peerReviews) {
				if s.mission == nil {
					return errNotConfigured
				}
				reset, err := s.mission.ResetToSubmitted(ctx, tx, submissionID)
				if err != nil {
					return err
				}
				if !reset {
					return fmt.Errorf("%w: submission %s", domain.ErrInvalidReviewState, submissionID)
				}
				assigned, err := s.assignInTx(ctx, tx, SubmissionInfo{
					ID:        submissionID,
					MissionID: rc.MissionID,
					StudentID: rc.StudentID,
					TeamID:    rc.TeamID,
					Attempt:   rc.Attempt,
					SkillIDs:  rc.SkillIDs,
				})
				if err != nil {
					return err
				}
				state := "submitted"
				if assigned {
					state = "in_review"
				}
				out = ReviewResult{ID: review.ID, SubmissionState: state}
				return nil
			}
		}

		evidenceCreated := 0
		contributors := reviewContributors(rc)
		if verdict == domain.VerdictVerified {
			if len(contributors) == 0 {
				contributors = []uuid.UUID{rc.StudentID}
			}
			content := domain.CanonicalReview(review, rc.SnapshotKey)
			bySkill := domain.SkillScores(rubric, scores)
			for skillID, avg := range bySkill {
				level, ok := domain.EvidenceLevel(avg)
				if !ok {
					continue
				}
				level = domain.CapLevel(level, rc.Difficulty)
				for _, studentID := range contributors {
					_, err := s.evidence.Record(ctx, tx, EvidenceInput{
						StudentID:    studentID,
						SkillID:      skillID,
						Kind:         domain.EvidenceKind(assignment.ReviewerKind),
						ReviewID:     &review.ID,
						SubmissionID: &submissionID,
						ReviewerID:   &reviewerID,
						Level:        level,
						OccurredAt:   &now,
						Content:      content,
					})
					if err != nil {
						return err
					}
					evidenceCreated++
				}
			}
		}

		marked, err := s.reviewMission.MarkReviewed(ctx, tx, submissionID, string(verdict))
		if err != nil {
			return err
		}
		if !marked {
			return fmt.Errorf("%w: submission %s", domain.ErrInvalidReviewState, submissionID)
		}
		if err := s.appendVerificationCompleted(ctx, tx, review, contributors, now); err != nil {
			return err
		}
		out = ReviewResult{ID: review.ID, SubmissionState: string(verdict), EvidenceCreated: evidenceCreated}
		return nil
	})
	if err != nil {
		return ReviewResult{}, Translate(err)
	}
	return out, nil
}

func cleanFeedback(v *string) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	return &t
}

func reviewContributors(rc domain.ReviewContext) []uuid.UUID {
	if len(rc.Contributors) > 0 {
		return domain.DeduplicateIDs(rc.Contributors)
	}
	if rc.StudentID == uuid.Nil {
		return nil
	}
	return []uuid.UUID{rc.StudentID}
}

func (s *Service) appendVerificationCompleted(ctx context.Context, tx db.Tx, r domain.Review, students []uuid.UUID, now time.Time) error {
	if s.events == nil {
		return nil
	}
	data, err := json.Marshal(map[string]any{
		"reviewId":     r.ID,
		"submissionId": r.SubmissionID,
		"verdict":      string(r.Verdict),
		"studentIds":   students,
	})
	if err != nil {
		return fmt.Errorf("verify: encode verification.completed: %w", err)
	}
	return s.events.Append(ctx, tx, Event{
		ID:          s.newID(),
		Type:        "verification.completed",
		Version:     1,
		OccurredAt:  now,
		Aggregate:   "review",
		AggregateID: r.ID,
		AggVersion:  1,
		Data:        data,
	})
}
