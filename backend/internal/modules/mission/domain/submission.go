package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SubmissionState is a mission.submissions.state value.
type SubmissionState string

// Submission states the check constraint allows.
const (
	SubmissionSubmitted     SubmissionState = "submitted"
	SubmissionInReview      SubmissionState = "in_review"
	SubmissionVerified      SubmissionState = "verified"
	SubmissionNeedsRevision SubmissionState = "needs_revision"
	SubmissionDraft         SubmissionState = "draft"
)

// Submission limits from the design (05-domain-rules §6 and the constant table).
const (
	// MaxAttempts caps resubmissions per mission.
	MaxAttempts = 3
	// MaxSubmissionBytes caps the files one submission links (100 MB).
	MaxSubmissionBytes int64 = 100 << 20
	// MaxSummary is the summary length cap.
	MaxSummary = 2000
)

// SnapshotContentType is the type of the stored repository archive.
const SnapshotContentType = "application/gzip"

// SnapshotObjectKey is where the repository snapshot of one submission lives:
// snapshots/{submission}/{commit}.tar.gz
func SnapshotObjectKey(submissionID uuid.UUID, commitSHA string) string {
	return fmt.Sprintf("snapshots/%s/%s.tar.gz", submissionID, strings.ToLower(strings.TrimSpace(commitSHA)))
}

// Artifact links one available upload to a mission deliverable.
type Artifact struct {
	MediaID        uuid.UUID
	DeliverableKey string
}

// Submission is one attempt at a mission.
type Submission struct {
	ID          uuid.UUID
	MissionID   uuid.UUID
	TeamID      *uuid.UUID
	SubmittedBy uuid.UUID
	State       SubmissionState
	Summary     *string
	RepoURL     *string
	CommitSHA   *string
	SnapshotKey *string
	Attempt     int
	Version     int
	CreatedAt   time.Time
	SubmittedAt *time.Time
	Artifacts   []Artifact
}

// SubmissionInfo is the minimal review-facing view of a submission: the ids
// and mission skills the verify module needs for assignment.
type SubmissionInfo struct {
	ID        uuid.UUID
	MissionID uuid.UUID
	StudentID uuid.UUID
	TeamID    *uuid.UUID
	Attempt   int
	SkillIDs  []uuid.UUID
}

// ReviewContext is the submission, mission and contributor facts the review
// transaction needs. Contributors always includes the submitting student and
// adds team members with at least one process-log entry.
type ReviewContext struct {
	SubmissionID uuid.UUID
	MissionID    uuid.UUID
	MissionTitle string
	StudentID    uuid.UUID
	TeamID       *uuid.UUID
	Attempt      int
	State        SubmissionState
	Summary      *string
	RepoURL      *string
	CommitSHA    *string
	SnapshotKey  *string
	SubmittedAt  *time.Time
	RubricID     uuid.UUID
	Difficulty   int
	SkillIDs     []uuid.UUID
	Contributors []uuid.UUID
}

// CreateInput is a submission request.
type CreateInput struct {
	MissionID uuid.UUID
	StudentID uuid.UUID
	TeamID    *uuid.UUID
	Summary   *string
	RepoURL   *string
	CommitSHA *string
	Artifacts []Artifact
}

// Errors returned by the submission rules and the store.
var (
	ErrSubmissionNotFound  = errors.New("mission: submission not found")
	ErrNotEnrolled         = errors.New("mission: not enrolled")
	ErrSubmissionForbidden = errors.New("mission: submission belongs to another student")
	ErrSummaryTooLong      = errors.New("mission: summary is too long")
	ErrRepoURLInvalid      = errors.New("mission: repository url is not allowed")
	ErrCommitSHAInvalid    = errors.New("mission: commit sha is invalid")
	ErrDeliverableMissing  = errors.New("mission: a required deliverable is missing")
	ErrSubmissionTooLarge  = errors.New("mission: submission files are too large")
	ErrMediaInvalid        = errors.New("mission: an upload is not available for this submission")
	ErrAttemptLimit        = errors.New("mission: attempt limit reached")
	ErrResubmitState       = errors.New("mission: submission is not in needs_revision")
	// ErrNoRepository means the submission names no repository commit, so the
	// snapshot job has nothing to fetch and must not retry.
	ErrNoRepository = errors.New("mission: the submission has no repository commit")
)

