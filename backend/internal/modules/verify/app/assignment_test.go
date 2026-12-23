package app

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeTx struct{}

func (fakeTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeClock struct{ now time.Time }

func (c fakeClock) Now() time.Time { return c.now }

type seqIDs struct{ n int }

func (s *seqIDs) New() uuid.UUID {
	s.n++
	return uuid.MustParse(fmt.Sprintf("01930000-0000-7000-8000-%012d", s.n))
}

type fakeEvents struct{ types []string }

func (f *fakeEvents) Append(_ context.Context, _ db.Tx, e Event) error {
	f.types = append(f.types, e.Type)
	return nil
}

type fakeRepo struct {
	reviewers   map[uuid.UUID]domain.Reviewer
	capacity    map[uuid.UUID]int // reviewer -> assigned
	max         map[uuid.UUID]int
	active      map[uuid.UUID]domain.Assignment
	activeList  map[uuid.UUID][]domain.Assignment
	reviews     map[uuid.UUID][]domain.Review
	assignments []domain.Assignment
	reviewed    map[uuid.UUID]map[uuid.UUID]bool // reviewer -> submission -> true
	expired     []domain.Assignment
	lockCalls   int
	ensureCalls int
	ensureWeek  time.Time
	ensureRows  int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		reviewers:  map[uuid.UUID]domain.Reviewer{},
		capacity:   map[uuid.UUID]int{},
		max:        map[uuid.UUID]int{},
		active:     map[uuid.UUID]domain.Assignment{},
		activeList: map[uuid.UUID][]domain.Assignment{},
		reviews:    map[uuid.UUID][]domain.Review{},
		reviewed:   map[uuid.UUID]map[uuid.UUID]bool{},
	}
}

func (f *fakeRepo) UpsertReviewerSettings(_ context.Context, _ db.Tx, r domain.Reviewer) (domain.Reviewer, error) {
	f.reviewers[r.UserID] = r
	return r, nil
}

func (f *fakeRepo) UpsertCapacityForReviewer(_ context.Context, _ db.Tx, reviewerID uuid.UUID, _ time.Time, weeklyCap int) error {
	f.max[reviewerID] = weeklyCap
	return nil
}

func (f *fakeRepo) EnsureCapacityForWeek(_ context.Context, _ db.Tx, weekStart time.Time) (int64, error) {
	f.ensureCalls++
	f.ensureWeek = weekStart
	return f.ensureRows, nil
}

func (f *fakeRepo) LockSubmission(_ context.Context, _ db.Tx, _ uuid.UUID) error {
	f.lockCalls++
	return nil
}

func (f *fakeRepo) ActiveAssignments(_ context.Context, _ db.Tx, submissionID uuid.UUID) ([]domain.Assignment, error) {
	if list := f.activeList[submissionID]; len(list) > 0 {
		return append([]domain.Assignment(nil), list...), nil
	}
	if a, ok := f.active[submissionID]; ok {
		return []domain.Assignment{a}, nil
	}
	return nil, nil
}

func (f *fakeRepo) EnsurePeerReviewer(_ context.Context, _ db.Tx, userID uuid.UUID) (domain.Reviewer, error) {
	if r, ok := f.reviewers[userID]; ok {
		return r, nil
	}
	r := domain.Reviewer{UserID: userID, Active: true, Kind: domain.KindPeer, WeeklyCap: 5}
	f.reviewers[userID] = r
	if f.max[userID] == 0 {
		f.max[userID] = 5
	}
	return r, nil
}

func (f *fakeRepo) EnsureCapacityForReviewer(_ context.Context, _ db.Tx, _ uuid.UUID, _ time.Time, _ int) error {
	return nil
}

func (f *fakeRepo) PeerReviews(_ context.Context, _ db.Tx, submissionID uuid.UUID) ([]domain.Review, error) {
	return append([]domain.Review(nil), f.reviews[submissionID]...), nil
}

func (f *fakeRepo) Candidates(_ context.Context, _ db.Tx, _ time.Time, _ []uuid.UUID) ([]domain.Candidate, error) {
	out := make([]domain.Candidate, 0, len(f.reviewers))
	for id, r := range f.reviewers {
		out = append(out, domain.Candidate{
			UserID:     id,
			Kind:       r.Kind,
			MaxReviews: f.max[id],
			Assigned:   f.capacity[id],
		})
	}
	return out, nil
}

