package postgres

import (
	"context"
	"errors"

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
