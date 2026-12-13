package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// fakeAdminRoadmaps is a roadmap store in memory.
type fakeAdminRoadmaps struct {
	rm              domain.Roadmap
	getErr          error
	created         domain.Roadmap
	replaced        domain.Roadmap
	expectedVersion int
}

func (f *fakeAdminRoadmaps) ListAdmin(context.Context, db.Tx, *domain.RoadmapStatus, *time.Time, *uuid.UUID, int32) ([]domain.Summary, error) {
	return []domain.Summary{{ID: f.rm.ID, Slug: f.rm.Slug, Status: f.rm.Status, UpdatedAt: f.rm.UpdatedAt}}, nil
}

func (f *fakeAdminRoadmaps) Get(context.Context, db.Tx, uuid.UUID) (domain.Roadmap, error) {
	if f.getErr != nil {
		return domain.Roadmap{}, f.getErr
	}
	return f.rm, nil
}

func (f *fakeAdminRoadmaps) Create(_ context.Context, _ db.Tx, rm domain.Roadmap) (domain.Roadmap, error) {
	f.created = rm
	return rm, nil
}

func (f *fakeAdminRoadmaps) Replace(_ context.Context, _ db.Tx, rm domain.Roadmap, expected int) (domain.Roadmap, error) {
	f.replaced = rm
	f.expectedVersion = expected
	return rm, nil
}

func (f *fakeAdminRoadmaps) Submit(_ context.Context, _ db.Tx, _ uuid.UUID, expected int, reviewer uuid.UUID) (domain.Roadmap, error) {
	f.expectedVersion = expected
	out := f.rm
	out.Status = domain.RoadmapReview
	out.ReviewedBy = &reviewer
	return out, nil
}

func (f *fakeAdminRoadmaps) Publish(_ context.Context, _ db.Tx, _ uuid.UUID, expected int, _ uuid.UUID, now time.Time) (domain.Roadmap, error) {
	f.expectedVersion = expected
	out := f.rm
	out.Status = domain.RoadmapPublished
	out.CurrentVersion++
	out.ReviewExpiresAt = &now
	return out, nil
}

// fakeRubrics is a rubric store in memory.
type fakeRubrics struct {
	rubric   domain.Rubric
	getErr   error
	created  domain.Rubric
	expected time.Time
}

func (f *fakeRubrics) Get(context.Context, db.Tx, uuid.UUID) (domain.Rubric, error) {
	if f.getErr != nil {
		return domain.Rubric{}, f.getErr
	}
	return f.rubric, nil
}

func (f *fakeRubrics) List(context.Context, db.Tx, *domain.RubricStatus, *time.Time, *uuid.UUID, int32) ([]domain.Rubric, error) {
	return []domain.Rubric{f.rubric}, nil
}

func (f *fakeRubrics) Create(_ context.Context, _ db.Tx, r domain.Rubric) (domain.Rubric, error) {
	f.created = r
	r.Version = 1
	return r, nil
}

func (f *fakeRubrics) Update(_ context.Context, _ db.Tx, r domain.Rubric, expected time.Time) (domain.Rubric, error) {
	f.expected = expected
	return r, nil
}

func (f *fakeRubrics) Publish(_ context.Context, _ db.Tx, _ uuid.UUID) (domain.Rubric, error) {
	out := f.rubric
	out.Status = domain.RubricPublished
	return out, nil
}

// fakeReviewers answers the mentor profile check.
type fakeReviewers struct {
	ok    bool
	err   error
	calls int
}

func (f *fakeReviewers) HasPublishedMentorProfile(context.Context, uuid.UUID) (bool, error) {
	f.calls++
	return f.ok, f.err
}

// fakeEvents records appended events.
type fakeEvents struct{ events []Event }

func (f *fakeEvents) Append(_ context.Context, _ db.Tx, e Event) error {
	f.events = append(f.events, e)
	return nil
}

// fixedIDs returns the same ids in sequence, so tests can assert them.
type fixedIDs struct{ ids []uuid.UUID }

func (f *fixedIDs) New() uuid.UUID {
	if len(f.ids) == 0 {
		return uuid.New()
	}
	id := f.ids[0]
	f.ids = f.ids[1:]
	return id
}

type fixedClock struct{ at time.Time }

func (f fixedClock) Now() time.Time { return f.at }

