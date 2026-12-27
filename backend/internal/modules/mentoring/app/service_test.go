package app

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type directTx struct{}

func (directTx) Run(ctx context.Context, fn func(context.Context, db.Tx) error) error {
	return fn(ctx, nil)
}

type fakeMentorDir struct {
	status string
	cap    int
	err    error
}

func (f fakeMentorDir) MentorProfile(context.Context, uuid.UUID) (string, int, error) {
	return f.status, f.cap, f.err
}

type fakeMeeting struct {
	url string
	err error
}

func (f fakeMeeting) CreateMeeting(context.Context, uuid.UUID) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	if f.url != "" {
		return f.url, nil
	}
	return "https://meet.jit.si/nex-test", nil
}

type fakeEvents struct{ entries []Event }

func (f *fakeEvents) Append(_ context.Context, _ db.Tx, e Event) error {
	f.entries = append(f.entries, e)
	return nil
}

type fakeAudit struct{ entries []AuditEntry }

func (f *fakeAudit) Record(_ context.Context, _ db.Tx, e AuditEntry) error {
	f.entries = append(f.entries, e)
	return nil
}

type fakeRepo struct {
	Repository
	bookings  map[uuid.UUID]domain.Booking
	rules     []domain.AvailabilityRule
	offs      []domain.TimeOff
	actions   map[uuid.UUID]domain.ActionItem
	feedbacks []domain.Feedback
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		bookings: map[uuid.UUID]domain.Booking{},
		actions:  map[uuid.UUID]domain.ActionItem{},
	}
}

func (r *fakeRepo) PutAvailability(_ context.Context, _ uuid.UUID, rules []domain.AvailabilityRule, offs []domain.TimeOff) error {
	r.rules, r.offs = rules, offs
	return nil
}

func (r *fakeRepo) GetRulesAndOffs(context.Context, uuid.UUID) ([]domain.AvailabilityRule, []domain.TimeOff, error) {
	return r.rules, r.offs, nil
}

func (r *fakeRepo) CreateBooking(_ context.Context, _ db.Tx, mentorID, studentID uuid.UUID, start, end time.Time, kind string, topic *string, intake []byte) (uuid.UUID, error) {
	id := uuid.New()
	r.bookings[id] = domain.Booking{
		ID: id, MentorID: mentorID, StudentID: studentID,
		Start: start, End: end, Kind: kind, Topic: topic, Intake: intake,
		State: domain.BookingConfirmed, Version: 1, CreatedAt: time.Now().UTC(),
	}
	return id, nil
}

func (r *fakeRepo) GetBooking(_ context.Context, id uuid.UUID) (domain.Booking, error) {
	b, ok := r.bookings[id]
	if !ok {
		return domain.Booking{}, domain.ErrBookingNotFound
	}
	return b, nil
}

func (r *fakeRepo) UpdateBookingState(ctx context.Context, id uuid.UUID, from, to domain.BookingState, cancelledBy *uuid.UUID) (bool, error) {
	return r.UpdateBookingStateTx(ctx, nil, id, from, to, cancelledBy)
}

func (r *fakeRepo) UpdateBookingStateTx(_ context.Context, _ db.Tx, id uuid.UUID, from, to domain.BookingState, cancelledBy *uuid.UUID) (bool, error) {
	b, ok := r.bookings[id]
	if !ok || b.State != from {
		return false, nil
	}
	b.State = to
	b.Version++
	if to == domain.BookingCancelled {
		b.CancelledBy = cancelledBy
		now := time.Now().UTC()
		b.CancelledAt = &now
	}
	r.bookings[id] = b
	return true, nil
}

func (r *fakeRepo) FlipExpiredHolds(context.Context, db.Tx) error      { return nil }
func (r *fakeRepo) LockMentor(context.Context, db.Tx, uuid.UUID) error { return nil }
func (r *fakeRepo) CountMentorBookingsInWeek(context.Context, db.Tx, uuid.UUID, time.Time, time.Time) (int, error) {
	return 0, nil
}

