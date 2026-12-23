package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	missiondb "github.com/3laa-812/nex/backend/internal/modules/mission/adapters/postgres/gen"
	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Enrollment implements the app port.
func (s *Store) Enrollment(ctx context.Context, tx db.Tx, missionID, studentID uuid.UUID) (domain.Enrollment, error) {
	row, err := s.q.WithTx(tx).GetEnrollmentForSubmit(ctx, missiondb.GetEnrollmentForSubmitParams{
		MissionID: missionID,
		StudentID: studentID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Enrollment{}, domain.ErrNotEnrolled
	}
	if err != nil {
		return domain.Enrollment{}, err
	}
	return toEnrollment(row), nil
}

// Team implements the app port.
func (s *Store) Team(ctx context.Context, tx db.Tx, teamID uuid.UUID) (domain.Team, error) {
	row, err := s.q.WithTx(tx).GetTeamForSubmit(ctx, teamID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Team{}, domain.ErrTeamNotFound
	}
	if err != nil {
		return domain.Team{}, err
	}
	return toTeam(row), nil
}

// IsTeamMember implements the app port.
func (s *Store) IsTeamMember(ctx context.Context, tx db.Tx, teamID, studentID uuid.UUID) (bool, error) {
	ok, err := s.q.WithTx(tx).IsTeamMember(ctx, missiondb.IsTeamMemberParams{TeamID: teamID, StudentID: studentID})
	if err != nil {
		return false, err
	}
	return ok, nil
}

// InsertSubmission implements the app port.
func (s *Store) InsertSubmission(ctx context.Context, tx db.Tx, sub domain.Submission) (domain.Submission, error) {
	row, err := s.q.WithTx(tx).InsertSubmission(ctx, missiondb.InsertSubmissionParams{
		ID:          sub.ID,
		MissionID:   sub.MissionID,
		TeamID:      sub.TeamID,
		SubmittedBy: sub.SubmittedBy,
		Summary:     sub.Summary,
		RepoUrl:     sub.RepoURL,
		CommitSha:   sub.CommitSHA,
	})
	if err != nil {
		return domain.Submission{}, err
	}
	return toSubmission(row), nil
}

// InsertArtifact implements the app port.
func (s *Store) InsertArtifact(ctx context.Context, tx db.Tx, submissionID uuid.UUID, a domain.Artifact) error {
	return s.q.WithTx(tx).InsertSubmissionArtifact(ctx, missiondb.InsertSubmissionArtifactParams{
		SubmissionID:   submissionID,
		MediaID:        a.MediaID,
		DeliverableKey: a.DeliverableKey,
	})
}

// GetSubmission implements the app port.
func (s *Store) GetSubmission(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Submission, error) {
	row, err := s.q.WithTx(tx).GetSubmission(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Submission{}, domain.ErrSubmissionNotFound
	}
	if err != nil {
		return domain.Submission{}, err
	}
	return toSubmission(row), nil
}

// ListArtifacts implements the app port.
func (s *Store) ListArtifacts(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Artifact, error) {
	rows, err := s.q.WithTx(tx).ListSubmissionArtifacts(ctx, submissionID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Artifact, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.Artifact{MediaID: r.MediaID, DeliverableKey: r.DeliverableKey})
	}
	return out, nil
}

// Resubmit implements the app port. changed is false when the row was no
// longer in needs_revision.
func (s *Store) Resubmit(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Submission, bool, error) {
	row, err := s.q.WithTx(tx).MarkSubmissionResubmitted(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Submission{}, false, nil
	}
	if err != nil {
		return domain.Submission{}, false, err
	}
	return toSubmission(row), true, nil
}

func toSubmission(r missiondb.MissionSubmission) domain.Submission {
	out := domain.Submission{
		ID:          r.ID,
		MissionID:   r.MissionID,
		TeamID:      r.TeamID,
		SubmittedBy: r.SubmittedBy,
		State:       domain.SubmissionState(r.State),
		Summary:     r.Summary,
		RepoURL:     r.RepoUrl,
		CommitSHA:   r.CommitSha,
		SnapshotKey: r.SnapshotKey,
		Attempt:     int(r.Attempt),
		Version:     int(r.Version),
		CreatedAt:   r.CreatedAt,
	}
	if r.SubmittedAt.Valid {
		t := r.SubmittedAt.Time
		out.SubmittedAt = &t
	}
	return out
}

