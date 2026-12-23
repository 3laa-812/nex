package app

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// ErrNotConfigured is returned when a use case runs without its dependencies.
var errNotConfigured = apperr.Wrap(apperr.KindInternal, "internal_error", "verify is not configured", nil)

// AssignSubmission selects a reviewer for one submission and claims capacity.
// It runs inside the caller's transaction (the verify.assign consumer and the
// sweep both pass their transaction) and is safe to replay:
//
//   - an advisory lock per submission serialises parallel assignment attempts;
//   - an existing active assignment makes the call a no-op;
//   - capacity is claimed with a guarded UPDATE inside each candidate's loop,
//     so parallel assignments for different submissions never exceed a
//     reviewer's weekly cap;
//   - when no mentor or company reviewer can take the submission, two
//     distinct eligible peers (verified evidence at level 2 or more) are
//     claimed together;
//   - if no candidate can claim capacity the submission stays submitted and
//     review.unassigned is emitted for the sweep to retry.
func (s *Service) AssignSubmission(ctx context.Context, tx db.Tx, in SubmissionInfo) error {
	_, err := s.assignInTx(ctx, tx, in)
	return err
}

func (s *Service) assignInTx(ctx context.Context, tx db.Tx, in SubmissionInfo) (bool, error) {
	if s.store == nil || s.mission == nil {
		return false, errNotConfigured
	}
	if in.ID == uuid.Nil || in.MissionID == uuid.Nil || in.StudentID == uuid.Nil {
		return false, apperr.BadRequest("assignment needs a submission, mission and student id")
	}
	if err := s.store.LockSubmission(ctx, tx, in.ID); err != nil {
		return false, err
	}
	active, err := s.store.ActiveAssignments(ctx, tx, in.ID)
	if err != nil {
		return false, err
	}
	activePeers := make([]domain.Assignment, 0, len(active))
	for _, a := range active {
		if a.ReviewerKind != domain.KindPeer {
			// A mentor or company review is final with one reviewer.
			return false, nil
		}
		activePeers = append(activePeers, a)
	}
	if len(activePeers) >= domain.PeerReviewCount {
		return false, nil
	}

	now := s.now()
	weekStart := domain.WeekStart(now)
	if _, err := s.store.EnsureCapacityForWeek(ctx, tx, weekStart); err != nil {
		return false, err
	}

	exclude := map[uuid.UUID]struct{}{in.StudentID: {}}
	if in.TeamID != nil {
		members, err := s.mission.TeamMembers(ctx, tx, *in.TeamID)
		if err != nil {
			return false, err
		}
		for _, id := range members {
			exclude[id] = struct{}{}
		}
	}
	previous, err := s.mission.PreviousSubmissionIDs(ctx, tx, in.MissionID, in.StudentID, in.ID)
	if err != nil {
		return false, err
	}
	peerReviews, err := s.store.PeerReviews(ctx, tx, in.ID)
	if err != nil {
		return false, err
	}

	// A peer pair that disagrees is escalated to a mentor. The disagreement
	// stays in the ledger, so a retry or sweep keeps requesting a mentor.
	if domain.PeerReviewsDisagree(peerReviews) {
		assigned, err := s.assignPrimary(ctx, tx, in, now, weekStart, exclude, previous)
		if err != nil {
			return false, err
		}
		if assigned {
			return true, nil
		}
		if err := s.appendReviewUnassigned(ctx, tx, in.ID, now); err != nil {
			return false, err
		}
		return false, nil
	}

	totalPeers := len(activePeers) + len(peerReviews)
	if totalPeers > 0 {
		// A peer review is already in progress or one peer already reviewed.
		// Add the missing peer(s) only; never switch an ongoing peer path to a
		// mentor unless the two peers disagree.
		need := domain.PeerReviewCount - totalPeers
		transition := len(activePeers) == 0
		assigned, err := s.assignPeers(ctx, tx, in, now, weekStart, exclude, previous, activePeers, peerReviews, need, transition)
		if err != nil {
			return false, err
		}
		if assigned {
			return true, nil
		}
		if err := s.appendReviewUnassigned(ctx, tx, in.ID, now); err != nil {
			return false, err
		}
		return false, nil
	}

	// Normal path: a mentor or company reviewer first.
	assigned, err := s.assignPrimary(ctx, tx, in, now, weekStart, exclude, previous)
	if err != nil {
		return false, err
	}
	if assigned {
		return true, nil
	}
	// Peer fallback: two distinct eligible peers.
	assigned, err = s.assignPeers(ctx, tx, in, now, weekStart, exclude, previous, nil, nil, domain.PeerReviewCount, true)
	if err != nil {
		return false, err
	}
	if assigned {
		return true, nil
	}

	if err := s.appendReviewUnassigned(ctx, tx, in.ID, now); err != nil {
		return false, err
	}
	return false, nil
}

