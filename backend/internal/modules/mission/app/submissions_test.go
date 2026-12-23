package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mission/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// fakeTx runs the function without a transaction. The fakes below never touch
// the tx value, which is enough to test the use-case rules.
type fakeTx struct {
	err error
}

func (f fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	if f.err != nil {
		return f.err
	}
	return fn(ctx, nil)
}

type fakeSubmissions struct {
	enrollment   domain.Enrollment
	team         domain.Team
	member       bool
	inserted     domain.Submission
	artifacts    []domain.Artifact
	stored       domain.Submission
	resubmitted  domain.Submission
	resubmitOK   bool
	err          error
	insertCalled int
}

func (f *fakeSubmissions) Enrollment(context.Context, db.Tx, uuid.UUID, uuid.UUID) (domain.Enrollment, error) {
	if f.err != nil {
		return domain.Enrollment{}, f.err
	}
	return f.enrollment, nil
}

func (f *fakeSubmissions) Team(context.Context, db.Tx, uuid.UUID) (domain.Team, error) {
	return f.team, nil
}

func (f *fakeSubmissions) IsTeamMember(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error) {
	return f.member, nil
}

func (f *fakeSubmissions) InsertSubmission(_ context.Context, _ db.Tx, s domain.Submission) (domain.Submission, error) {
	f.insertCalled++
	f.inserted = s
	return s, f.err
}

func (f *fakeSubmissions) InsertArtifact(_ context.Context, _ db.Tx, _ uuid.UUID, a domain.Artifact) error {
	f.artifacts = append(f.artifacts, a)
	return f.err
}

func (f *fakeSubmissions) GetSubmission(context.Context, db.Tx, uuid.UUID) (domain.Submission, error) {
	if f.err != nil {
		return domain.Submission{}, f.err
	}
	return f.stored, nil
}

func (f *fakeSubmissions) ListArtifacts(context.Context, db.Tx, uuid.UUID) ([]domain.Artifact, error) {
	return f.artifacts, nil
}

func (f *fakeSubmissions) Resubmit(context.Context, db.Tx, uuid.UUID) (domain.Submission, bool, error) {
	return f.resubmitted, f.resubmitOK, f.err
}

func (f *fakeSubmissions) TeamMemberIDs(context.Context, db.Tx, uuid.UUID) ([]uuid.UUID, error) {
	return nil, f.err
}

func (f *fakeSubmissions) PreviousSubmissionIDs(context.Context, db.Tx, uuid.UUID, uuid.UUID, uuid.UUID) ([]uuid.UUID, error) {
	return nil, f.err
}

func (f *fakeSubmissions) MarkInReview(context.Context, db.Tx, uuid.UUID) (bool, error) {
	return true, f.err
}

func (f *fakeSubmissions) ResetToSubmitted(context.Context, db.Tx, uuid.UUID) (bool, error) {
	return true, f.err
}

func (f *fakeSubmissions) AwaitingReview(context.Context, db.Tx, int) ([]domain.SubmissionInfo, error) {
	return nil, f.err
}

func (f *fakeSubmissions) ReviewContext(context.Context, db.Tx, uuid.UUID) (domain.ReviewContext, error) {
	return domain.ReviewContext{}, f.err
}

func (f *fakeSubmissions) ProcessLogAuthors(context.Context, db.Tx, uuid.UUID) ([]uuid.UUID, error) {
	return nil, f.err
}

func (f *fakeSubmissions) MarkReviewed(context.Context, db.Tx, uuid.UUID, string) (bool, error) {
	return true, f.err
}

type fakeMedia struct {
	total  int64
	err    error
	ids    []uuid.UUID
	owners []uuid.UUID
}

func (f *fakeMedia) Link(_ context.Context, _ db.Tx, _, ownerID uuid.UUID, ids []uuid.UUID) (int64, error) {
	f.ids = ids
	f.owners = append(f.owners, ownerID)
	return f.total, f.err
}

