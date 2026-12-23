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
	TeamMemberIDs(ctx context.Context, tx db.Tx, teamID uuid.UUID) ([]uuid.UUID, error)
	PreviousSubmissionIDs(ctx context.Context, tx db.Tx, missionID, studentID, excludeID uuid.UUID) ([]uuid.UUID, error)
	MarkInReview(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	ResetToSubmitted(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error)
	AwaitingReview(ctx context.Context, tx db.Tx, limit int) ([]domain.SubmissionInfo, error)
	ReviewContext(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.ReviewContext, error)
	ProcessLogAuthors(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]uuid.UUID, error)
	MarkReviewed(ctx context.Context, tx db.Tx, id uuid.UUID, state string) (bool, error)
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

// TeamMemberIDs returns the members of a team for the verify conflict rules.
func (s *Service) TeamMemberIDs(ctx context.Context, tx db.Tx, teamID uuid.UUID) ([]uuid.UUID, error) {
	if s.opts.Submissions == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	return s.opts.Submissions.TeamMemberIDs(ctx, tx, teamID)
}

// PreviousSubmissionIDs lists the student's earlier submissions for a mission.
func (s *Service) PreviousSubmissionIDs(ctx context.Context, tx db.Tx, missionID, studentID, excludeID uuid.UUID) ([]uuid.UUID, error) {
	if s.opts.Submissions == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	return s.opts.Submissions.PreviousSubmissionIDs(ctx, tx, missionID, studentID, excludeID)
}

// MarkInReview moves a submitted submission to in_review for assignment.
func (s *Service) MarkInReview(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	if s.opts.Submissions == nil {
		return false, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	return s.opts.Submissions.MarkInReview(ctx, tx, id)
}

// ResetToSubmitted returns an in_review submission to submitted after its
// assignment expired.
func (s *Service) ResetToSubmitted(ctx context.Context, tx db.Tx, id uuid.UUID) (bool, error) {
	if s.opts.Submissions == nil {
		return false, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	return s.opts.Submissions.ResetToSubmitted(ctx, tx, id)
}

// ReviewContext returns the submission, mission and contributor facts the
// verify review transaction needs. Team members count as contributors when
// they wrote at least one process-log entry; the submitting student always
// counts.
func (s *Service) ReviewContext(ctx context.Context, tx db.Tx, id uuid.UUID) (domain.ReviewContext, error) {
	if s.opts.Submissions == nil {
		return domain.ReviewContext{}, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	rc, err := s.opts.Submissions.ReviewContext(ctx, tx, id)
	if err != nil {
		return domain.ReviewContext{}, err
	}
	authors, err := s.opts.Submissions.ProcessLogAuthors(ctx, tx, id)
	if err != nil {
		return domain.ReviewContext{}, err
	}
	authorSet := make(map[uuid.UUID]struct{}, len(authors))
	for _, a := range authors {
		authorSet[a] = struct{}{}
	}
	contributors := []uuid.UUID{rc.StudentID}
	seen := map[uuid.UUID]struct{}{rc.StudentID: {}}
	if rc.TeamID != nil {
		members, err := s.opts.Submissions.TeamMemberIDs(ctx, tx, *rc.TeamID)
		if err != nil {
			return domain.ReviewContext{}, err
		}
		for _, member := range members {
			if _, ok := authorSet[member]; !ok {
				continue
			}
			if _, dup := seen[member]; dup {
				continue
			}
			seen[member] = struct{}{}
			contributors = append(contributors, member)
		}
	}
	rc.Contributors = contributors
	return rc, nil
}

// ReviewArtifacts lists the submission's artifact links for the reviewer
// detail view. Authorization happens in the verify module first.
func (s *Service) ReviewArtifacts(ctx context.Context, tx db.Tx, submissionID uuid.UUID) ([]domain.Artifact, error) {
	if s.opts.Submissions == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	return s.opts.Submissions.ListArtifacts(ctx, tx, submissionID)
}

// ReviewProcessLog returns the submission's process log for the reviewer
// detail view, oldest first, capped at limit entries.
func (s *Service) ReviewProcessLog(ctx context.Context, tx db.Tx, submissionID uuid.UUID, limit int) ([]domain.ProcessLogEntry, error) {
	if s.opts.ProcessLog == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "the process log is not configured", nil)
	}
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	return s.opts.ProcessLog.ListProcessLog(ctx, tx, submissionID, nil, uuid.Nil, int32(limit)) // #nosec G115 -- limit is 1..200
}

// MarkReviewed moves an in_review submission to verified or needs_revision.
func (s *Service) MarkReviewed(ctx context.Context, tx db.Tx, id uuid.UUID, state string) (bool, error) {
	if s.opts.Submissions == nil {
		return false, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	if state != string(domain.SubmissionVerified) && state != string(domain.SubmissionNeedsRevision) {
		return false, fmt.Errorf("mission: invalid review state %q", state)
	}
	return s.opts.Submissions.MarkReviewed(ctx, tx, id, state)
}

// AwaitingReview lists submissions in submitted state for the sweep retry.
func (s *Service) AwaitingReview(ctx context.Context, tx db.Tx, limit int) ([]domain.SubmissionInfo, error) {
	if s.opts.Submissions == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "submissions are not configured", nil)
	}
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	return s.opts.Submissions.AwaitingReview(ctx, tx, limit)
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
