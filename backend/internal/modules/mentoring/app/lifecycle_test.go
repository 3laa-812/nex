package app

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

type fakeLifecycleStore struct {
	requests  map[uuid.UUID]domain.RescheduleRequest
	proposals map[uuid.UUID]domain.CompletionProposal
	replies   map[uuid.UUID]domain.RatingReply
	moved     bool
}

func newFakeLifecycleStore() *fakeLifecycleStore {
	return &fakeLifecycleStore{
		requests:  map[uuid.UUID]domain.RescheduleRequest{},
		proposals: map[uuid.UUID]domain.CompletionProposal{},
		replies:   map[uuid.UUID]domain.RatingReply{},
	}
}

func (f *fakeLifecycleStore) CreateRescheduleRequest(_ context.Context, _ db.Tx, req domain.RescheduleRequest) error {
	f.requests[req.ID] = req
	return nil
}

func (f *fakeLifecycleStore) GetRescheduleRequest(_ context.Context, _ db.Tx, id uuid.UUID) (domain.RescheduleRequest, error) {
	r, ok := f.requests[id]
	if !ok {
		return domain.RescheduleRequest{}, domain.ErrRescheduleNotPending
	}
	return r, nil
}

func (f *fakeLifecycleStore) DecideRescheduleRequest(_ context.Context, _ db.Tx, id, decidedBy uuid.UUID, next domain.RescheduleState, at time.Time) (bool, error) {
	r, ok := f.requests[id]
	if !ok || r.State != domain.ReschedulePending {
		return false, nil
	}
	r.State = next
	r.DecidedBy = &decidedBy
	r.DecidedAt = &at
	f.requests[id] = r
	return true, nil
}

func (f *fakeLifecycleStore) MoveBookingSlot(_ context.Context, _ db.Tx, _ uuid.UUID, _, _ time.Time) error {
	f.moved = true
	return nil
}

func (f *fakeLifecycleStore) UpsertCompletionProposal(_ context.Context, _ db.Tx, p domain.CompletionProposal) error {
	f.proposals[p.BookingID] = p
	return nil
}

func (f *fakeLifecycleStore) GetCompletionProposal(_ context.Context, _ db.Tx, id uuid.UUID) (domain.CompletionProposal, error) {
	return f.proposals[id], nil
}

func (f *fakeLifecycleStore) RecordCompletionObjection(_ context.Context, _ db.Tx, bookingID, callerID uuid.UUID, reason string, at time.Time) (bool, error) {
	p := f.proposals[bookingID]
	p.ObjectionBy = &callerID
	p.ObjectionAt = &at
	p.ObjectionNote = &reason
	f.proposals[bookingID] = p
	return true, nil
}

func (f *fakeLifecycleStore) CreateRatingReply(_ context.Context, _ db.Tx, reply domain.RatingReply) error {
	if _, exists := f.replies[reply.BookingID]; exists {
		return domain.ErrReplyAlreadyExists
	}
	f.replies[reply.BookingID] = reply
	return nil
}

func TestLifecycleService_RescheduleObjectAndReply(t *testing.T) {
	ctx := context.Background()
	bookingID := uuid.New()
	mentorID := uuid.New()
	studentID := uuid.New()
	proposed := time.Now().UTC().Add(48 * time.Hour).Truncate(24 * time.Hour).Add(12 * time.Hour)
	repo := &fakeRepo{
		bookings: map[uuid.UUID]domain.Booking{
			bookingID: {ID: bookingID, MentorID: mentorID, StudentID: studentID, State: domain.BookingConfirmed, Version: 1},
		},
		rules: []domain.AvailabilityRule{
			{MentorID: mentorID, Weekday: int(proposed.Weekday()), StartTime: "09:00", EndTime: "17:00", TZ: "UTC", SlotMinutes: 30, Active: true},
		},
	}
	svc := newLifecycleService(t, repo, &fakeEvents{}, &fakeAudit{})
	lc := newFakeLifecycleStore()

	// Reschedule request + mutual consent accept.
	req, err := svc.RequestReschedule(ctx, lc, studentID, bookingID, proposed, 30)
	require.NoError(t, err)
	require.Equal(t, domain.ReschedulePending, req.State)

	// Requester cannot self-accept.
	_, err = svc.DecideReschedule(ctx, lc, studentID, bookingID, req.ID, true)
	require.ErrorIs(t, err, domain.ErrSelfRescheduleDecision)

	// Mentor accepts -> slot moved.
	decided, err := svc.DecideReschedule(ctx, lc, mentorID, bookingID, req.ID, true)
	require.NoError(t, err)
	require.Equal(t, domain.RescheduleAccepted, decided.State)
	require.True(t, lc.moved)

	// Completion objection inside 24h window.
	now := time.Now().UTC()
	lc.proposals[bookingID] = domain.CompletionProposal{
		BookingID:      bookingID,
		ConfirmedBy:    mentorID,
		ConfirmedAt:    now,
		AutoFinalizeAt: now.Add(domain.CompletionObjectionWindow),
	}
	require.NoError(t, svc.ObjectCompletion(ctx, lc, studentID, bookingID, "session ended early"))

	// Single private mentor reply to rating.
	_, err = svc.ReplyToRating(ctx, lc, studentID, bookingID, "cannot reply as student")
	require.ErrorIs(t, err, domain.ErrMentorOnlyReply)

	reply, err := svc.ReplyToRating(ctx, lc, mentorID, bookingID, "Thanks for attending!")
	require.NoError(t, err)
	require.Equal(t, "Thanks for attending!", reply.Body)

	_, err = svc.ReplyToRating(ctx, lc, mentorID, bookingID, "second reply")
	require.ErrorIs(t, err, domain.ErrReplyAlreadyExists)
}
