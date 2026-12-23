// Package postgres is the verify persistence adapter.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	verifydb "github.com/3laa-812/nex/backend/internal/modules/verify/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Store implements the verify app repository.
type Store struct {
	pool *pgxpool.Pool
	q    *verifydb.Queries
}

// NewStore creates a Store.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: verifydb.New(pool)}
}

// UpsertReviewerSettings implements app.Repository.
func (s *Store) UpsertReviewerSettings(ctx context.Context, tx db.Tx, r domain.Reviewer) (domain.Reviewer, error) {
	skills := r.SkillIDs
	if skills == nil {
		skills = []uuid.UUID{}
	}
	row, err := s.q.WithTx(tx).UpsertReviewerSettings(ctx, verifydb.UpsertReviewerSettingsParams{
		UserID:    r.UserID,
		SkillIds:  skills,
		WeeklyCap: int16(r.WeeklyCap), // #nosec G115 -- validated 0..50
	})
	if err != nil {
		return domain.Reviewer{}, err
	}
	return toReviewer(row), nil
}

// UpsertCapacityForReviewer implements app.Repository.
func (s *Store) UpsertCapacityForReviewer(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time, weeklyCap int) error {
	return s.q.WithTx(tx).UpsertCapacityForReviewer(ctx, verifydb.UpsertCapacityForReviewerParams{
		ReviewerID: reviewerID,
		WeekStart:  weekStart,
		WeeklyCap:  int32(weeklyCap), // #nosec G115 -- validated 0..50
	})
}

// EnsureCapacityForWeek implements app.Repository.
func (s *Store) EnsureCapacityForWeek(ctx context.Context, tx db.Tx, weekStart time.Time) (int64, error) {
	return s.q.WithTx(tx).EnsureCapacityForWeek(ctx, weekStart)
}

// LockSubmission implements app.Repository. The transaction-scoped advisory
// lock serialises assignment of one submission across workers.
func (s *Store) LockSubmission(ctx context.Context, tx db.Tx, submissionID uuid.UUID) error {
	return s.q.WithTx(tx).LockAssignmentSubmission(ctx, "verify:assign:"+submissionID.String())
}

// ActiveAssignments implements app.Repository. It returns every active
// assignment of a submission: one for a mentor/company review, two for a peer
// review pair.
func (s *Store) ActiveAssignments(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Assignment, error) {
	rows, err := s.q.WithTx(tx).ListActiveAssignments(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Assignment, 0, len(rows))
	for _, r := range rows {
		out = append(out, toAssignment(r))
	}
	return out, nil
}

// EnsurePeerReviewer implements app.Repository.
func (s *Store) EnsurePeerReviewer(ctx context.Context, tx db.Tx, userID uuid.UUID) (domain.Reviewer, error) {
	row, err := s.q.WithTx(tx).EnsurePeerReviewer(ctx, userID)
	if err != nil {
		return domain.Reviewer{}, err
	}
	return toReviewer(row), nil
}

// EnsureCapacityForReviewer implements app.Repository.
func (s *Store) EnsureCapacityForReviewer(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time, weeklyCap int) error {
	return s.q.WithTx(tx).EnsureCapacityForReviewer(ctx, verifydb.EnsureCapacityForReviewerParams{
		ReviewerID: reviewerID,
		WeekStart:  weekStart,
		WeeklyCap:  int32(weeklyCap), // #nosec G115 -- validated 0..50
	})
}

// Candidates implements app.Repository.
func (s *Store) Candidates(ctx context.Context, tx db.Tx, weekStart time.Time, skillIDs []uuid.UUID) ([]domain.Candidate, error) {
	skills := skillIDs
	if skills == nil {
		skills = []uuid.UUID{}
	}
	rows, err := s.q.WithTx(tx).ListAssignmentCandidates(ctx, verifydb.ListAssignmentCandidatesParams{
		WeekStart: weekStart,
		SkillIds:  skills,
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Candidate, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Candidate{
			UserID:         r.UserID,
			SkillIDs:       r.SkillIds,
			Kind:           domain.ReviewerKind(r.Kind),
			MaxReviews:     int(r.MaxReviews),
			Assigned:       int(r.Assigned),
			LastAssignedAt: r.LastAssignedAt,
		})
	}
	return out, nil
}

