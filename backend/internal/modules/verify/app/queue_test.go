package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type queueRepo struct {
	*fakeRepo
	assignments []domain.Assignment
	byID        map[uuid.UUID]domain.Assignment
}

func newQueueRepo() *queueRepo {
	return &queueRepo{fakeRepo: newFakeRepo(), byID: map[uuid.UUID]domain.Assignment{}}
}

func (r *queueRepo) ListAssignments(_ context.Context, _ db.Tx, reviewerID uuid.UUID, state domain.AssignmentState, afterDueAt *time.Time, afterID uuid.UUID, limit int32) ([]domain.Assignment, error) {
	out := make([]domain.Assignment, 0, len(r.assignments))
	for _, a := range r.assignments {
		if a.ReviewerID != reviewerID || a.State != state {
			continue
		}
		if afterDueAt != nil {
			if a.DueAt.Before(*afterDueAt) {
				continue
			}
			if a.DueAt.Equal(*afterDueAt) && a.ID.String() <= afterID.String() {
				continue
			}
		}
		out = append(out, a)
		if len(out) == int(limit) {
			break
		}
	}
	return out, nil
}

func (r *queueRepo) AssignmentByIDForReviewer(_ context.Context, _ db.Tx, assignmentID, reviewerID uuid.UUID) (domain.Assignment, bool, error) {
	a, ok := r.byID[assignmentID]
	if !ok || a.ReviewerID != reviewerID {
		return domain.Assignment{}, false, nil
	}
	return a, true, nil
}

type queueMission struct {
	contexts  map[uuid.UUID]domain.ReviewContext
	logs      []domain.ProcessLogEntry
	artifacts []domain.Artifact
}

func (m *queueMission) ReviewContext(_ context.Context, _ db.Tx, submissionID uuid.UUID) (domain.ReviewContext, error) {
	rc, ok := m.contexts[submissionID]
	if !ok {
		return domain.ReviewContext{}, domain.ErrSubmissionNotFound
	}
	return rc, nil
}

func (m *queueMission) MarkReviewed(context.Context, db.Tx, uuid.UUID, string) (bool, error) {
	return true, nil
}

func (m *queueMission) ReviewArtifacts(context.Context, db.Tx, uuid.UUID) ([]domain.Artifact, error) {
	return m.artifacts, nil
}

func (m *queueMission) ReviewProcessLog(context.Context, db.Tx, uuid.UUID, int) ([]domain.ProcessLogEntry, error) {
	return m.logs, nil
}

type queueRubrics struct{ rubric domain.Rubric }

func (r queueRubrics) GetRubric(context.Context, uuid.UUID) (domain.Rubric, error) {
	if r.rubric.ID == uuid.Nil {
		return domain.Rubric{}, domain.ErrRubricNotFound
	}
	return r.rubric, nil
}

type fakeSnapshotLinker struct {
	url     string
	expires time.Time
	err     error
}

func (l fakeSnapshotLinker) SnapshotURL(context.Context, string) (string, time.Time, error) {
	return l.url, l.expires, l.err
}

func newQueueService(repo *queueRepo, mission *queueMission, rubrics RubricReader, linker SnapshotLinker) *Service {
	return New(Deps{
		Tx:            fakeTx{},
		Store:         repo,
		ReviewMission: mission,
		Rubrics:       rubrics,
		Snapshots:     linker,
		Clock:         fakeClock{now: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)},
		IDs:           &seqIDs{},
	})
}