func (f *fakeRepo) ClaimCapacity(_ context.Context, _ db.Tx, reviewerID uuid.UUID, _ time.Time) (bool, error) {
	if f.capacity[reviewerID] >= f.max[reviewerID] {
		return false, nil
	}
	f.capacity[reviewerID]++
	return true, nil
}

func (f *fakeRepo) ReleaseCapacity(_ context.Context, _ db.Tx, reviewerID uuid.UUID, _ time.Time) error {
	if f.capacity[reviewerID] > 0 {
		f.capacity[reviewerID]--
	}
	return nil
}

func (f *fakeRepo) InsertAssignment(_ context.Context, _ db.Tx, a domain.Assignment) (domain.Assignment, error) {
	f.assignments = append(f.assignments, a)
	f.activeList[a.SubmissionID] = append(f.activeList[a.SubmissionID], a)
	if len(f.activeList[a.SubmissionID]) == 1 {
		f.active[a.SubmissionID] = a
	}
	return a, nil
}

func (f *fakeRepo) ExpireOverdue(_ context.Context, _ db.Tx, _ time.Time) ([]domain.Assignment, error) {
	out := f.expired
	f.expired = nil
	for _, a := range out {
		delete(f.active, a.SubmissionID)
	}
	return out, nil
}

func (f *fakeRepo) HasReviewedSubmissions(_ context.Context, _ db.Tx, reviewerID uuid.UUID, submissionIDs []uuid.UUID) (bool, error) {
	m := f.reviewed[reviewerID]
	for _, id := range submissionIDs {
		if m[id] {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeRepo) ActiveAssignmentForReviewer(_ context.Context, _ db.Tx, submissionID, reviewerID uuid.UUID) (domain.Assignment, bool, error) {
	a, ok := f.active[submissionID]
	if !ok || a.ReviewerID != reviewerID {
		return domain.Assignment{}, false, nil
	}
	return a, true, nil
}

func (f *fakeRepo) ReviewExists(context.Context, db.Tx, uuid.UUID, uuid.UUID) (bool, error) {
	return false, nil
}

func (f *fakeRepo) InsertReview(context.Context, db.Tx, domain.Review) (domain.Review, error) {
	return domain.Review{}, nil
}

func (f *fakeRepo) CompleteAssignment(context.Context, db.Tx, uuid.UUID) (bool, error) {
	return true, nil
}

func (f *fakeRepo) ListAssignments(context.Context, db.Tx, uuid.UUID, domain.AssignmentState, *time.Time, uuid.UUID, int32) ([]domain.Assignment, error) {
	return nil, nil
}

func (f *fakeRepo) AssignmentByIDForReviewer(context.Context, db.Tx, uuid.UUID, uuid.UUID) (domain.Assignment, bool, error) {
	return domain.Assignment{}, false, nil
}

type fakeMission struct {
	teamMembers map[uuid.UUID][]uuid.UUID
	previous    map[uuid.UUID][]uuid.UUID // student -> previous submissions
	awaiting    []SubmissionInfo
	markOK      bool
	resetCalls  int
}

func (f *fakeMission) TeamMembers(_ context.Context, _ db.Tx, teamID uuid.UUID) ([]uuid.UUID, error) {
	return f.teamMembers[teamID], nil
}

func (f *fakeMission) PreviousSubmissionIDs(_ context.Context, _ db.Tx, _, studentID, _ uuid.UUID) ([]uuid.UUID, error) {
	return f.previous[studentID], nil
}

func (f *fakeMission) AwaitingReview(_ context.Context, _ db.Tx, _ int) ([]SubmissionInfo, error) {
	return f.awaiting, nil
}

func (f *fakeMission) MarkInReview(_ context.Context, _ db.Tx, _ uuid.UUID) (bool, error) {
	return f.markOK, nil
}

func (f *fakeMission) ResetToSubmitted(_ context.Context, _ db.Tx, _ uuid.UUID) (bool, error) {
	f.resetCalls++
	return true, nil
}

func newTestService(repo *fakeRepo, mission *fakeMission, events *fakeEvents, bookings BookingConflict) *Service {
	return New(Deps{
		Tx:       fakeTx{},
		Store:    repo,
		Events:   events,
		Mission:  mission,
		Bookings: bookings,
		Clock:    fakeClock{now: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)},
		IDs:      &seqIDs{},
	})
}

func TestUpdateReviewerSettingsValidatesAndDeduplicates(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, &fakeMission{}, &fakeEvents{}, nil)
	uid, skill := uuid.New(), uuid.New()
	got, err := svc.UpdateReviewerSettings(context.Background(), uid, 7, []uuid.UUID{skill, skill, uuid.Nil})
	if err != nil {
		t.Fatal(err)
	}
	if got.WeeklyCap != 7 || len(got.SkillIDs) != 1 || got.SkillIDs[0] != skill {
		t.Fatalf("settings = %+v", got)
	}
	if repo.max[uid] != 7 {
		t.Fatalf("capacity max = %d, want 7", repo.max[uid])
	}
	if _, err := svc.UpdateReviewerSettings(context.Background(), uid, 51, nil); !errors.Is(err, domain.ErrWeeklyCapInvalid) {
		t.Fatalf("err = %v, want ErrWeeklyCapInvalid", err)
	}
}

