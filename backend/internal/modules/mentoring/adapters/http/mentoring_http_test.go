//go:build integration

package http

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	mentoringpg "github.com/3laa-812/nex/backend/internal/modules/mentoring/adapters/postgres"
	mentoringapp "github.com/3laa-812/nex/backend/internal/modules/mentoring/app"
	mentoringdomain "github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

type fakeMentorDir2 struct{}

func (fakeMentorDir2) MentorProfile(_ context.Context, _ uuid.UUID) (string, int, error) {
	return "approved", 5, nil
}

func (fakeMentorDir2) CreateMeeting(_ context.Context, bookingID uuid.UUID) (string, error) {
	return "https://meet.jit.si/" + bookingID.String(), nil
}

func (fakeMentorDir2) Search(_ context.Context, _ string, _ int) ([]mentoringdomain.MentorCard, error) {
	return []mentoringdomain.MentorCard{}, nil
}

func TestHTTPCreateAndGetBooking(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := mentoringpg.NewStore(pool)
	tx := db.NewRunner(pool)
	svc := mentoringapp.NewService(store, fakeMentorDir2{}, fakeMentorDir2{}, fakeMentorDir2{}, tx)
	h := New(nil, svc)

	mentor := uuid.New()
	student := uuid.New()
	base := time.Now().UTC().Add(48 * time.Hour)
	start := time.Date(base.Year(), base.Month(), base.Day(), 10, 0, 0, 0, time.UTC)

	ctx := auth.WithPrincipal(context.Background(), auth.Principal{UserID: student})

	rules := []mentoringdomain.AvailabilityRule{{
		MentorID:    mentor,
		Weekday:     int(start.Weekday()),
		StartTime:   "09:00:00",
		EndTime:     "17:00:00",
		TZ:          "UTC",
		SlotMinutes: 60,
		Active:      true,
	}}
	require.NoError(t, svc.PutAvailability(context.Background(), mentor, rules, nil))

	mins := apigen.CreateBookingRequestMinutes(60)
	kind := "qna"
	req := apigen.CreateBookingRequestObject{
		Body: &apigen.CreateBookingRequest{
			MentorId: mentor,
			Start:    start,
			Minutes:  mins,
			Kind:     &kind,
		},
	}
	resp, err := h.CreateBooking(ctx, req)
	require.NoError(t, err)
	cr, ok := resp.(apigen.CreateBooking201JSONResponse)
	require.True(t, ok, "expected 201, got %T", resp)
	require.NotEqual(t, uuid.Nil, cr.Body.Id)

	// get
	greq := apigen.GetBookingRequestObject{Id: cr.Body.Id}
	gresp, err := h.GetBooking(ctx, greq)
	require.NoError(t, err)
	gr, ok := gresp.(apigen.GetBooking200JSONResponse)
	require.True(t, ok, "got %T", gresp)
	require.Equal(t, cr.Body.Id, gr.Id)

	// notes empty doc
	nreq := apigen.GetBookingNotesRequestObject{Id: cr.Body.Id}
	nresp, err := h.GetBookingNotes(ctx, nreq)
	require.NoError(t, err)
	nr, ok := nresp.(apigen.GetBookingNotes200JSONResponse)
	require.True(t, ok, "got %T", nresp)
	require.Equal(t, 0, nr.Version)
}