func adminService(t *testing.T) (*Service, *fakeAdminRoadmaps, *fakeRubrics, *fakeEvents, *fakeRoadmaps) {
	t.Helper()
	admin := &fakeAdminRoadmaps{}
	rubrics := &fakeRubrics{}
	events := &fakeEvents{}
	public := &fakeRoadmaps{}
	svc := New(Deps{
		Tx:            fakeTx{},
		Roadmaps:      public,
		AdminRoadmaps: admin,
		Rubrics:       rubrics,
		RubricWriter:  rubrics,
		Events:        events,
		Clock:         fixedClock{at: time.Date(2026, time.December, 13, 12, 0, 0, 0, time.UTC)},
		IDs:           &fixedIDs{ids: []uuid.UUID{uuid.MustParse("01930000-0000-7000-8000-0000000000aa"), uuid.MustParse("01930000-0000-7000-8000-0000000000ab")}},
	})
	return svc, admin, rubrics, events, public
}

// publishable is a reviewed roadmap that passes every publish check.
func publishable() domain.Roadmap {
	reviewer := uuid.New()
	minutes := 45
	now := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)
	return domain.Roadmap{
		ID:         uuid.New(),
		TrackID:    uuid.New(),
		Slug:       "backend-basics",
		Title:      domain.LocalizedText{AR: "الأساسيات", EN: "Basics"},
		Status:     domain.RoadmapReview,
		ReviewedBy: &reviewer,
		ReviewedAt: &now,
		Version:    3,
		Stages: []domain.Stage{{
			ID:       uuid.New(),
			Position: 1,
			Title:    domain.LocalizedText{EN: "Start"},
			Topics: []domain.Topic{{
				ID:         uuid.New(),
				Position:   1,
				Title:      domain.LocalizedText{EN: "HTTP"},
				Outcome:    domain.LocalizedText{EN: "Explain HTTP"},
				EstMinutes: &minutes,
				SkillIDs:   []uuid.UUID{uuid.New()},
			}},
		}},
	}
}