func TestAssignSubmissionIsNoOpWhenActive(t *testing.T) {
	repo := newFakeRepo()
	sub := uuid.New()
	repo.active[sub] = domain.Assignment{SubmissionID: sub}
	svc := newTestService(repo, &fakeMission{markOK: true}, &fakeEvents{}, nil)
	err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: sub, MissionID: uuid.New(), StudentID: uuid.New(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 0 {
		t.Fatal("an active assignment must not be duplicated")
	}
	if repo.lockCalls != 1 {
		t.Fatalf("lock calls = %d, want 1", repo.lockCalls)
	}
}

func TestAssignSubmissionExcludesSubmitterAndTeam(t *testing.T) {
	repo := newFakeRepo()
	student, teammate, reviewer := uuid.New(), uuid.New(), uuid.New()
	repo.reviewers[student] = domain.Reviewer{UserID: student, Kind: domain.KindMentor}
	repo.reviewers[teammate] = domain.Reviewer{UserID: teammate, Kind: domain.KindMentor}
	repo.reviewers[reviewer] = domain.Reviewer{UserID: reviewer, Kind: domain.KindMentor}
	for _, id := range []uuid.UUID{student, teammate, reviewer} {
		repo.max[id] = 5
	}
	team := uuid.New()
	mission := &fakeMission{
		teamMembers: map[uuid.UUID][]uuid.UUID{team: {student, teammate}},
		markOK:      true,
	}
	events := &fakeEvents{}
	svc := newTestService(repo, mission, events, nil)
	in := SubmissionInfo{ID: uuid.New(), MissionID: uuid.New(), StudentID: student, TeamID: &team}
	if err := svc.AssignSubmission(context.Background(), nil, in); err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 1 || repo.assignments[0].ReviewerID != reviewer {
		t.Fatalf("assignments = %+v, want sole reviewer %s", repo.assignments, reviewer)
	}
	if len(events.types) != 1 || events.types[0] != "review.assigned" {
		t.Fatalf("events = %v", events.types)
	}
}

func TestAssignSubmissionSkipsPreviousReviewerAndEmitsUnassigned(t *testing.T) {
	repo := newFakeRepo()
	student, reviewer := uuid.New(), uuid.New()
	prevSub, prevAttempt := uuid.New(), uuid.New()
	repo.reviewers[reviewer] = domain.Reviewer{UserID: reviewer, Kind: domain.KindMentor}
	repo.max[reviewer] = 5
	repo.reviewed[reviewer] = map[uuid.UUID]bool{prevSub: true}
	mission := &fakeMission{
		previous: map[uuid.UUID][]uuid.UUID{student: {prevSub}},
		markOK:   true,
	}
	events := &fakeEvents{}
	svc := newTestService(repo, mission, events, nil)
	err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: prevAttempt, MissionID: uuid.New(), StudentID: student,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 0 {
		t.Fatal("reviewer from a previous attempt must be skipped")
	}
	if len(events.types) != 1 || events.types[0] != "review.unassigned" {
		t.Fatalf("events = %v, want review.unassigned", events.types)
	}
}

func TestAssignSubmissionFallsBackWhenFirstCandidateIsFull(t *testing.T) {
	repo := newFakeRepo()
	first, second := uuid.New(), uuid.New()
	// Make first sort earlier via user id tie-break.
	if first.String() > second.String() {
		first, second = second, first
	}
	repo.reviewers[first] = domain.Reviewer{UserID: first, Kind: domain.KindMentor}
	repo.reviewers[second] = domain.Reviewer{UserID: second, Kind: domain.KindMentor}
	repo.max[first] = 1
	repo.capacity[first] = 1 // full already
	repo.max[second] = 1
	events := &fakeEvents{}
	svc := newTestService(repo, &fakeMission{markOK: true}, events, nil)
	if err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New(),
	}); err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 1 || repo.assignments[0].ReviewerID != second {
		t.Fatalf("assignments = %+v, want second reviewer", repo.assignments)
	}
}