func TestHTTPNotesRoundTrip(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := mentoringpg.NewStore(pool)
	tx := db.NewRunner(pool)
	svc := mentoringapp.NewService(store, fakeMentorDir2{}, fakeMentorDir2{}, fakeMentorDir2{}, tx)
	h := New(nil, svc)

	mentor := uuid.New()
	student := uuid.New()
	base := time.Now().UTC().Add(72 * time.Hour)
	start := time.Date(base.Year(), base.Month(), base.Day(), 10, 0, 0, 0, time.UTC)

	ctxM := auth.WithPrincipal(context.Background(), auth.Principal{UserID: mentor})
	ctxS := auth.WithPrincipal(context.Background(), auth.Principal{UserID: student})

	rules := []mentoringdomain.AvailabilityRule{{
		MentorID:    mentor,
		Weekday:     int(start.Weekday()),
		StartTime:   "09:00:00",
		EndTime:     "17:00:00",
		TZ:          "UTC",
		SlotMinutes: 60,
		Active:      true,
	}}
	require.NoError(t, svc.PutAvailability(context.Background(), mentor, rules, nil))

	mins := apigen.CreateBookingRequestMinutes(60)
	kind := "qna"
	creq := apigen.CreateBookingRequestObject{Body: &apigen.CreateBookingRequest{MentorId: mentor, Start: start, Minutes: mins, Kind: &kind}}
	cresp, err := h.CreateBooking(ctxS, creq)
	require.NoError(t, err)
	cr := cresp.(apigen.CreateBooking201JSONResponse)

	// put notes as mentor with version 0
	ms := "hello"
	preq := apigen.PutBookingNotesRequestObject{
		Id:   cr.Body.Id,
		Body: &apigen.PutNotesRequest{MentorSummary: &ms},
	}
	presp, err := h.PutBookingNotes(ctxM, preq)
	require.NoError(t, err)
	pr := presp.(apigen.PutBookingNotes200JSONResponse)
	require.Equal(t, 1, pr.Version)
	require.Equal(t, "hello", *pr.MentorSummary)
}

type fakeBriefLearning struct{}

func (fakeBriefLearning) Progress(context.Context, uuid.UUID) ([]mentoringdomain.BriefProgressItem, []mentoringdomain.BriefTopicNote, error) {
	return []mentoringdomain.BriefProgressItem{{RoadmapID: uuid.New(), TopicID: uuid.New(), Status: "in_progress", UpdatedAt: time.Now().UTC()}}, nil, nil
}

func (fakeBriefLearning) LatestGap(context.Context, uuid.UUID) (*mentoringdomain.BriefGap, error) {
	return nil, nil
}

func TestHTTPBookingBrief(t *testing.T) {
	pool := testkit.NewPostgres(t)
	store := mentoringpg.NewStore(pool)
	tx := db.NewRunner(pool)
	svc := mentoringapp.NewService(store, fakeMentorDir2{}, fakeMentorDir2{}, fakeMentorDir2{}, tx)
	svc.SetBriefSources(mentoringapp.BriefSources{Learning: fakeBriefLearning{}})
	h := New(nil, svc)

	mentor := uuid.New()
	student := uuid.New()
	base := time.Now().UTC().Add(48 * time.Hour)
	start := time.Date(base.Year(), base.Month(), base.Day(), 10, 0, 0, 0, time.UTC)

	ctxS := auth.WithPrincipal(context.Background(), auth.Principal{UserID: student})
	ctxM := auth.WithPrincipal(context.Background(), auth.Principal{UserID: mentor})

	rules := []mentoringdomain.AvailabilityRule{{
		MentorID:    mentor,
		Weekday:     int(start.Weekday()),
		StartTime:   "09:00:00",
		EndTime:     "17:00:00",
		TZ:          "UTC",
		SlotMinutes: 60,
		Active:      true,
	}}
	require.NoError(t, svc.PutAvailability(context.Background(), mentor, rules, nil))

	intake := map[string]any{"goal": "ship the api"}
	mins := apigen.CreateBookingRequestMinutes(60)
	kind := "qna"
	creq := apigen.CreateBookingRequestObject{Body: &apigen.CreateBookingRequest{
		MentorId: mentor, Start: start, Minutes: mins, Kind: &kind, Intake: &intake,
	}}
	cresp, err := h.CreateBooking(ctxS, creq)
	require.NoError(t, err)
	cr := cresp.(apigen.CreateBooking201JSONResponse)

	// The mentor sees the brief built on confirmation.
	breq := apigen.GetBookingBriefRequestObject{Id: cr.Body.Id}
	bresp, err := h.GetBookingBrief(ctxM, breq)
	require.NoError(t, err)
	br, ok := bresp.(apigen.GetBookingBrief200JSONResponse)
	require.True(t, ok, "expected 200, got %T", bresp)
	require.Equal(t, cr.Body.Id, br.BookingId)
	require.NotNil(t, br.Goal)
	require.Equal(t, "ship the api", *br.Goal)
	require.NotNil(t, br.RoadmapProgress)
	require.Len(t, *br.RoadmapProgress, 1)

	// The student is not allowed to read the mentor's brief.
	_, err = h.GetBookingBrief(ctxS, breq)
	require.Error(t, err)
}