func (r *fakeRepo) SetMeetingURL(ctx context.Context, id uuid.UUID, url string) error {
	return r.SetMeetingURLTx(ctx, nil, id, url)
}

func (r *fakeRepo) SetMeetingURLTx(_ context.Context, _ db.Tx, id uuid.UUID, url string) error {
	b := r.bookings[id]
	b.MeetingURL = &url
	r.bookings[id] = b
	return nil
}

func (r *fakeRepo) ListActionItemsForUser(context.Context, uuid.UUID, string, int) ([]domain.ActionItem, error) {
	return nil, nil
}

func (r *fakeRepo) LastSessionSummary(context.Context, uuid.UUID, uuid.UUID, uuid.UUID) (*domain.BriefLastSession, error) {
	return nil, nil
}
func (r *fakeRepo) SetBookingBrief(context.Context, uuid.UUID, []byte) error { return nil }

func (r *fakeRepo) CreateActionItem(ctx context.Context, bookingID, studentID, mentorID uuid.UUID, title string, dueAt *time.Time, topicID *uuid.UUID) (uuid.UUID, error) {
	return r.CreateActionItemTx(ctx, nil, bookingID, studentID, mentorID, title, dueAt, topicID)
}

func (r *fakeRepo) CreateActionItemTx(_ context.Context, _ db.Tx, bookingID, studentID, mentorID uuid.UUID, title string, dueAt *time.Time, topicID *uuid.UUID) (uuid.UUID, error) {
	id := uuid.New()
	r.actions[id] = domain.ActionItem{ID: id, BookingID: bookingID, StudentID: studentID, MentorID: mentorID, Title: title, DueAt: dueAt, TopicID: topicID, State: domain.ActionItemOpen}
	return id, nil
}

func (r *fakeRepo) GetActionItem(_ context.Context, id uuid.UUID) (domain.ActionItem, error) {
	ai, ok := r.actions[id]
	if !ok {
		return domain.ActionItem{}, errors.New("not found")
	}
	return ai, nil
}

func (r *fakeRepo) UpdateActionItem(_ context.Context, id, _ uuid.UUID, state domain.ActionItemState) (bool, error) {
	ai, ok := r.actions[id]
	if !ok {
		return false, nil
	}
	ai.State = state
	r.actions[id] = ai
	return true, nil
}

func (r *fakeRepo) CreateFeedback(_ context.Context, bookingID, authorID uuid.UUID, rating int, wouldRebook *bool, comment *string) error {
	r.feedbacks = append(r.feedbacks, domain.Feedback{BookingID: bookingID, AuthorID: authorID, Rating: rating, WouldRebook: wouldRebook, Comment: comment})
	return nil
}

func testBooking(t *testing.T, _ domain.BookingState) (uuid.UUID, uuid.UUID, uuid.UUID, time.Time) {
	t.Helper()
	mentor, student, id := uuid.New(), uuid.New(), uuid.New()
	start := time.Now().UTC().Add(3 * time.Hour)
	return id, mentor, student, start
}

func newLifecycleService(t *testing.T, repo *fakeRepo, events *fakeEvents, audit *fakeAudit) *Service {
	t.Helper()
	svc := NewService(repo, fakeMentorDir{status: "approved", cap: 5}, fakeMeeting{}, nil, directTx{})
	if events != nil {
		svc.SetEvents(events)
	}
	if audit != nil {
		svc.SetAudit(audit)
	}
	return svc
}