func (s *Service) assignPrimary(ctx context.Context, tx db.Tx, in SubmissionInfo, now, weekStart time.Time, exclude map[uuid.UUID]struct{}, previous []uuid.UUID) (bool, error) {
	candidates, err := s.store.Candidates(ctx, tx, weekStart, in.SkillIDs)
	if err != nil {
		return false, err
	}
	nonPeer := make([]domain.Candidate, 0, len(candidates))
	for _, c := range candidates {
		if c.Kind == domain.KindPeer {
			continue
		}
		nonPeer = append(nonPeer, c)
	}
	ordered := domain.OrderCandidates(nonPeer, exclude)
	for _, c := range ordered {
		conflict, err := s.reviewerConflict(ctx, tx, c.UserID, in.StudentID, previous, now)
		if err != nil {
			return false, err
		}
		if conflict {
			continue
		}
		claimed, err := s.store.ClaimCapacity(ctx, tx, c.UserID, weekStart)
		if err != nil {
			return false, err
		}
		if !claimed {
			continue
		}
		assignment := domain.Assignment{
			ID:           s.newID(),
			SubmissionID: in.ID,
			ReviewerID:   c.UserID,
			ReviewerKind: c.Kind,
			State:        domain.AssignmentAssigned,
			AssignedAt:   now,
			DueAt:        domain.DueAt(now),
		}
		stored, err := s.store.InsertAssignment(ctx, tx, assignment)
		if err != nil {
			return false, err
		}
		ok, err := s.mission.MarkInReview(ctx, tx, in.ID)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, fmt.Errorf("%w: submission %s", domain.ErrSubmissionNotReady, in.ID)
		}
		if err := s.appendReviewAssigned(ctx, tx, stored, now); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}