// allowedRepoHosts is the repository allowlist (05-domain-rules §6).
var allowedRepoHosts = map[string]struct{}{
	"github.com":    {},
	"gitlab.com":    {},
	"bitbucket.org": {},
}

// ValidateSubmission checks the request against the mission deliverables and
// the submission rules that need no I/O.
func ValidateSubmission(in CreateInput, m Mission) error {
	if in.MissionID == uuid.Nil {
		return fmt.Errorf("%w: mission id is required", ErrNotFound)
	}
	if in.Summary != nil && len(strings.TrimSpace(*in.Summary)) > MaxSummary {
		return fmt.Errorf("%w: %d characters", ErrSummaryTooLong, len(*in.Summary))
	}
	if in.RepoURL != nil && strings.TrimSpace(*in.RepoURL) != "" {
		if _, err := RepoHost(*in.RepoURL); err != nil {
			return err
		}
	}
	if in.CommitSHA != nil && strings.TrimSpace(*in.CommitSHA) != "" {
		if err := ValidateCommitSHA(*in.CommitSHA); err != nil {
			return err
		}
	}

	// Artifacts must point at a declared deliverable and may not repeat a key
	// more than once per file.
	declared := make(map[string]struct{}, len(m.Deliverables))
	for _, d := range m.Deliverables {
		declared[d.Key] = struct{}{}
	}
	seen := make(map[uuid.UUID]struct{}, len(in.Artifacts))
	byKey := make(map[string]int, len(in.Artifacts))
	for _, a := range in.Artifacts {
		if a.MediaID == uuid.Nil {
			return fmt.Errorf("%w: artifact upload id is required", ErrDeliverableMissing)
		}
		if _, dup := seen[a.MediaID]; dup {
			return fmt.Errorf("%w: upload %s is listed twice", ErrDeliverableMissing, a.MediaID)
		}
		seen[a.MediaID] = struct{}{}
		if _, ok := declared[a.DeliverableKey]; !ok {
			return fmt.Errorf("%w: deliverable %q is not part of this mission", ErrDeliverableMissing, a.DeliverableKey)
		}
		byKey[a.DeliverableKey]++
	}

	for _, d := range m.Deliverables {
		if !d.Required {
			continue
		}
		switch d.Type {
		case DeliverableRepo:
			if in.RepoURL == nil || strings.TrimSpace(*in.RepoURL) == "" {
				return fmt.Errorf("%w: %s needs a repository url", ErrDeliverableMissing, d.Key)
			}
			if in.CommitSHA == nil || strings.TrimSpace(*in.CommitSHA) == "" {
				return fmt.Errorf("%w: %s needs a commit sha", ErrDeliverableMissing, d.Key)
			}
		case DeliverableDocument, DeliverableDemo, DeliverableFile:
			if byKey[d.Key] == 0 {
				return fmt.Errorf("%w: %s has no upload", ErrDeliverableMissing, d.Key)
			}
		}
	}
	return nil
}

// RepoHost returns the lower-case host of a repository URL and proves it is on
// the allowlist.
func RepoHost(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrRepoURLInvalid, err.Error())
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%w: %q needs an http or https scheme", ErrRepoURLInvalid, raw)
	}
	host := strings.ToLower(u.Hostname())
	if _, ok := allowedRepoHosts[host]; !ok {
		return "", fmt.Errorf("%w: %q is not one of github.com, gitlab.com, bitbucket.org", ErrRepoURLInvalid, host)
	}
	return host, nil
}

// ValidateCommitSHA checks a commit sha of 7 to 40 hex characters.
func ValidateCommitSHA(sha string) error {
	sha = strings.TrimSpace(sha)
	if len(sha) < 7 || len(sha) > 40 {
		return fmt.Errorf("%w: %q must have 7 to 40 characters", ErrCommitSHAInvalid, sha)
	}
	for _, r := range sha {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':
		default:
			return fmt.Errorf("%w: %q is not hex", ErrCommitSHAInvalid, sha)
		}
	}
	return nil
}

// CanResubmit checks the resubmit rules: only a submission that needs revision,
// and only while attempts remain.
func (s Submission) CanResubmit() error {
	if s.State != SubmissionNeedsRevision {
		return fmt.Errorf("%w: state is %s", ErrResubmitState, s.State)
	}
	if s.Attempt >= MaxAttempts {
		return fmt.Errorf("%w: %d of %d used", ErrAttemptLimit, s.Attempt, MaxAttempts)
	}
	return nil
}