func TestCreateBookingRequiresApprovedMentorAndStoresLink(t *testing.T) {
	repo := newFakeRepo()
	mentor, student := uuid.New(), uuid.New()
	d := time.Now().UTC().AddDate(0, 0, 3)
	start := time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, time.UTC)
	rules := []domain.AvailabilityRule{{
		MentorID: mentor, Weekday: int(start.Weekday()), StartTime: "09:00", EndTime: "12:00",
		TZ: "UTC", SlotMinutes: 60, Active: true,
	}}
	if err := repo.PutAvailability(context.Background(), mentor, rules, nil); err != nil {
		t.Fatal(err)
	}

	svc := newLifecycleService(t, repo, &fakeEvents{}, &fakeAudit{})
	booking, err := svc.CreateBooking(context.Background(), student, mentor, start, 60, "qna", nil, nil)
	if err != nil {
		t.Fatalf("CreateBooking: %v", err)
	}
	if booking.MeetingURL == nil || *booking.MeetingURL != "https://meet.jit.si/nex-test" {
		t.Fatalf("meeting url = %v", booking.MeetingURL)
	}

	// Unapproved mentor is rejected before any write.
	svc = NewService(repo, fakeMentorDir{status: "pending", cap: 5}, fakeMeeting{}, nil, directTx{})
	if _, err := svc.CreateBooking(context.Background(), student, mentor, start.Add(time.Hour), 60, "qna", nil, nil); !errors.Is(err, domain.ErrNotApprovedMentor) {
		t.Fatalf("unapproved mentor error = %v", err)
	}
}

func TestCreateBookingCancelsWhenMeetingLinkFails(t *testing.T) {
	repo := newFakeRepo()
	mentor, student := uuid.New(), uuid.New()
	d := time.Now().UTC().AddDate(0, 0, 3)
	start := time.Date(d.Year(), d.Month(), d.Day(), 10, 0, 0, 0, time.UTC)
	repo.rules = []domain.AvailabilityRule{{
		Weekday: int(start.Weekday()), StartTime: "09:00", EndTime: "12:00",
		TZ: "UTC", SlotMinutes: 60, Active: true,
	}}
	audit := &fakeAudit{}
	svc := NewService(repo, fakeMentorDir{status: "approved", cap: 5}, fakeMeeting{url: "http://insecure.test"}, nil, directTx{})
	svc.SetAudit(audit)
	_, err := svc.CreateBooking(context.Background(), student, mentor, start, 60, "qna", nil, nil)
	if !errors.Is(err, domain.ErrMeetingUnavailable) {
		t.Fatalf("err = %v, want ErrMeetingUnavailable", err)
	}
	if len(repo.bookings) != 1 {
		t.Fatalf("bookings = %d, want 1", len(repo.bookings))
	}
	for _, b := range repo.bookings {
		if b.State != domain.BookingCancelled {
			t.Fatalf("state = %q, want cancelled", b.State)
		}
	}
	found := false
	for _, e := range audit.entries {
		if e.Action == "mentoring.booking.cancel" {
			found = true
		}
	}
	if !found {
		t.Fatalf("cancel audit missing: %+v", audit.entries)
	}
}