func TestListReviewerQueuePagesByDueAt(t *testing.T) {
	repo := newQueueRepo()
	reviewer := uuid.New()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	sub1, sub2 := uuid.New(), uuid.New()
	missionID := uuid.New()
	first := domain.Assignment{ID: uuid.New(), SubmissionID: sub1, ReviewerID: reviewer, ReviewerKind: domain.KindMentor, State: domain.AssignmentAssigned, AssignedAt: now, DueAt: now.Add(24 * time.Hour)}
	second := domain.Assignment{ID: uuid.New(), SubmissionID: sub2, ReviewerID: reviewer, ReviewerKind: domain.KindMentor, State: domain.AssignmentAssigned, AssignedAt: now, DueAt: now.Add(48 * time.Hour)}
	repo.assignments = []domain.Assignment{first, second}
	mission := &queueMission{contexts: map[uuid.UUID]domain.ReviewContext{
		sub1: {SubmissionID: sub1, MissionID: missionID, MissionTitle: "First", State: "in_review", Attempt: 1, Difficulty: 2},
		sub2: {SubmissionID: sub2, MissionID: missionID, MissionTitle: "Second", State: "in_review", Attempt: 1, Difficulty: 1},
	}}
	svc := newQueueService(repo, mission, queueRubrics{}, nil)

	page, err := svc.ListReviewerQueue(context.Background(), reviewer, "", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != first.ID || page.Items[0].MissionTitle != "First" {
		t.Fatalf("first page = %+v", page.Items)
	}
	if page.NextCursor == nil {
		t.Fatal("first page has no next cursor")
	}
	next, err := svc.ListReviewerQueue(context.Background(), reviewer, "assigned", *page.NextCursor, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(next.Items) != 1 || next.Items[0].ID != second.ID {
		t.Fatalf("second page = %+v", next.Items)
	}
	if next.NextCursor != nil {
		t.Fatalf("last page cursor = %v, want nil", next.NextCursor)
	}
	_, err = svc.ListReviewerQueue(context.Background(), reviewer, "bogus", "", 1)
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation {
		t.Fatalf("err = %v, want validation", err)
	}
}

func TestGetReviewerAssignmentReturnsSnapshotLogAndRubric(t *testing.T) {
	repo := newQueueRepo()
	reviewer := uuid.New()
	now := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	subID, missionID := uuid.New(), uuid.New()
	assignment := domain.Assignment{ID: uuid.New(), SubmissionID: subID, ReviewerID: reviewer, ReviewerKind: domain.KindMentor, State: domain.AssignmentAssigned, AssignedAt: now, DueAt: now.Add(24 * time.Hour)}
	repo.byID[assignment.ID] = assignment
	snapKey := "snapshots/s/c.tar.gz"
	summary := "built it"
	mission := &queueMission{
		contexts: map[uuid.UUID]domain.ReviewContext{
			subID: {
				SubmissionID: subID, MissionID: missionID, MissionTitle: "Mission", StudentID: uuid.New(),
				Attempt: 1, State: "in_review", Summary: &summary, SnapshotKey: &snapKey,
				RubricID: uuid.New(), Difficulty: 2,
			},
		},
		artifacts: []domain.Artifact{{MediaID: uuid.New(), DeliverableKey: "repo"}},
		logs: []domain.ProcessLogEntry{{
			ID: uuid.New(), SubmissionID: subID, AuthorID: uuid.New(), ClientID: uuid.New(),
			Kind: "note", Text: "decided", CreatedAt: now,
		}},
	}
	rubric := domain.Rubric{
		ID: mission.contexts[subID].RubricID, Slug: "r", Version: 1,
		Title: map[string]string{"ar": "عنوان", "en": "Title"}, Status: "published",
		Criteria: []domain.RubricCriterion{{
			Key: "design", Label: map[string]string{"ar": "تصميم", "en": "Design"},
			SkillID: uuid.New(), Weight: 3,
			Levels: []domain.RubricLevel{{Score: 2, Description: map[string]string{"en": "Good"}}},
		}},
	}
	expires := now.Add(time.Hour)
	svc := newQueueService(repo, mission, queueRubrics{rubric: rubric}, fakeSnapshotLinker{url: "https://example.test/snap", expires: expires})

	got, err := svc.GetReviewerAssignment(context.Background(), reviewer, assignment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != assignment.ID || got.MissionTitle != "Mission" || got.Snapshot.SnapshotKey == nil || *got.Snapshot.SnapshotKey != snapKey {
		t.Fatalf("detail = %+v", got)
	}
	if got.Snapshot.SnapshotURL == nil || *got.Snapshot.SnapshotURL != "https://example.test/snap" {
		t.Fatalf("snapshot url = %v", got.Snapshot.SnapshotURL)
	}
	if len(got.Snapshot.Artifacts) != 1 || len(got.ProcessLog) != 1 || got.ProcessLog[0].Text != "decided" {
		t.Fatalf("snapshot/log = %+v %+v", got.Snapshot.Artifacts, got.ProcessLog)
	}
	if len(got.Rubric.Criteria) != 1 || got.Rubric.Criteria[0].Label["en"] != "Design" {
		t.Fatalf("rubric = %+v", got.Rubric)
	}

	_, err = svc.GetReviewerAssignment(context.Background(), uuid.New(), assignment.ID)
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindNotFound {
		t.Fatalf("not-owner err = %v, want not found", err)
	}
}