type fakeBookings struct {
	conflict map[uuid.UUID]bool
	since    time.Time
	calls    int
	err      error
}

func (f *fakeBookings) HasRecentBooking(_ context.Context, reviewerID, _ uuid.UUID, since time.Time) (bool, error) {
	f.calls++
	f.since = since
	return f.conflict[reviewerID], f.err
}

func TestAssignSubmissionSkipsBookingConflict(t *testing.T) {
	repo := newFakeRepo()
	first, second := uuid.New(), uuid.New()
	if first.String() > second.String() {
		first, second = second, first
	}
	repo.reviewers[first] = domain.Reviewer{UserID: first, Kind: domain.KindMentor}
	repo.reviewers[second] = domain.Reviewer{UserID: second, Kind: domain.KindMentor}
	repo.max[first] = 5
	repo.max[second] = 5
	bookings := &fakeBookings{conflict: map[uuid.UUID]bool{first: true}}
	events := &fakeEvents{}
	svc := newTestService(repo, &fakeMission{markOK: true}, events, bookings)
	if err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New(),
	}); err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 1 || repo.assignments[0].ReviewerID != second {
		t.Fatalf("assignments = %+v, want second reviewer after conflict", repo.assignments)
	}
	if bookings.calls != 2 {
		t.Fatalf("booking checks = %d, want 2", bookings.calls)
	}
	wantSince := time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)
	if !bookings.since.Equal(wantSince) {
		t.Fatalf("since = %v, want %v (30 days before now)", bookings.since, wantSince)
	}
}

func TestAssignSubmissionPropagatesBookingCheckError(t *testing.T) {
	repo := newFakeRepo()
	reviewer := uuid.New()
	repo.reviewers[reviewer] = domain.Reviewer{UserID: reviewer, Kind: domain.KindMentor}
	repo.max[reviewer] = 5
	bookings := &fakeBookings{err: errors.New("booking lookup failed")}
	svc := newTestService(repo, &fakeMission{markOK: true}, &fakeEvents{}, bookings)
	err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New(),
	})
	if err == nil || err.Error() != "booking lookup failed" {
		t.Fatalf("err = %v, want booking lookup failure", err)
	}
	if len(repo.assignments) != 0 {
		t.Fatal("no assignment may be written when the conflict check fails")
	}
}

func TestRolloverCapacityUsesCurrentWeek(t *testing.T) {
	repo := newFakeRepo()
	repo.ensureRows = 3
	svc := newTestService(repo, &fakeMission{}, &fakeEvents{}, nil)
	n, err := svc.RolloverCapacity(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("rows = %d, want 3", n)
	}
	if repo.ensureCalls != 1 {
		t.Fatalf("ensure calls = %d, want 1", repo.ensureCalls)
	}
	want := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	if !repo.ensureWeek.Equal(want) {
		t.Fatalf("week = %v, want %v", repo.ensureWeek, want)
	}
}

func TestAssignSubmissionFailsWhenMarkInReviewRefused(t *testing.T) {
	repo := newFakeRepo()
	reviewer := uuid.New()
	repo.reviewers[reviewer] = domain.Reviewer{UserID: reviewer, Kind: domain.KindMentor}
	repo.max[reviewer] = 5
	svc := newTestService(repo, &fakeMission{markOK: false}, &fakeEvents{}, nil)
	err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New(),
	})
	if !errors.Is(err, domain.ErrSubmissionNotReady) {
		t.Fatalf("err = %v, want ErrSubmissionNotReady", err)
	}
}