func TestBookingLifecycleTransitionsAndAudit(t *testing.T) {
	repo := newFakeRepo()
	id, mentor, student, start := testBooking(t, domain.BookingConfirmed)
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, Start: start, End: start.Add(time.Hour), State: domain.BookingConfirmed, Version: 1}
	audit := &fakeAudit{}
	events := &fakeEvents{}
	svc := newLifecycleService(t, repo, events, audit)
	ctx := context.Background()

	if _, err := svc.CancelBooking(ctx, student, id); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	if repo.bookings[id].State != domain.BookingCancelled {
		t.Fatalf("state = %q", repo.bookings[id].State)
	}
	if len(events.entries) != 1 || events.entries[0].Type != EventBookingCancelled {
		t.Fatalf("events = %+v", events.entries)
	}

	// Either participant can confirm completion once the session has started (D-26).
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, Start: start, End: start.Add(time.Hour), State: domain.BookingConfirmed, Version: 1}
	if _, err := svc.CompleteBooking(ctx, student, id); !errors.Is(err, domain.ErrSessionNotStarted) {
		t.Fatalf("early student complete error = %v", err)
	}
	if _, err := svc.CompleteBooking(ctx, uuid.New(), id); !errors.Is(err, domain.ErrNotParticipant) {
		t.Fatalf("outsider complete error = %v", err)
	}
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, Start: time.Now().UTC().Add(-time.Hour), End: time.Now().UTC(), State: domain.BookingConfirmed, Version: 1}
	if _, err := svc.CompleteBooking(ctx, mentor, id); err != nil {
		t.Fatalf("CompleteBooking: %v", err)
	}
	if _, err := svc.CompleteBooking(ctx, mentor, id); !errors.Is(err, domain.ErrInvalidTransition) {
		t.Fatalf("duplicate complete error = %v", err)
	}
	if len(audit.entries) != 2 || audit.entries[1].Action != "mentoring.booking.complete" {
		t.Fatalf("audit = %+v", audit.entries)
	}
	if len(events.entries) != 2 || events.entries[1].Type != EventBookingCompleted {
		t.Fatalf("events after complete = %+v", events.entries)
	}
	completedEvent := events.entries[1]
	if completedEvent.Aggregate != "booking" || completedEvent.AggregateID != id || completedEvent.AggVersion != 2 {
		t.Fatalf("completed event envelope = %+v", completedEvent)
	}
	var completedData struct {
		BookingID uuid.UUID `json:"bookingId"`
		MentorID  uuid.UUID `json:"mentorId"`
		StudentID uuid.UUID `json:"studentId"`
	}
	if err := json.Unmarshal(completedEvent.Data, &completedData); err != nil {
		t.Fatalf("decode completed event: %v", err)
	}
	if completedData.BookingID != id || completedData.MentorID != mentor || completedData.StudentID != student {
		t.Fatalf("completed event data = %+v", completedData)
	}

	// A confirmed booking past its start can be marked no-show by the mentor.
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, Start: time.Now().UTC().Add(-time.Hour), End: time.Now().UTC(), State: domain.BookingConfirmed, Version: 1}
	if _, err := svc.NoShowBooking(ctx, mentor, id); err != nil {
		t.Fatalf("NoShowBooking: %v", err)
	}
	if repo.bookings[id].State != domain.BookingNoShow {
		t.Fatalf("no-show state = %q", repo.bookings[id].State)
	}
	if len(events.entries) != 3 || events.entries[2].Type != EventBookingNoShow {
		t.Fatalf("events after no-show = %+v", events.entries)
	}
	noShowEvent := events.entries[2]
	if noShowEvent.Aggregate != "booking" || noShowEvent.AggregateID != id || noShowEvent.AggVersion != 2 {
		t.Fatalf("no-show event envelope = %+v", noShowEvent)
	}
	var noShowData struct {
		BookingID uuid.UUID `json:"bookingId"`
		MentorID  uuid.UUID `json:"mentorId"`
		StudentID uuid.UUID `json:"studentId"`
	}
	if err := json.Unmarshal(noShowEvent.Data, &noShowData); err != nil {
		t.Fatalf("decode no-show event: %v", err)
	}
	if noShowData.BookingID != id || noShowData.MentorID != mentor || noShowData.StudentID != student {
		t.Fatalf("no-show event data = %+v", noShowData)
	}

	// Feedback is only accepted after completion with a valid rating.
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, State: domain.BookingConfirmed}
	if err := svc.CreateFeedback(ctx, student, id, 5, nil, nil); !errors.Is(err, domain.ErrBookingNotCompleted) {
		t.Fatalf("early feedback error = %v", err)
	}
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, State: domain.BookingCompleted}
	if err := svc.CreateFeedback(ctx, student, id, 6, nil, nil); !errors.Is(err, domain.ErrRatingInvalid) {
		t.Fatalf("bad rating error = %v", err)
	}
	if err := svc.CreateFeedback(ctx, student, id, 5, nil, nil); err != nil {
		t.Fatalf("feedback: %v", err)
	}
	if len(repo.feedbacks) != 1 {
		t.Fatalf("feedbacks = %d", len(repo.feedbacks))
	}
}

