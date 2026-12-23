package http

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/app"
	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeClock struct{ now time.Time }

func (c fakeClock) Now() time.Time { return c.now }

type fakeStore struct {
	reviewer domain.Reviewer
	max      int
	err      error
}

func (f *fakeStore) UpsertReviewerSettings(_ context.Context, _ db.Tx, r domain.Reviewer) (domain.Reviewer, error) {
	if f.err != nil {
		return domain.Reviewer{}, f.err
	}
	f.reviewer = r
	return r, nil
}

func (f *fakeStore) UpsertCapacityForReviewer(_ context.Context, _ db.Tx, _ uuid.UUID, _ time.Time, weeklyCap int) error {
	f.max = weeklyCap
	return f.err
}

func (f *fakeStore) EnsureCapacityForWeek(context.Context, db.Tx, time.Time) (int64, error) {
	return 0, nil
}

func (f *fakeStore) LockSubmission(context.Context, db.Tx, uuid.UUID) error { return nil }

func (f *fakeStore) ActiveAssignments(context.Context, db.Tx, uuid.UUID) ([]domain.Assignment, error) {
	return nil, nil
}

func (f *fakeStore) EnsurePeerReviewer(context.Context, db.Tx, uuid.UUID) (domain.Reviewer, error) {
	return domain.Reviewer{}, nil
}

func (f *fakeStore) EnsureCapacityForReviewer(context.Context, db.Tx, uuid.UUID, time.Time, int) error {
	return nil
}

func (f *fakeStore) PeerReviews(context.Context, db.Tx, uuid.UUID) ([]domain.Review, error) {
	return nil, nil
}

func (f *fakeStore) Candidates(context.Context, db.Tx, time.Time, []uuid.UUID) ([]domain.Candidate, error) {
	return nil, nil
}

func (f *fakeStore) ClaimCapacity(context.Context, db.Tx, uuid.UUID, time.Time) (bool, error) {
	return false, nil
}

func (f *fakeStore) ReleaseCapacity(context.Context, db.Tx, uuid.UUID, time.Time) error {
	return nil
}

func (f *fakeStore) InsertAssignment(context.Context, db.Tx, domain.Assignment) (domain.Assignment, error) {
	return domain.Assignment{}, nil
}

func (f *fakeStore) ExpireOverdue(context.Context, db.Tx, time.Time) ([]domain.Assignment, error) {
	return nil, nil
}

func (f *fakeStore) HasReviewedSubmissions(context.Context, db.Tx, uuid.UUID, []uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeStore) ActiveAssignmentForReviewer(context.Context, db.Tx, uuid.UUID, uuid.UUID) (domain.Assignment, bool, error) {
	return domain.Assignment{}, false, nil
}

func (f *fakeStore) ReviewExists(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeStore) InsertReview(context.Context, db.Tx, domain.Review) (domain.Review, error) {
	return domain.Review{}, nil
}

func (f *fakeStore) CompleteAssignment(context.Context, db.Tx, uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeStore) ListAssignments(context.Context, db.Tx, uuid.UUID, domain.AssignmentState, *time.Time, uuid.UUID, int32) ([]domain.Assignment, error) {
	return nil, nil
}

func (f *fakeStore) AssignmentByIDForReviewer(context.Context, db.Tx, uuid.UUID, uuid.UUID) (domain.Assignment, bool, error) {
	return domain.Assignment{}, false, nil
}

func newHandler(store *fakeStore) *Handler {
	svc := app.New(app.Deps{
		Tx:    fakeTx{},
		Store: store,
		Clock: fakeClock{now: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)},
	})
	return New(nil, svc)
}

func callerCtx(userID uuid.UUID) context.Context {
	return auth.WithPrincipal(context.Background(), auth.Principal{UserID: userID})
}

