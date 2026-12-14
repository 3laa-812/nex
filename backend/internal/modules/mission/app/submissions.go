package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// SubmissionRepository stores submissions and their artifact links inside the
// caller's transaction.
type SubmissionRepository interface {
	Enrollment(ctx context.Context, tx db.Tx, missionID, studentID uuid.UUID) (domain.Enrollment, error)
	Team(ctx context.Context, tx db.Tx, teamID uuid.UUID) (domain.Team, error)
	IsTeamMember(ctx context.Context, tx db.Tx, teamID, studentID uuid.UUID) (bool, error)
	InsertSubmission(ctx context.Context, tx db.Tx, s domain.Submission) (domain.Submission, error)
	InsertArtifact(ctx context.Context, tx db.Tx, submissionID uuid.UUID, a domain.Artifact) error
	GetSubmission(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Submission, error)
	ListArtifacts(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Artifact, error)
	Resubmit(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.Submission, bool, error)
}

// MediaLinker links available uploads to a submission. It answers the total
// number of linked bytes. The platform media repository implements it.
type MediaLinker interface {
	Link(ctx context.Context, tx db.Tx, submissionID, ownerID uuid.UUID, ids []uuid.UUID) (int64, error)
}

// CreateSubmission stores a submission, its artifact links and the
// submission.created event in one transaction.
func (s *Service) CreateSubmission(ctx context.Context, in domain.CreateInput) (domain.Submission, error) {
	if s.opts.Tx == nil || s.opts.Submissions == nil || s.opts.Media == nil {
		return domain.Submission{}, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	mission, err := s.repo.GetPublished(ctx, in.MissionID)
	if err != nil {
		return domain.Submission{}, err
	}
	if err := domain.ValidateSubmission(in, mission); err != nil {
		return domain.Submission{}, err
	}
	var out domain.Submission
	err = s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		enrollment, err := s.opts.Submissions.Enrollment(ctx, tx, in.MissionID, in.StudentID)
		if err != nil {
			return err
		}
		teamID, err := s.submissionTeam(ctx, tx, mission, enrollment, in.StudentID)
		if err != nil {
			return err
		}
		now := s.now()
		sub := domain.Submission{
			ID:          s.newID(),
			MissionID:   in.MissionID,
			TeamID:      teamID,
			SubmittedBy: in.StudentID,
			State:       domain.SubmissionSubmitted,
			Summary:     clean(in.Summary),
			RepoURL:     clean(in.RepoURL),
			CommitSHA:   clean(in.CommitSHA),
			Attempt:     1,
		}
		if sub, err = s.opts.Submissions.InsertSubmission(ctx, tx, sub); err != nil {
			return err
		}
		ids := make([]uuid.UUID, 0, len(in.Artifacts))
		for _, a := range in.Artifacts {
			ids = append(ids, a.MediaID)
		}
		total, err := s.opts.Media.Link(ctx, tx, sub.ID, in.StudentID, ids)
		if err != nil {
			return err
		}
		// The cap is checked after the link, inside the same transaction, so a
		// failed check releases the media rows again.
		if total > domain.MaxSubmissionBytes {
			return fmt.Errorf("%w: %d bytes", domain.ErrSubmissionTooLarge, total)
		}
		for _, a := range in.Artifacts {
			if err := s.opts.Submissions.InsertArtifact(ctx, tx, sub.ID, a); err != nil {
				return err
			}
		}
		// The insert returns the stored row, which has no artifacts: copy them
		// back so the response and the event carry what the caller sent.
		sub.Artifacts = in.Artifacts
		if err := s.appendSubmissionCreated(ctx, tx, sub, mission, now); err != nil {
			return err
		}
		out = sub
		return nil
	})
	if err != nil {
		return domain.Submission{}, err
	}
	return out, nil
}