type fakePeers struct {
	ids    []uuid.UUID
	skills []uuid.UUID
	calls  int
}

func (f *fakePeers) EligiblePeers(_ context.Context, _ db.Tx, skillIDs []uuid.UUID, _ int) ([]uuid.UUID, error) {
	f.calls++
	f.skills = append([]uuid.UUID(nil), skillIDs...)
	return append([]uuid.UUID(nil), f.ids...), nil
}

func newPeerTestService(repo *fakeRepo, mission *fakeMission, events *fakeEvents, peers PeerDirectory) *Service {
	return New(Deps{
		Tx:      fakeTx{},
		Store:   repo,
		Events:  events,
		Mission: mission,
		Peers:   peers,
		Clock:   fakeClock{now: time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)},
		IDs:     &seqIDs{},
	})
}

func TestAssignSubmissionFallsBackToTwoPeers(t *testing.T) {
	repo := newFakeRepo()
	student, peer1, peer2 := uuid.New(), uuid.New(), uuid.New()
	skill := uuid.New()
	peers := &fakePeers{ids: []uuid.UUID{peer1, peer2}}
	mission := &fakeMission{markOK: true}
	events := &fakeEvents{}
	svc := newPeerTestService(repo, mission, events, peers)
	in := SubmissionInfo{ID: uuid.New(), MissionID: uuid.New(), StudentID: student, SkillIDs: []uuid.UUID{skill}}
	if err := svc.AssignSubmission(context.Background(), nil, in); err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 2 {
		t.Fatalf("assignments = %+v, want two peer assignments", repo.assignments)
	}
	for _, a := range repo.assignments {
		if a.ReviewerKind != domain.KindPeer || a.ReviewerID == student {
			t.Fatalf("bad peer assignment %+v", a)
		}
	}
	if repo.capacity[peer1] != 1 || repo.capacity[peer2] != 1 {
		t.Fatalf("capacity = %d/%d, want 1/1", repo.capacity[peer1], repo.capacity[peer2])
	}
	if len(events.types) != 2 || events.types[0] != "review.assigned" || events.types[1] != "review.assigned" {
		t.Fatalf("events = %v, want two review.assigned", events.types)
	}
	if len(peers.skills) != 1 || peers.skills[0] != skill {
		t.Fatalf("peer skill filter = %v, want %v", peers.skills, skill)
	}
}

func TestAssignSubmissionNeedsTwoPeersToStart(t *testing.T) {
	repo := newFakeRepo()
	peer := uuid.New()
	peers := &fakePeers{ids: []uuid.UUID{peer}}
	events := &fakeEvents{}
	svc := newPeerTestService(repo, &fakeMission{markOK: true}, events, peers)
	if err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New(),
	}); err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 0 {
		t.Fatalf("assignments = %+v, want none with only one peer", repo.assignments)
	}
	if repo.capacity[peer] != 0 {
		t.Fatalf("peer capacity = %d, want released back to 0", repo.capacity[peer])
	}
	if len(events.types) != 1 || events.types[0] != "review.unassigned" {
		t.Fatalf("events = %v, want review.unassigned", events.types)
	}
}

func TestAssignSubmissionPrefersMentorOverPeers(t *testing.T) {
	repo := newFakeRepo()
	mentor, peer1, peer2 := uuid.New(), uuid.New(), uuid.New()
	repo.reviewers[mentor] = domain.Reviewer{UserID: mentor, Kind: domain.KindMentor}
	repo.max[mentor] = 5
	peers := &fakePeers{ids: []uuid.UUID{peer1, peer2}}
	events := &fakeEvents{}
	svc := newPeerTestService(repo, &fakeMission{markOK: true}, events, peers)
	if err := svc.AssignSubmission(context.Background(), nil, SubmissionInfo{
		ID: uuid.New(), MissionID: uuid.New(), StudentID: uuid.New(),
	}); err != nil {
		t.Fatal(err)
	}
	if len(repo.assignments) != 1 || repo.assignments[0].ReviewerID != mentor {
		t.Fatalf("assignments = %+v, want the mentor", repo.assignments)
	}
	if peers.calls != 0 {
		t.Fatalf("peer lookup calls = %d, want 0 when a mentor is available", peers.calls)
	}
}