type fakeEvents struct {
	types []string
}

func (f *fakeEvents) Append(_ context.Context, _ db.Tx, e Event) error {
	f.types = append(f.types, e.Type)
	return nil
}

func submissionDeps(t *testing.T) (*fakeRepo, *fakeSubmissions, *fakeMedia, *fakeEvents) {
	t.Helper()
	missionID := uuid.New()
	repo := &fakeRepo{missions: []domain.Mission{{
		ID:   missionID,
		Kind: domain.KindIndividual,
		Deliverables: []domain.Deliverable{
			{Key: "demo", Type: domain.DeliverableDemo, Required: true},
		},
	}}}
	subs := &fakeSubmissions{enrollment: domain.Enrollment{MissionID: missionID}}
	return repo, subs, &fakeMedia{}, &fakeEvents{}
}

func newSubmissionService(repo Repository, subs *fakeSubmissions, media *fakeMedia, events *fakeEvents) *Service {
	return NewService(repo, Options{
		Tx:          fakeTx{},
		Submissions: subs,
		Media:       media,
		Events:      events,
		Clock:       fixedClock{},
		IDs:         uuidGen{},
	})
}

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC) }

type uuidGen struct{}

func (uuidGen) New() uuid.UUID { return uuid.New() }

func TestCreateSubmissionLinksMediaAndEmitsEvent(t *testing.T) {
	repo, subs, media, events := submissionDeps(t)
	svc := newSubmissionService(repo, subs, media, events)
	missionID := repo.missions[0].ID
	upload := uuid.New()
	media.total = 2048

	sub, err := svc.CreateSubmission(context.Background(), domain.CreateInput{
		MissionID: missionID,
		StudentID: uuid.New(),
		Artifacts: []domain.Artifact{{MediaID: upload, DeliverableKey: "demo"}},
	})
	require.NoError(t, err)
	require.Equal(t, domain.SubmissionSubmitted, sub.State)
	require.Equal(t, 1, sub.Attempt)
	require.Equal(t, []uuid.UUID{upload}, media.ids)
	require.Len(t, subs.artifacts, 1)
	require.Len(t, sub.Artifacts, 1, "the response carries the artifacts the caller sent")
	require.Equal(t, []string{"submission.created"}, events.types)
}

func TestCreateSubmissionRejectsTooLargeMediaSet(t *testing.T) {
	repo, subs, media, events := submissionDeps(t)
	svc := newSubmissionService(repo, subs, media, events)
	media.total = domain.MaxSubmissionBytes + 1

	_, err := svc.CreateSubmission(context.Background(), domain.CreateInput{
		MissionID: repo.missions[0].ID,
		StudentID: uuid.New(),
		Artifacts: []domain.Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}},
	})
	require.ErrorIs(t, err, domain.ErrSubmissionTooLarge)
	require.Empty(t, subs.artifacts, "the transaction must roll back the artifact links")
}

func TestCreateSubmissionChecksRulesBeforeTheTransaction(t *testing.T) {
	repo, subs, media, events := submissionDeps(t)
	svc := newSubmissionService(repo, subs, media, events)

	// No demo upload: the required deliverable is missing.
	_, err := svc.CreateSubmission(context.Background(), domain.CreateInput{
		MissionID: repo.missions[0].ID,
		StudentID: uuid.New(),
	})
	require.ErrorIs(t, err, domain.ErrDeliverableMissing)
	require.Zero(t, subs.insertCalled)
	require.Empty(t, media.ids)
}

func TestCreateSubmissionRequiresEnrollment(t *testing.T) {
	repo, subs, media, events := submissionDeps(t)
	subs.err = domain.ErrNotEnrolled
	svc := newSubmissionService(repo, subs, media, events)

	_, err := svc.CreateSubmission(context.Background(), domain.CreateInput{
		MissionID: repo.missions[0].ID,
		StudentID: uuid.New(),
		Artifacts: []domain.Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}},
	})
	require.ErrorIs(t, err, domain.ErrNotEnrolled)
	require.Zero(t, subs.insertCalled)
}