func TestCreateRoadmapFillsIDsAndSlug(t *testing.T) {
	svc, admin, _, _, _ := adminService(t)

	rm, err := svc.CreateRoadmap(context.Background(), RoadmapInput{
		TrackID: uuid.New(),
		Slug:    "  Backend-Basics ",
		Title:   domain.LocalizedText{EN: "Basics"},
		Stages: []domain.Stage{{
			Position: 1,
			Title:    domain.LocalizedText{EN: "Start"},
			Topics:   []domain.Topic{{Position: 1, Title: domain.LocalizedText{EN: "HTTP"}}},
		}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if rm.Slug != "backend-basics" {
		t.Errorf("slug = %q, want backend-basics", rm.Slug)
	}
	if admin.created.Stages[0].ID == uuid.Nil || admin.created.Stages[0].Topics[0].ID == uuid.Nil {
		t.Error("stage and topic ids were not filled")
	}
}

func TestUpdateRoadmapNeedsIfMatch(t *testing.T) {
	svc, _, _, _, _ := adminService(t)

	_, err := svc.UpdateRoadmap(context.Background(), uuid.New(), RoadmapInput{TrackID: uuid.New()}, 0)
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation {
		t.Fatalf("err = %v, want a validation error", err)
	}
}

func TestSubmitReviewRequiresPublishedMentor(t *testing.T) {
	svc, admin, _, _, _ := adminService(t)
	reviewers := &fakeReviewers{ok: false}
	svc.reviewers = reviewers
	admin.rm = publishable()
	admin.rm.Status = domain.RoadmapDraft

	_, err := svc.SubmitReview(context.Background(), admin.rm.ID, uuid.New())
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation || ae.Code != "reviewer_invalid" {
		t.Fatalf("err = %v, want 400 reviewer_invalid", err)
	}
	if admin.expectedVersion != 0 {
		t.Error("the roadmap store was written for a rejected reviewer")
	}

	reviewers.ok = true
	if _, err := svc.SubmitReview(context.Background(), admin.rm.ID, uuid.New()); err != nil {
		t.Fatalf("submit with a published mentor: %v", err)
	}
	if admin.expectedVersion != admin.rm.Version {
		t.Errorf("expected version = %d, want %d", admin.expectedVersion, admin.rm.Version)
	}
}

func TestSubmitReviewNeedsReviewerDirectory(t *testing.T) {
	svc, admin, _, _, _ := adminService(t)
	admin.rm = publishable()

	_, err := svc.SubmitReview(context.Background(), admin.rm.ID, uuid.New())
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindInternal {
		t.Fatalf("err = %v, want an internal error", err)
	}
}

func TestPublishRoadmapEmitsEventAndInvalidatesCache(t *testing.T) {
	svc, admin, _, events, public := adminService(t)
	admin.rm = publishable()
	ctx := context.Background()

	// Warm the snapshot cache first.
	if _, err := svc.Roadmap(ctx, admin.rm.ID); err != nil {
		t.Fatalf("roadmap: %v", err)
	}
	if public.calls != 1 {
		t.Fatalf("loads = %d, want 1", public.calls)
	}

	if _, err := svc.PublishRoadmap(ctx, admin.rm.ID, uuid.New()); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if len(events.events) != 1 || events.events[0].Type != "roadmap.published" {
		t.Fatalf("events = %+v, want one roadmap.published", events.events)
	}
	if events.events[0].AggVersion != admin.rm.CurrentVersion+1 {
		t.Errorf("agg version = %d, want %d", events.events[0].AggVersion, admin.rm.CurrentVersion+1)
	}

	// The publish dropped the cached snapshot, so the next read asks again.
	if _, err := svc.Roadmap(ctx, admin.rm.ID); err != nil {
		t.Fatalf("roadmap after publish: %v", err)
	}
	if public.calls != 2 {
		t.Errorf("loads = %d, want 2", public.calls)
	}
}

func TestPublishRoadmapBlocked(t *testing.T) {
	svc, admin, _, events, _ := adminService(t)
	rm := publishable()
	rm.Stages[0].Topics[0].SkillIDs = nil
	admin.rm = rm

	_, err := svc.PublishRoadmap(context.Background(), rm.ID, uuid.New())
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindConflict || ae.Code != "publish_blocked" {
		t.Fatalf("err = %v, want 409 publish_blocked", err)
	}
	if len(events.events) != 0 {
		t.Errorf("events = %d, want 0", len(events.events))
	}
}

func TestPublishRoadmapWrongState(t *testing.T) {
	svc, admin, _, _, _ := adminService(t)
	rm := publishable()
	rm.Status = domain.RoadmapDraft
	admin.rm = rm

	_, err := svc.PublishRoadmap(context.Background(), rm.ID, uuid.New())
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != "invalid_state" {
		t.Fatalf("err = %v, want 409 invalid_state", err)
	}
}

func TestCreateRubricIsValidated(t *testing.T) {
	svc, _, _, _, _ := adminService(t)

	_, err := svc.CreateRubric(context.Background(), RubricInput{
		Slug:  "Bad Slug",
		Title: domain.LocalizedText{EN: "Rubric"},
	})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation {
		t.Fatalf("err = %v, want a validation error", err)
	}
}

func TestPublishRubricBlocked(t *testing.T) {
	svc, _, rubrics, _, _ := adminService(t)
	rubrics.rubric = domain.Rubric{
		ID:     uuid.New(),
		Slug:   "work",
		Title:  domain.LocalizedText{EN: "Work"},
		Status: domain.RubricDraft,
		Criteria: []domain.Criterion{{
			Key:     "quality",
			Label:   domain.LocalizedText{EN: "Quality"},
			SkillID: uuid.New(),
			Weight:  2,
			Levels:  []domain.Level{{Score: 1, Description: domain.LocalizedText{EN: "Weak"}}},
		}},
	}

	_, err := svc.PublishRubric(context.Background(), rubrics.rubric.ID)
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Code != "publish_blocked" {
		t.Fatalf("err = %v, want 409 publish_blocked", err)
	}
}

func TestRubricUpdatePassesVersionGuard(t *testing.T) {
	svc, _, rubrics, _, _ := adminService(t)
	updated := time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC)

	if _, err := svc.UpdateRubric(context.Background(), uuid.New(), RubricInput{
		Slug:  "work",
		Title: domain.LocalizedText{EN: "Work"},
		Criteria: []domain.Criterion{{
			Key:     "quality",
			Label:   domain.LocalizedText{EN: "Quality"},
			SkillID: uuid.New(),
			Weight:  2,
		}},
	}, updated); err != nil {
		t.Fatalf("update: %v", err)
	}
	if !rubrics.expected.Equal(updated) {
		t.Errorf("expected updatedAt = %v, want %v", rubrics.expected, updated)
	}
}