// ClaimCapacity implements app.Repository. Zero rows means the reviewer is
// already at capacity for the week.
func (s *Store) ClaimCapacity(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time) (bool, error) {
	n, err := s.q.WithTx(tx).ClaimCapacity(ctx, verifydb.ClaimCapacityParams{
		ReviewerID: reviewerID,
		WeekStart:  weekStart,
	})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ReleaseCapacity implements app.Repository.
func (s *Store) ReleaseCapacity(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, weekStart time.Time) error {
	return s.q.WithTx(tx).ReleaseCapacity(ctx, verifydb.ReleaseCapacityParams{
		ReviewerID: reviewerID,
		WeekStart:  weekStart,
	})
}

// InsertAssignment implements app.Repository.
func (s *Store) InsertAssignment(ctx context.Context, tx db.Tx, a domain.Assignment) (domain.Assignment, error) {
	row, err := s.q.WithTx(tx).InsertAssignment(ctx, verifydb.InsertAssignmentParams{
		ID:           a.ID,
		SubmissionID: a.SubmissionID,
		ReviewerID:   a.ReviewerID,
		ReviewerKind: string(a.ReviewerKind),
		AssignedAt:   a.AssignedAt,
		DueAt:        a.DueAt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Assignment{}, domain.ErrAssignmentExists
	}
	if err != nil {
		return domain.Assignment{}, err
	}
	return toAssignment(row), nil
}

// ExpireOverdue implements app.Repository.
func (s *Store) ExpireOverdue(ctx context.Context, tx db.Tx, now time.Time) ([]domain.Assignment, error) {
	rows, err := s.q.WithTx(tx).ExpireOverdueAssignments(ctx, now)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Assignment, 0, len(rows))
	for _, r := range rows {
		out = append(out, toAssignment(r))
	}
	return out, nil
}

// HasReviewedSubmissions implements app.Repository.
func (s *Store) HasReviewedSubmissions(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, submissionIDs []uuid.UUID) (bool, error) {
	if len(submissionIDs) == 0 {
		return false, nil
	}
	return s.q.WithTx(tx).HasReviewedSubmissions(ctx, verifydb.HasReviewedSubmissionsParams{
		ReviewerID:    reviewerID,
		SubmissionIds: submissionIDs,
	})
}

// ListAssignments implements app.Repository. The cursor is a keyset over
// (due_at, id); order is oldest due first.
func (s *Store) ListAssignments(ctx context.Context, tx db.Tx, reviewerID uuid.UUID, state domain.AssignmentState, afterDueAt *time.Time, afterID uuid.UUID, limit int32) ([]domain.Assignment, error) {
	params := verifydb.ListReviewerAssignmentsParams{
		ReviewerID: reviewerID,
		State:      string(state),
		PageLimit:  limit,
	}
	if afterDueAt != nil {
		params.AfterDueAt = pgtype.Timestamptz{Time: *afterDueAt, Valid: true}
		if afterID != uuid.Nil {
			params.AfterID = &afterID
		}
	}
	rows, err := s.q.WithTx(tx).ListReviewerAssignments(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Assignment, 0, len(rows))
	for _, r := range rows {
		out = append(out, toAssignment(r))
	}
	return out, nil
}

// AssignmentByIDForReviewer implements app.Repository.
func (s *Store) AssignmentByIDForReviewer(ctx context.Context, tx db.Tx, assignmentID, reviewerID uuid.UUID) (domain.Assignment, bool, error) {
	row, err := s.q.WithTx(tx).GetAssignmentByIDForReviewer(ctx, verifydb.GetAssignmentByIDForReviewerParams{
		ID:         assignmentID,
		ReviewerID: reviewerID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Assignment{}, false, nil
	}
	if err != nil {
		return domain.Assignment{}, false, err
	}
	return toAssignment(row), true, nil
}

// ActiveAssignmentForReviewer implements app.Repository.
func (s *Store) ActiveAssignmentForReviewer(ctx context.Context, tx db.Tx, submissionID, reviewerID uuid.UUID) (domain.Assignment, bool, error) {
	row, err := s.q.WithTx(tx).GetActiveAssignmentForReviewer(ctx, verifydb.GetActiveAssignmentForReviewerParams{
		SubmissionID: submissionID,
		ReviewerID:   reviewerID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Assignment{}, false, nil
	}
	if err != nil {
		return domain.Assignment{}, false, err
	}
	return toAssignment(row), true, nil
}

// PeerReviews implements app.Repository.
func (s *Store) PeerReviews(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Review, error) {
	rows, err := s.q.WithTx(tx).ListPeerReviews(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Review, 0, len(rows))
	for _, r := range rows {
		out = append(out, toReview(r))
	}
	return out, nil
}

// ReviewExists implements app.Repository.
func (s *Store) ReviewExists(ctx context.Context, tx db.Tx, submissionID, reviewerID uuid.UUID) (bool, error) {
	return s.q.WithTx(tx).ReviewExists(ctx, verifydb.ReviewExistsParams{
		SubmissionID: submissionID,
		ReviewerID:   reviewerID,
	})
}

// InsertReview implements app.Repository. The unique (submission, reviewer)
// constraint maps to ErrAlreadyReviewed.
func (s *Store) InsertReview(ctx context.Context, tx db.Tx, r domain.Review) (domain.Review, error) {
	scores, err := json.Marshal(r.Scores)
	if err != nil {
		return domain.Review{}, err
	}
	row, err := s.q.WithTx(tx).InsertReview(ctx, verifydb.InsertReviewParams{
		ID:           r.ID,
		SubmissionID: r.SubmissionID,
		AssignmentID: r.AssignmentID,
		ReviewerID:   r.ReviewerID,
		ReviewerKind: string(r.ReviewerKind),
		RubricID:     r.RubricID,
		Scores:       scores,
		Verdict:      string(r.Verdict),
		Feedback:     r.Feedback,
		CreatedAt:    r.CreatedAt,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.Review{}, domain.ErrAlreadyReviewed
		}
		return domain.Review{}, err
	}
	return toReview(row), nil
}

// CompleteAssignment implements app.Repository.
func (s *Store) CompleteAssignment(ctx context.Context, tx db.Tx, assignmentID uuid.UUID) (bool, error) {
	n, err := s.q.WithTx(tx).CompleteAssignment(ctx, assignmentID)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func toReview(r verifydb.VerifyReview) domain.Review {
	var scores []domain.ReviewScore
	_ = json.Unmarshal(r.Scores, &scores)
	return domain.Review{
		ID:           r.ID,
		SubmissionID: r.SubmissionID,
		AssignmentID: r.AssignmentID,
		ReviewerID:   r.ReviewerID,
		ReviewerKind: domain.ReviewerKind(r.ReviewerKind),
		RubricID:     r.RubricID,
		Scores:       scores,
		Verdict:      domain.Verdict(r.Verdict),
		Feedback:     r.Feedback,
		CreatedAt:    r.CreatedAt,
	}
}

func toReviewer(r verifydb.VerifyReviewer) domain.Reviewer {
	skills := r.SkillIds
	if skills == nil {
		skills = []uuid.UUID{}
	}
	return domain.Reviewer{
		UserID:    r.UserID,
		SkillIDs:  skills,
		WeeklyCap: int(r.WeeklyCap),
		Active:    r.Active,
		Kind:      domain.ReviewerKind(r.Kind),
	}
}

func toAssignment(r verifydb.VerifyAssignment) domain.Assignment {
	return domain.Assignment{
		ID:           r.ID,
		SubmissionID: r.SubmissionID,
		ReviewerID:   r.ReviewerID,
		ReviewerKind: domain.ReviewerKind(r.ReviewerKind),
		State:        domain.AssignmentState(r.State),
		AssignedAt:   r.AssignedAt,
		DueAt:        r.DueAt,
	}
}