func TestCreateSubmissionTeamNeedsATeam(t *testing.T) {
	repo, subs, media, events := submissionDeps(t)
	repo.missions[0].Kind = domain.KindTeam
	repo.missions[0].TeamMin = 2
	svc := newSubmissionService(repo, subs, media, events)

	_, err := svc.CreateSubmission(context.Background(), domain.CreateInput{
		MissionID: repo.missions[0].ID,
		StudentID: uuid.New(),
		Artifacts: []domain.Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}},
	})
	require.ErrorIs(t, err, domain.ErrNotEnrolled)

	// With a team that is too small the submission is still blocked.
	teamID := uuid.New()
	subs.enrollment.TeamID = &teamID
	subs.member = true
	subs.team = domain.Team{ID: teamID, MemberCount: 1}
	_, err = svc.CreateSubmission(context.Background(), domain.CreateInput{
		MissionID: repo.missions[0].ID,
		StudentID: uuid.New(),
		Artifacts: []domain.Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}},
	})
	require.ErrorIs(t, err, domain.ErrNotEnrolled)

	subs.team.MemberCount = 2
	sub, err := svc.CreateSubmission(context.Background(), domain.CreateInput{
		MissionID: repo.missions[0].ID,
		StudentID: uuid.New(),
		Artifacts: []domain.Artifact{{MediaID: uuid.New(), DeliverableKey: "demo"}},
	})
	require.NoError(t, err)
	require.NotNil(t, sub.TeamID)
	require.Equal(t, teamID, *sub.TeamID)
}

func TestGetSubmissionHidesAnotherStudentsWork(t *testing.T) {
	repo, subs, media, events := submissionDeps(t)
	svc := newSubmissionService(repo, subs, media, events)
	owner := uuid.New()
	subs.stored = domain.Submission{ID: uuid.New(), SubmittedBy: owner}

	_, err := svc.GetSubmission(context.Background(), subs.stored.ID, uuid.New(), false)
	require.ErrorIs(t, err, domain.ErrSubmissionForbidden)

	// An admin reads it.
	got, err := svc.GetSubmission(context.Background(), subs.stored.ID, uuid.New(), true)
	require.NoError(t, err)
	require.Equal(t, subs.stored.ID, got.ID)
}

func TestResubmitRules(t *testing.T) {
	repo, subs, media, events := submissionDeps(t)
	svc := newSubmissionService(repo, subs, media, events)
	owner := uuid.New()

	subs.stored = domain.Submission{ID: uuid.New(), SubmittedBy: owner, State: domain.SubmissionVerified, Attempt: 1}
	_, err := svc.Resubmit(context.Background(), subs.stored.ID, owner)
	require.ErrorIs(t, err, domain.ErrResubmitState)

	subs.stored.State = domain.SubmissionNeedsRevision
	subs.stored.Attempt = domain.MaxAttempts
	_, err = svc.Resubmit(context.Background(), subs.stored.ID, owner)
	require.ErrorIs(t, err, domain.ErrAttemptLimit)

	subs.stored.Attempt = 1
	subs.resubmitOK = true
	subs.resubmitted = subs.stored
	subs.resubmitted.State = domain.SubmissionSubmitted
	subs.resubmitted.Attempt = 2
	got, err := svc.Resubmit(context.Background(), subs.stored.ID, owner)
	require.NoError(t, err)
	require.Equal(t, 2, got.Attempt)

	// A lost race returns a conflict, not a silent success.
	subs.resubmitOK = false
	_, err = svc.Resubmit(context.Background(), subs.stored.ID, owner)
	require.ErrorIs(t, err, domain.ErrResubmitState)
}

// The mission list port stays satisfied after the submission change.
var _ Repository = (*fakeRepo)(nil)
