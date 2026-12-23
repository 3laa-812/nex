package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// ReviewerQueuePage is one page of the caller's assignments.
type ReviewerQueuePage struct {
	Items      []domain.ReviewerQueueItem
	NextCursor *string
}

// ListReviewerQueue returns the caller's assignments, oldest due first. state
// defaults to assigned; the cursor is a keyset over (due_at, id).
func (s *Service) ListReviewerQueue(ctx context.Context, reviewerID uuid.UUID, rawState, rawCursor string, limit int) (ReviewerQueuePage, error) {
	if reviewerID == uuid.Nil {
		return ReviewerQueuePage{}, errNotConfigured
	}
	if s.tx == nil || s.store == nil || s.reviewMission == nil {
		return ReviewerQueuePage{}, errNotConfigured
	}
	state, err := domain.ParseAssignmentState(rawState)
	if err != nil {
		return ReviewerQueuePage{}, Translate(err)
	}
	limit = httpx.NormalizeLimit(limit)
	var key domain.ReviewerQueueKey
	if rawCursor != "" {
		if err := httpx.DecodeCursor(rawCursor, &key); err != nil {
			return ReviewerQueuePage{}, err
		}
	}
	var afterDueAt *time.Time
	var afterID uuid.UUID
	if key.DueAt != "" {
		t, err := time.Parse(time.RFC3339Nano, key.DueAt)
		if err != nil {
			return ReviewerQueuePage{}, Translate(domain.ErrAssignmentStateInvalid)
		}
		afterDueAt = &t
	}
	if key.ID != "" {
		parsed, err := uuid.Parse(key.ID)
		if err != nil {
			return ReviewerQueuePage{}, Translate(domain.ErrAssignmentStateInvalid)
		}
		afterID = parsed
	}

	var page ReviewerQueuePage
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		assignments, err := s.store.ListAssignments(ctx, tx, reviewerID, state, afterDueAt, afterID, int32(limit+1)) // #nosec G115 -- limit is 1..100
		if err != nil {
			return err
		}
		items := assignments
		if len(items) > limit {
			items = items[:limit]
			last := items[len(items)-1]
			raw, err := httpx.EncodeCursor(domain.ReviewerQueueKey{
				DueAt: last.DueAt.UTC().Format(time.RFC3339Nano),
				ID:    last.ID.String(),
			})
			if err != nil {
				return err
			}
			page.NextCursor = &raw
		}
		out := make([]domain.ReviewerQueueItem, 0, len(items))
		for _, a := range items {
			rc, err := s.reviewMission.ReviewContext(ctx, tx, a.SubmissionID)
			if err != nil {
				return err
			}
			out = append(out, domain.ReviewerQueueItem{
				ID:              a.ID,
				SubmissionID:    a.SubmissionID,
				MissionID:       rc.MissionID,
				MissionTitle:    rc.MissionTitle,
				State:           a.State,
				ReviewerKind:    a.ReviewerKind,
				AssignedAt:      a.AssignedAt,
				DueAt:           a.DueAt,
				SubmissionState: rc.State,
				Attempt:         rc.Attempt,
				Difficulty:      rc.Difficulty,
			})
		}
		page.Items = out
		return nil
	})
	if err != nil {
		return ReviewerQueuePage{}, Translate(err)
	}
	return page, nil
}

// GetReviewerAssignment returns one assignment with its submission snapshot,
// process log and rubric. The caller must own the assignment.
func (s *Service) GetReviewerAssignment(ctx context.Context, reviewerID, assignmentID uuid.UUID) (domain.ReviewerAssignmentDetail, error) {
	if reviewerID == uuid.Nil {
		return domain.ReviewerAssignmentDetail{}, errNotConfigured
	}
	if assignmentID == uuid.Nil {
		return domain.ReviewerAssignmentDetail{}, Translate(domain.ErrAssignmentNotFound)
	}
	if s.tx == nil || s.store == nil || s.reviewMission == nil || s.rubrics == nil {
		return domain.ReviewerAssignmentDetail{}, errNotConfigured
	}

	var out domain.ReviewerAssignmentDetail
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		a, ok, err := s.store.AssignmentByIDForReviewer(ctx, tx, assignmentID, reviewerID)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrAssignmentNotFound
		}
		rc, err := s.reviewMission.ReviewContext(ctx, tx, a.SubmissionID)
		if err != nil {
			return err
		}
		rubric, err := s.rubrics.GetRubric(ctx, rc.RubricID)
		if err != nil {
			return err
		}
		logEntries, err := s.reviewMission.ReviewProcessLog(ctx, tx, a.SubmissionID, 200)
		if err != nil {
			return err
		}
		artifacts, err := s.reviewMission.ReviewArtifacts(ctx, tx, a.SubmissionID)
		if err != nil {
			return err
		}

		snapshot := domain.Snapshot{
			SubmissionID: a.SubmissionID,
			MissionID:    rc.MissionID,
			TeamID:       rc.TeamID,
			SubmittedBy:  rc.StudentID,
			State:        rc.State,
			Summary:      rc.Summary,
			RepoURL:      rc.RepoURL,
			CommitSHA:    rc.CommitSHA,
			SnapshotKey:  rc.SnapshotKey,
			Attempt:      rc.Attempt,
			SubmittedAt:  rc.SubmittedAt,
			Artifacts:    artifacts,
		}
		if rc.SnapshotKey != nil && *rc.SnapshotKey != "" && s.snapshots != nil {
			url, expires, err := s.snapshots.SnapshotURL(ctx, *rc.SnapshotKey)
			if err != nil {
				return err
			}
			snapshot.SnapshotURL = &url
			snapshot.SnapshotURLExpiresAt = &expires
		}

		out = domain.ReviewerAssignmentDetail{
			ID:              a.ID,
			SubmissionID:    a.SubmissionID,
			MissionID:       rc.MissionID,
			MissionTitle:    rc.MissionTitle,
			State:           a.State,
			ReviewerKind:    a.ReviewerKind,
			AssignedAt:      a.AssignedAt,
			DueAt:           a.DueAt,
			SubmissionState: rc.State,
			Attempt:         rc.Attempt,
			Difficulty:      rc.Difficulty,
			Snapshot:        snapshot,
			ProcessLog:      logEntries,
			Rubric:          rubric,
		}
		return nil
	})
	if err != nil {
		return domain.ReviewerAssignmentDetail{}, Translate(err)
	}
	return out, nil
}