// submissionTeam returns the team of a team submission, or nil for an
// individual mission. It also proves the team is full enough to submit.
func (s *Service) submissionTeam(ctx context.Context, tx db.Tx, m domain.Mission, e domain.Enrollment, studentID uuid.UUID) (*uuid.UUID, error) {
	if m.Kind != domain.KindTeam {
		return nil, nil
	}
	if e.TeamID == nil {
		return nil, fmt.Errorf("%w: join a team first", domain.ErrNotEnrolled)
	}
	ok, err := s.opts.Submissions.IsTeamMember(ctx, tx, *e.TeamID, studentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: you are not on that team", domain.ErrNotEnrolled)
	}
	team, err := s.opts.Submissions.Team(ctx, tx, *e.TeamID)
	if err != nil {
		return nil, err
	}
	if team.MemberCount < m.TeamMin {
		return nil, fmt.Errorf("%w: the team needs %d members", domain.ErrNotEnrolled, m.TeamMin)
	}
	return e.TeamID, nil
}

// GetSubmission returns one submission with its artifacts.
func (s *Service) GetSubmission(ctx context.Context, id, callerID uuid.UUID, admin bool) (domain.Submission, error) {
	if s.opts.Tx == nil || s.opts.Submissions == nil {
		return domain.Submission{}, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	var out domain.Submission
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		sub, err := s.opts.Submissions.GetSubmission(ctx, tx, id)
		if err != nil {
			return err
		}
		if !admin && sub.SubmittedBy != callerID {
			return domain.ErrSubmissionForbidden
		}
		artifacts, err := s.opts.Submissions.ListArtifacts(ctx, tx, id)
		if err != nil {
			return err
		}
		sub.Artifacts = artifacts
		out = sub
		return nil
	})
	if err != nil {
		return domain.Submission{}, err
	}
	return out, nil
}

// Resubmit sends a submission that needs revision back for review.
func (s *Service) Resubmit(ctx context.Context, id, callerID uuid.UUID) (domain.Submission, error) {
	if s.opts.Tx == nil || s.opts.Submissions == nil {
		return domain.Submission{}, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	var out domain.Submission
	err := s.opts.Tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		sub, err := s.opts.Submissions.GetSubmission(ctx, tx, id)
		if err != nil {
			return err
		}
		if sub.SubmittedBy != callerID {
			return domain.ErrSubmissionForbidden
		}
		if err := sub.CanResubmit(); err != nil {
			return err
		}
		next, changed, err := s.opts.Submissions.Resubmit(ctx, tx, id)
		if err != nil {
			return err
		}
		if !changed {
			return fmt.Errorf("%w: state is %s", domain.ErrResubmitState, sub.State)
		}
		out = next
		return nil
	})
	if err != nil {
		return domain.Submission{}, err
	}
	return out, nil
}

// appendSubmissionCreated writes the event the verify module will consume.
func (s *Service) appendSubmissionCreated(ctx context.Context, tx db.Tx, sub domain.Submission, m domain.Mission, now time.Time) error {
	if s.opts.Events == nil || s.opts.IDs == nil {
		return nil
	}
	data, err := json.Marshal(map[string]any{
		"submissionId": sub.ID,
		"missionId":    sub.MissionID,
		"studentId":    sub.SubmittedBy,
		"teamId":       sub.TeamID,
		"attempt":      sub.Attempt,
		"skillIds":     m.SkillIDs,
	})
	if err != nil {
		return fmt.Errorf("mission: encode submission.created: %w", err)
	}
	return s.opts.Events.Append(ctx, tx, Event{
		ID:          s.opts.IDs.New(),
		Type:        "submission.created",
		Version:     1,
		OccurredAt:  now,
		Aggregate:   "submission",
		AggregateID: sub.ID,
		AggVersion:  sub.Version,
		Data:        data,
	})
}

func (s *Service) now() time.Time {
	if s.opts.Clock != nil {
		return s.opts.Clock.Now().UTC()
	}
	return time.Now().UTC()
}

func (s *Service) newID() uuid.UUID {
	if s.opts.IDs != nil {
		return s.opts.IDs.New()
	}
	return uuid.New()
}

// clean trims an optional text field and turns a blank value into nil.
func clean(v *string) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	return &t
}