func TestPutReviewerSettingsStoresAndReturnsSettings(t *testing.T) {
	store := &fakeStore{}
	h := newHandler(store)
	uid, skill := uuid.New(), uuid.New()
	body := apigen.PutReviewerSettingsJSONRequestBody{
		WeeklyCap: 8,
		SkillIds:  []uuid.UUID{skill, skill},
	}
	resp, err := h.PutReviewerSettings(callerCtx(uid), apigen.PutReviewerSettingsRequestObject{Body: &body})
	if err != nil {
		t.Fatal(err)
	}
	ok, isOK := resp.(apigen.PutReviewerSettings200JSONResponse)
	if !isOK {
		t.Fatalf("response = %T, want 200 JSON", resp)
	}
	if ok.WeeklyCap != 8 || len(ok.SkillIds) != 1 || ok.SkillIds[0] != skill {
		t.Fatalf("response = %+v", ok)
	}
	if store.reviewer.UserID != uid || store.reviewer.WeeklyCap != 8 || len(store.reviewer.SkillIDs) != 1 {
		t.Fatalf("stored reviewer = %+v", store.reviewer)
	}
	if store.max != 8 {
		t.Fatalf("capacity max = %d, want 8", store.max)
	}
}

func TestPutReviewerSettingsRequiresCaller(t *testing.T) {
	h := newHandler(&fakeStore{})
	body := apigen.PutReviewerSettingsJSONRequestBody{WeeklyCap: 5, SkillIds: []uuid.UUID{}}
	_, err := h.PutReviewerSettings(context.Background(), apigen.PutReviewerSettingsRequestObject{Body: &body})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindUnauthorized {
		t.Fatalf("err = %v, want unauthorized", err)
	}
}

func TestPutReviewerSettingsRequiresBody(t *testing.T) {
	h := newHandler(&fakeStore{})
	_, err := h.PutReviewerSettings(callerCtx(uuid.New()), apigen.PutReviewerSettingsRequestObject{})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation {
		t.Fatalf("err = %v, want validation", err)
	}
}

func TestSubmitReviewRequiresCaller(t *testing.T) {
	h := newHandler(&fakeStore{})
	body := apigen.SubmitReviewJSONRequestBody{RubricId: uuid.New(), Scores: []apigen.ReviewScore{{CriterionKey: "design", Score: 2}}, Verdict: apigen.ReviewInputVerdictVerified}
	_, err := h.SubmitReview(context.Background(), apigen.SubmitReviewRequestObject{Id: uuid.New(), Body: &body})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindUnauthorized {
		t.Fatalf("err = %v, want unauthorized", err)
	}
}

func TestSubmitReviewRequiresBody(t *testing.T) {
	h := newHandler(&fakeStore{})
	_, err := h.SubmitReview(callerCtx(uuid.New()), apigen.SubmitReviewRequestObject{Id: uuid.New()})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation {
		t.Fatalf("err = %v, want validation", err)
	}
}

func TestPutReviewerSettingsRejectsBadCap(t *testing.T) {
	h := newHandler(&fakeStore{})
	body := apigen.PutReviewerSettingsJSONRequestBody{WeeklyCap: 51, SkillIds: []uuid.UUID{}}
	_, err := h.PutReviewerSettings(callerCtx(uuid.New()), apigen.PutReviewerSettingsRequestObject{Body: &body})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation {
		t.Fatalf("err = %v, want validation", err)
	}
}

func TestListReviewerQueueRequiresCaller(t *testing.T) {
	h := newHandler(&fakeStore{})
	_, err := h.ListReviewerQueue(context.Background(), apigen.ListReviewerQueueRequestObject{})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindUnauthorized {
		t.Fatalf("err = %v, want unauthorized", err)
	}
}

func TestGetReviewerAssignmentRequiresCaller(t *testing.T) {
	h := newHandler(&fakeStore{})
	_, err := h.GetReviewerAssignment(context.Background(), apigen.GetReviewerAssignmentRequestObject{Id: uuid.New()})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindUnauthorized {
		t.Fatalf("err = %v, want unauthorized", err)
	}
}