func (s *Service) assignPeers(ctx context.Context, tx db.Tx, in SubmissionInfo, now, weekStart time.Time, exclude map[uuid.UUID]struct{}, previous []uuid.UUID, activePeers []domain.Assignment, peerReviews []domain.Review, need int, transition bool) (bool, error) {
	if s.peers == nil || need <= 0 {
		return false, nil
	}
	skip := make(map[uuid.UUID]struct{}, len(exclude)+len(activePeers)+len(peerReviews))
	for id := range exclude {
		skip[id] = struct{}{}
	}
	for _, a := range activePeers {
		skip[a.ReviewerID] = struct{}{}
	}
	for _, r := range peerReviews {
		skip[r.ReviewerID] = struct{}{}
	}

	eligible, err := s.peers.EligiblePeers(ctx, tx, in.SkillIDs, 20)
	if err != nil {
		return false, err
	}
	claimed := make([]domain.Reviewer, 0, need)
	for _, userID := range eligible {
		if len(claimed) == need {
			break
		}
		if _, ok := skip[userID]; ok {
			continue
		}
		reviewer, err := s.store.EnsurePeerReviewer(ctx, tx, userID)
		if err != nil {
			return false, err
		}
		if reviewer.Kind != domain.KindPeer || !reviewer.Active {
			continue
		}
		conflict, err := s.reviewerConflict(ctx, tx, userID, in.StudentID, previous, now)
		if err != nil {
			return false, err
		}
		if conflict {
			continue
		}
		if err := s.store.EnsureCapacityForReviewer(ctx, tx, userID, weekStart, reviewer.WeeklyCap); err != nil {
			return false, err
		}
		ok, err := s.store.ClaimCapacity(ctx, tx, userID, weekStart)
		if err != nil {
			return false, err
		}
		if !ok {
			continue
		}
		claimed = append(claimed, reviewer)
	}
	if len(claimed) < need {
		for _, reviewer := range claimed {
			if err := s.store.ReleaseCapacity(ctx, tx, reviewer.UserID, weekStart); err != nil {
				return false, err
			}
		}
		return false, nil
	}

	stored := make([]domain.Assignment, 0, len(claimed))
	for _, reviewer := range claimed {
		assignment := domain.Assignment{
			ID:           s.newID(),
			SubmissionID: in.ID,
			ReviewerID:   reviewer.UserID,
			ReviewerKind: domain.KindPeer,
			State:        domain.AssignmentAssigned,
			AssignedAt:   now,
			DueAt:        domain.DueAt(now),
		}
		row, err := s.store.InsertAssignment(ctx, tx, assignment)
		if err != nil {
			return false, err
		}
		stored = append(stored, row)
	}
	if transition {
		ok, err := s.mission.MarkInReview(ctx, tx, in.ID)
		if err != nil {
			return false, err
		}
		if !ok {
			return false, fmt.Errorf("%w: submission %s", domain.ErrSubmissionNotReady, in.ID)
		}
	}
	for _, a := range stored {
		if err := s.appendReviewAssigned(ctx, tx, a, now); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (s *Service) reviewerConflict(ctx context.Context, tx db.Tx, reviewerID, studentID uuid.UUID, previous []uuid.UUID, now time.Time) (bool, error) {
	if len(previous) > 0 {
		reviewed, err := s.store.HasReviewedSubmissions(ctx, tx, reviewerID, previous)
		if err != nil {
			return false, err
		}
		if reviewed {
			return true, nil
		}
	}
	if s.bookings != nil {
		since := now.AddDate(0, 0, -domain.ConflictWindowDays)
		conflict, err := s.bookings.HasRecentBooking(ctx, reviewerID, studentID, since)
		if err != nil {
			return false, err
		}
		if conflict {
			return true, nil
		}
	}
	return false, nil
}

// Sweep expires overdue assignments, releases their capacity, returns the
// submission to the pool and retries assignment for every awaiting
// submission (05-domain-rules §7 step 6). It runs in one transaction; a
// failed retry rolls the batch back so the next sweep sees the same rows.
func (s *Service) Sweep(ctx context.Context) (int, error) {
	if s.tx == nil || s.store == nil || s.mission == nil {
		return 0, errNotConfigured
	}
	var assigned int
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		now := s.now()
		expired, err := s.store.ExpireOverdue(ctx, tx, now)
		if err != nil {
			return err
		}
		for _, a := range expired {
			if err := s.store.ReleaseCapacity(ctx, tx, a.ReviewerID, domain.WeekStart(a.AssignedAt)); err != nil {
				return err
			}
			if _, err := s.mission.ResetToSubmitted(ctx, tx, a.SubmissionID); err != nil {
				return err
			}
		}
		awaiting, err := s.mission.AwaitingReview(ctx, tx, 100)
		if err != nil {
			return err
		}
		for _, info := range awaiting {
			ok, err := s.assignInTx(ctx, tx, info)
			if err != nil {
				return err
			}
			if ok {
				assigned++
			}
		}
		return nil
	})
	if err != nil {
		return 0, Translate(err)
	}
	return assigned, nil
}

func (s *Service) appendReviewAssigned(ctx context.Context, tx db.Tx, a domain.Assignment, now time.Time) error {
	if s.events == nil {
		return nil
	}
	data, err := json.Marshal(map[string]any{
		"assignmentId": a.ID,
		"submissionId": a.SubmissionID,
		"reviewerId":   a.ReviewerID,
		"dueAt":        a.DueAt,
		"reviewerKind": string(a.ReviewerKind),
	})
	if err != nil {
		return fmt.Errorf("verify: encode review.assigned: %w", err)
	}
	return s.events.Append(ctx, tx, Event{
		ID:          s.newID(),
		Type:        "review.assigned",
		Version:     1,
		OccurredAt:  now,
		Aggregate:   "assignment",
		AggregateID: a.ID,
		AggVersion:  1,
		Data:        data,
	})
}

func (s *Service) appendReviewUnassigned(ctx context.Context, tx db.Tx, submissionID uuid.UUID, now time.Time) error {
	if s.events == nil {
		return nil
	}
	data, err := json.Marshal(map[string]any{"submissionId": submissionID})
	if err != nil {
		return fmt.Errorf("verify: encode review.unassigned: %w", err)
	}
	return s.events.Append(ctx, tx, Event{
		ID:          s.newID(),
		Type:        "review.unassigned",
		Version:     1,
		OccurredAt:  now,
		Aggregate:   "submission",
		AggregateID: submissionID,
		AggVersion:  1,
		Data:        data,
	})
}