func TestUpdateMeetingLinkValidationAndAudit(t *testing.T) {
	repo := newFakeRepo()
	id, mentor, student, start := testBooking(t, domain.BookingConfirmed)
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, Start: start, End: start.Add(time.Hour), State: domain.BookingConfirmed, Version: 1}
	audit := &fakeAudit{}
	svc := newLifecycleService(t, repo, nil, audit)
	ctx := context.Background()

	if _, err := svc.UpdateMeetingLink(ctx, student, id, "https://meet.google.com/abc-defg-hij"); !errors.Is(err, domain.ErrNotParticipant) {
		t.Fatalf("student update error = %v", err)
	}
	_, err := svc.UpdateMeetingLink(ctx, mentor, id, "http://127.0.0.1/room")
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Kind != apperr.KindValidation || ae.Code != "invalid_meeting_url" {
		t.Fatalf("invalid url error = %v", err)
	}
	b, err := svc.UpdateMeetingLink(ctx, mentor, id, "https://meet.google.com/abc-defg-hij")
	if err != nil {
		t.Fatalf("UpdateMeetingLink: %v", err)
	}
	if b.MeetingURL == nil || *b.MeetingURL != "https://meet.google.com/abc-defg-hij" {
		t.Fatalf("url = %v", b.MeetingURL)
	}
	if len(audit.entries) != 1 || audit.entries[0].Action != "mentoring.booking.meeting_link.update" {
		t.Fatalf("audit = %+v", audit.entries)
	}
}

func TestActionItemValidationAndAccess(t *testing.T) {
	repo := newFakeRepo()
	id, mentor, student, _ := testBooking(t, domain.BookingConfirmed)
	repo.bookings[id] = domain.Booking{ID: id, MentorID: mentor, StudentID: student, State: domain.BookingConfirmed}
	events := &fakeEvents{}
	svc := newLifecycleService(t, repo, events, nil)
	ctx := context.Background()

	if _, err := svc.CreateActionItem(ctx, student, id, "do it", nil, nil); !errors.Is(err, domain.ErrNotParticipant) {
		t.Fatalf("student create error = %v", err)
	}
	if _, err := svc.CreateActionItem(ctx, mentor, id, "   ", nil, nil); !errors.Is(err, domain.ErrActionItemTitleInvalid) {
		t.Fatalf("empty title error = %v", err)
	}
	topicID := uuid.New()
	item, err := svc.CreateActionItem(ctx, mentor, id, "  finish the task  ", nil, &topicID)
	if err != nil {
		t.Fatalf("create action item: %v", err)
	}
	if item.Title != "finish the task" || item.State != domain.ActionItemOpen {
		t.Fatalf("item = %+v", item)
	}
	if len(events.entries) != 1 || events.entries[0].Type != EventActionItemCreated {
		t.Fatalf("action item events = %+v", events.entries)
	}
	createdEvent := events.entries[0]
	if createdEvent.Aggregate != "action_item" || createdEvent.AggregateID != item.ID || createdEvent.AggVersion != 1 {
		t.Fatalf("action item event envelope = %+v", createdEvent)
	}
	var createdData struct {
		ActionItemID uuid.UUID  `json:"actionItemId"`
		BookingID    uuid.UUID  `json:"bookingId"`
		StudentID    uuid.UUID  `json:"studentId"`
		TopicID      *uuid.UUID `json:"topicId"`
	}
	if err := json.Unmarshal(createdEvent.Data, &createdData); err != nil {
		t.Fatalf("decode action item event: %v", err)
	}
	if createdData.ActionItemID != item.ID || createdData.BookingID != id || createdData.StudentID != student || createdData.TopicID == nil || *createdData.TopicID != topicID {
		t.Fatalf("action item event data = %+v", createdData)
	}
	if _, err := svc.UpdateActionItem(ctx, student, item.ID, "bogus"); !errors.Is(err, domain.ErrActionItemStateInvalid) {
		t.Fatalf("bad state error = %v", err)
	}
	updated, err := svc.UpdateActionItem(ctx, student, item.ID, domain.ActionItemDone)
	if err != nil {
		t.Fatalf("student done: %v", err)
	}
	if updated.State != domain.ActionItemDone {
		t.Fatalf("state = %q", updated.State)
	}
}