// TeamMemberIDs implements the app port.
func (s *Store) TeamMemberIDs(ctx context.Context, tx db.Tx, teamID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.q.WithTx(tx).ListTeamMemberIDs(ctx, teamID)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// PreviousSubmissionIDs implements the app port.
func (s *Store) PreviousSubmissionIDs(ctx context.Context, tx db.Tx, missionID, studentID, excludeID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := s.q.WithTx(tx).ListPreviousSubmissionIDs(ctx, missiondb.ListPreviousSubmissionIDsParams{
		MissionID: missionID,
		StudentID: studentID,
		ExcludeID: excludeID,
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// MarkInReview implements the app port.
func (s *Store) MarkInReview(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	n, err := s.q.WithTx(tx).MarkSubmissionInReview(ctx, id)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ResetToSubmitted implements the app port.
func (s *Store) ResetToSubmitted(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	n, err := s.q.WithTx(tx).ResetSubmissionToSubmitted(ctx, id)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// ReviewContext implements the app port.
func (s *Store) ReviewContext(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.ReviewContext, error) {
	row, err := s.q.WithTx(tx).GetSubmissionReviewContext(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ReviewContext{}, domain.ErrSubmissionNotFound
	}
	if err != nil {
		return domain.ReviewContext{}, err
	}
	var submittedAt *time.Time
	if row.SubmittedAt.Valid {
		t := row.SubmittedAt.Time
		submittedAt = &t
	}
	return domain.ReviewContext{
		SubmissionID: row.ID,
		MissionID:    row.MissionID,
		MissionTitle: decodeTitle(row.Title),
		StudentID:    row.SubmittedBy,
		TeamID:       row.TeamID,
		Attempt:      int(row.Attempt),
		State:        domain.SubmissionState(row.State),
		Summary:      row.Summary,
		RepoURL:      row.RepoUrl,
		CommitSHA:    row.CommitSha,
		SnapshotKey:  row.SnapshotKey,
		SubmittedAt:  submittedAt,
		RubricID:     row.RubricID,
		Difficulty:   int(row.Difficulty),
		SkillIDs:     row.SkillIds,
	}, nil
}

func decodeTitle(raw []byte) string {
	var title domain.LocalizedText
	if err := json.Unmarshal(raw, &title); err != nil {
		return ""
	}
	if v := title["en"]; v != "" {
		return v
	}
	if v := title["ar"]; v != "" {
		return v
	}
	keys := make([]string, 0, len(title))
	for k := range title {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if v := title[k]; v != "" {
			return v
		}
	}
	return ""
}

// ProcessLogAuthors implements the app port.
func (s *Store) ProcessLogAuthors(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]uuid.UUID, error) {
	return s.q.WithTx(tx).ListProcessLogAuthors(ctx, submissionID)
}

// MarkReviewed implements the app port.
func (s *Store) MarkReviewed(ctx context.Context, tx db.Tx, id uuid.UUID, state string) (bool, error) {
	n, err := s.q.WithTx(tx).MarkSubmissionReviewed(ctx, missiondb.MarkSubmissionReviewedParams{
		State: state,
		ID:    id,
	})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// AwaitingReview implements the app port.
func (s *Store) AwaitingReview(ctx context.Context, tx db.Tx, limit int) ([]domain.SubmissionInfo, error) {
	rows, err := s.q.WithTx(tx).ListSubmissionsAwaitingReview(ctx, int32(limit)) // #nosec G115 -- limit is small
	if err != nil {
		return nil, err
	}
	out := make([]domain.SubmissionInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, domain.SubmissionInfo{
			ID:        r.ID,
			MissionID: r.MissionID,
			StudentID: r.SubmittedBy,
			TeamID:    r.TeamID,
			Attempt:   int(r.Attempt),
			SkillIDs:  r.SkillIds,
		})
	}
	return out, nil
}

// SetSnapshotKey implements the app port. changed is false when the row
// already had a snapshot key.
func (s *Store) SetSnapshotKey(ctx context.Context, tx db.Tx, id uuid.UUID, key string) (bool, error) {
	n, err := s.q.WithTx(tx).SetSubmissionSnapshotKey(ctx, missiondb.SetSubmissionSnapshotKeyParams{
		ID:          id,
		SnapshotKey: &key,
	})
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
