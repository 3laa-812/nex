// Package http is the mentoring module HTTP adapter.
package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/app"
	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// Handler implements the mentoring HTTP operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the mentoring service.
func New(log *slog.Logger, svc *app.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

func callerID(ctx context.Context) uuid.UUID {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return uuid.Nil
	}
	return p.UserID
}

func isAdmin(ctx context.Context) bool {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return false
	}
	return p.Has("admin")
}

func toBooking(b domain.Booking) apigen.Booking {
	out := apigen.Booking{
		Id:            b.ID,
		MentorId:      b.MentorID,
		StudentId:     b.StudentID,
		Start:         b.Start,
		End:           b.End,
		Kind:          b.Kind,
		State:         apigen.BookingState(b.State),
		Version:       b.Version,
		CreatedAt:     b.CreatedAt,
		CancelledLate: &b.CancelledLate,
		MeetingUrl:    b.MeetingURL,
	}
	if b.CancelledBy != nil {
		v := *b.CancelledBy
		out.CancelledBy = &v
	}
	if b.CancelledAt != nil {
		t := *b.CancelledAt
		out.CancelledAt = &t
	}
	return out
}

func toSessionNotes(n domain.SessionNotes) apigen.SessionNotes {
	out := apigen.SessionNotes{
		BookingId: n.BookingID,
		Version:   n.Version,
		UpdatedAt: n.UpdatedAt,
	}
	if n.MentorSummary != nil {
		v := *n.MentorSummary
		out.MentorSummary = &v
	}
	if n.StudentNotes != nil {
		v := *n.StudentNotes
		out.StudentNotes = &v
	}
	return out
}

func toActionItem(a domain.ActionItem) apigen.ActionItem {
	out := apigen.ActionItem{
		Id:        a.ID,
		BookingId: a.BookingID,
		Title:     a.Title,
		State:     apigen.ActionItemState(a.State),
		CreatedAt: a.CreatedAt,
	}
	if a.DueAt != nil {
		t := *a.DueAt
		out.DueAt = &t
	}
	return out
}

func toMentorCard(c domain.MentorCard) apigen.MentorCard {
	name := c.Name
	out := apigen.MentorCard{Id: c.ID, Name: &name}
	if c.Headline != nil {
		v := *c.Headline
		out.Headline = &v
	}
	if len(c.Topics) > 0 {
		out.Topics = &c.Topics
	}
	return out
}

func toFeedback(f domain.Feedback) apigen.Feedback {
	out := apigen.Feedback{
		BookingId: f.BookingID,
		AuthorId:  f.AuthorID,
		Rating:    f.Rating,
		CreatedAt: f.CreatedAt,
	}
	if f.WouldRebook != nil {
		v := *f.WouldRebook
		out.WouldRebook = &v
	}
	if f.Comment != nil {
		v := *f.Comment
		out.Comment = &v
	}
	return out
}

func encodeCursor(t time.Time, id uuid.UUID) string {
	return base64.StdEncoding.EncodeToString([]byte(t.UTC().Format(time.RFC3339Nano) + "|" + id.String()))
}

func decodeCursor(s string) (time.Time, uuid.UUID, bool) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return time.Time{}, uuid.Nil, false
	}
	t, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	id, err := uuid.Parse(parts[1])
	if err != nil {
		return time.Time{}, uuid.Nil, false
	}
	return t, id, true
}

// GetMentorAvailability implements the matching API operation.
func (h *Handler) GetMentorAvailability(ctx context.Context, req apigen.GetMentorAvailabilityRequestObject) (apigen.GetMentorAvailabilityResponseObject, error) {
	from := req.Params.From
	to := req.Params.To
	slots, err := h.svc.GetAvailability(ctx, req.Id, from, to)
	if err != nil {
		return nil, app.MapError(err)
	}
	items := make([]apigen.Slot, 0, len(slots))
	for _, sl := range slots {
		items = append(items, apigen.Slot{Start: sl.Start, End: sl.End})
	}
	return apigen.GetMentorAvailability200JSONResponse(apigen.AvailabilityResponse{Items: items}), nil
}

// PutMyAvailability implements the matching API operation.
func (h *Handler) PutMyAvailability(ctx context.Context, req apigen.PutMyAvailabilityRequestObject) (apigen.PutMyAvailabilityResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	rules := make([]domain.AvailabilityRule, 0, len(req.Body.Rules))
	for _, r := range req.Body.Rules {
		id := uuid.Nil
		if r.Id != nil {
			id = *r.Id
		}
		rules = append(rules, domain.AvailabilityRule{
			ID:          id,
			MentorID:    uid,
			Weekday:     r.Weekday,
			StartTime:   r.StartTime,
			EndTime:     r.EndTime,
			TZ:          r.Tz,
			SlotMinutes: r.SlotMinutes,
			Active:      r.Active,
		})
	}
	offs := make([]domain.TimeOff, 0, len(req.Body.TimeOff))
	for _, t := range req.Body.TimeOff {
		id := uuid.Nil
		if t.Id != nil {
			id = *t.Id
		}
		offs = append(offs, domain.TimeOff{
			ID:       id,
			MentorID: uid,
			Start:    t.Start,
			End:      t.End,
		})
	}
	if err := h.svc.PutAvailability(ctx, uid, rules, offs); err != nil {
		return nil, app.MapError(err)
	}
	return apigen.PutMyAvailability204Response{}, nil
}

// CreateBooking implements the matching API operation.
func (h *Handler) CreateBooking(ctx context.Context, req apigen.CreateBookingRequestObject) (apigen.CreateBookingResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	topic := req.Body.Topic
	var topicPtr *string
	if topic != nil && *topic != "" {
		v := *topic
		topicPtr = &v
	}
	kind := ""
	if req.Body.Kind != nil {
		kind = *req.Body.Kind
	}
	var intake []byte
	if req.Body.Intake != nil {
		raw, err := json.Marshal(*req.Body.Intake)
		if err != nil {
			return nil, apperr.BadRequest("bad intake")
		}
		intake = raw
	}
	b, err := h.svc.CreateBooking(ctx, uid, req.Body.MentorId, req.Body.Start, int(req.Body.Minutes), kind, topicPtr, intake)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.CreateBooking201JSONResponse{Body: toBooking(b)}, nil
}

// ListMyBookings implements the matching API operation.
func (h *Handler) ListMyBookings(ctx context.Context, req apigen.ListMyBookingsRequestObject) (apigen.ListMyBookingsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	state := ""
	if req.Params.State != nil {
		state = *req.Params.State
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var cursorTime time.Time
	var cursorID uuid.UUID
	cursorSet := false
	if req.Params.Cursor != nil && *req.Params.Cursor != "" {
		t, id, ok := decodeCursor(*req.Params.Cursor)
		if !ok {
			return nil, apperr.BadRequest("bad cursor")
		}
		cursorTime = t
		cursorID = id
		cursorSet = true
	}
	items, nextID, nextTime, err := h.svc.ListBookings(ctx, uid, state, cursorTime, cursorID, cursorSet, limit)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := make([]apigen.Booking, 0, len(items))
	for _, b := range items {
		out = append(out, toBooking(b))
	}
	resp := apigen.BookingListResponse{Items: out}
	if nextID != nil && nextTime != nil {
		c := encodeCursor(*nextTime, *nextID)
		resp.NextCursor = &c
	}
	return apigen.ListMyBookings200JSONResponse(resp), nil
}

// GetBooking implements the matching API operation.
func (h *Handler) GetBooking(ctx context.Context, req apigen.GetBookingRequestObject) (apigen.GetBookingResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	b, err := h.svc.GetBooking(ctx, uid, req.Id, isAdmin(ctx))
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.GetBooking200JSONResponse(toBooking(b)), nil
}

// GetBookingBrief implements the matching API operation.
func (h *Handler) GetBookingBrief(ctx context.Context, req apigen.GetBookingBriefRequestObject) (apigen.GetBookingBriefResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	br, err := h.svc.GetBrief(ctx, uid, req.Id, isAdmin(ctx))
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.GetBookingBrief200JSONResponse(toBookingBrief(br)), nil
}

func toBookingBrief(b domain.Brief) apigen.BookingBrief {
	out := apigen.BookingBrief{
		BookingId:   b.BookingID,
		GeneratedAt: b.GeneratedAt,
	}
	if b.Goal != "" {
		g := b.Goal
		out.Goal = &g
	}
	if len(b.Intake) > 0 {
		var m map[string]any
		if json.Unmarshal(b.Intake, &m) == nil {
			out.Intake = &m
		}
	}
	progress := make([]apigen.BriefProgressItem, 0, len(b.RoadmapProgress))
	for _, p := range b.RoadmapProgress {
		item := apigen.BriefProgressItem{
			RoadmapId: p.RoadmapID,
			TopicId:   p.TopicID,
			Status:    apigen.BriefProgressItemStatus(p.Status),
			UpdatedAt: p.UpdatedAt,
		}
		if p.RoadmapTitle != "" {
			t := p.RoadmapTitle
			item.RoadmapTitle = &t
		}
		progress = append(progress, item)
	}
	out.RoadmapProgress = &progress
	notes := make([]apigen.BriefTopicNote, 0, len(b.TopicNotes))
	for _, n := range b.TopicNotes {
		item := apigen.BriefTopicNote{
			RoadmapId: n.RoadmapID,
			TopicId:   n.TopicID,
			Note:      n.Note,
			UpdatedAt: n.UpdatedAt,
		}
		if n.RoadmapTitle != "" {
			t := n.RoadmapTitle
			item.RoadmapTitle = &t
		}
		notes = append(notes, item)
	}
	out.TopicNotes = &notes
	actions := make([]apigen.ActionItem, 0, len(b.OpenActionItems))
	for _, a := range b.OpenActionItems {
		item := apigen.ActionItem{
			Id:        a.ID,
			BookingId: a.BookingID,
			Title:     a.Title,
			State:     apigen.ActionItemState(a.State),
			CreatedAt: a.CreatedAt,
		}
		if a.DueAt != nil {
			t := *a.DueAt
			item.DueAt = &t
		}
		actions = append(actions, item)
	}
	out.OpenActionItems = &actions
	if b.LatestGap != nil {
		gap := apigen.BriefGap{RoleId: b.LatestGap.RoleID, Items: make([]apigen.GapItem, 0, len(b.LatestGap.Items))}
		if b.LatestGap.RoleTitle != "" {
			t := b.LatestGap.RoleTitle
			gap.RoleTitle = &t
		}
		for _, it := range b.LatestGap.Items {
			gap.Items = append(gap.Items, apigen.GapItem{
				SkillId:       it.SkillID,
				RequiredLevel: it.RequiredLevel,
				CurrentLevel:  it.CurrentLevel,
				Gap:           it.Gap,
			})
		}
		out.LatestGap = &gap
	}
	if b.LastSession != nil {
		out.LastSession = &apigen.BriefLastSession{
			BookingId: b.LastSession.BookingID,
			Summary:   b.LastSession.Summary,
			EndedAt:   b.LastSession.EndedAt,
		}
	}
	if b.RecentSimulation != nil {
		out.RecentSimulation = &apigen.BriefSimulation{
			SimulationId: b.RecentSimulation.SimulationID,
			Score:        b.RecentSimulation.Score,
			CompletedAt:  b.RecentSimulation.CompletedAt,
		}
	}
	return out
}

// CancelBooking implements the matching API operation.
func (h *Handler) CancelBooking(ctx context.Context, req apigen.CancelBookingRequestObject) (apigen.CancelBookingResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	b, err := h.svc.CancelBooking(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.CancelBooking200JSONResponse(toBooking(b)), nil
}

// CompleteBooking implements the matching API operation.
func (h *Handler) CompleteBooking(ctx context.Context, req apigen.CompleteBookingRequestObject) (apigen.CompleteBookingResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	b, err := h.svc.CompleteBooking(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.CompleteBooking200JSONResponse(toBooking(b)), nil
}

// NoShowBooking implements the matching API operation.
func (h *Handler) NoShowBooking(ctx context.Context, req apigen.NoShowBookingRequestObject) (apigen.NoShowBookingResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	b, err := h.svc.NoShowBooking(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.NoShowBooking200JSONResponse(toBooking(b)), nil
}

// PutBookingMeetingLink implements the matching API operation.
func (h *Handler) PutBookingMeetingLink(ctx context.Context, req apigen.PutBookingMeetingLinkRequestObject) (apigen.PutBookingMeetingLinkResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	b, err := h.svc.UpdateMeetingLink(ctx, uid, req.Id, req.Body.MeetingUrl)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.PutBookingMeetingLink200JSONResponse(toBooking(b)), nil
}

// GetBookingNotes implements the matching API operation.
func (h *Handler) GetBookingNotes(ctx context.Context, req apigen.GetBookingNotesRequestObject) (apigen.GetBookingNotesResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	n, err := h.svc.GetSessionNotes(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.GetBookingNotes200JSONResponse(toSessionNotes(n)), nil
}

// PutBookingNotes implements the matching API operation.
func (h *Handler) PutBookingNotes(ctx context.Context, req apigen.PutBookingNotesRequestObject) (apigen.PutBookingNotesResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	expected := 0
	if req.Params.IfMatch != "" {
		v, err := strconv.Atoi(strings.Trim(req.Params.IfMatch, "\""))
		if err != nil || v < 0 {
			return nil, apperr.BadRequest("bad If-Match version")
		}
		expected = v
	}
	var ms, sn *string
	if req.Body.MentorSummary != nil {
		v := *req.Body.MentorSummary
		ms = &v
	}
	if req.Body.StudentNotes != nil {
		v := *req.Body.StudentNotes
		sn = &v
	}
	ver, err := h.svc.PutSessionNotes(ctx, uid, req.Id, ms, sn, expected)
	if err != nil {
		return nil, app.MapError(err)
	}
	n, err := h.svc.GetSessionNotes(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := toSessionNotes(n)
	out.Version = ver
	return apigen.PutBookingNotes200JSONResponse(out), nil
}

// ListActionItems implements the matching API operation.
func (h *Handler) ListActionItems(ctx context.Context, req apigen.ListActionItemsRequestObject) (apigen.ListActionItemsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	items, err := h.svc.ListActionItems(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := make([]apigen.ActionItem, 0, len(items))
	for _, a := range items {
		out = append(out, toActionItem(a))
	}
	return apigen.ListActionItems200JSONResponse(out), nil
}

// CreateActionItem implements the matching API operation.
func (h *Handler) CreateActionItem(ctx context.Context, req apigen.CreateActionItemRequestObject) (apigen.CreateActionItemResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	var dueAt *time.Time
	if req.Body.DueAt != nil {
		t := *req.Body.DueAt
		dueAt = &t
	}
	ai, err := h.svc.CreateActionItem(ctx, uid, req.Id, req.Body.Title, dueAt, nil)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.CreateActionItem201JSONResponse(toActionItem(ai)), nil
}

// PatchActionItem implements the matching API operation.
func (h *Handler) PatchActionItem(ctx context.Context, req apigen.PatchActionItemRequestObject) (apigen.PatchActionItemResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	state := domain.ActionItemOpen
	if req.Body.State != nil {
		state = domain.ActionItemState(*req.Body.State)
	}
	ai, err := h.svc.UpdateActionItem(ctx, uid, req.Id, state)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.PatchActionItem200JSONResponse(toActionItem(ai)), nil
}

// ListBookingFeedback implements the matching API operation.
func (h *Handler) ListBookingFeedback(ctx context.Context, req apigen.ListBookingFeedbackRequestObject) (apigen.ListBookingFeedbackResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	items, err := h.svc.ListFeedback(ctx, uid, req.Id)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := make([]apigen.Feedback, 0, len(items))
	for _, f := range items {
		out = append(out, toFeedback(f))
	}
	return apigen.ListBookingFeedback200JSONResponse(out), nil
}

// CreateBookingFeedback implements the matching API operation.
func (h *Handler) CreateBookingFeedback(ctx context.Context, req apigen.CreateBookingFeedbackRequestObject) (apigen.CreateBookingFeedbackResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	var comment *string
	if req.Body.Comment != nil {
		v := *req.Body.Comment
		comment = &v
	}
	var wouldRebook *bool
	if req.Body.WouldRebook != nil {
		v := *req.Body.WouldRebook
		wouldRebook = &v
	}
	if err := h.svc.CreateFeedback(ctx, uid, req.Id, req.Body.Rating, wouldRebook, comment); err != nil {
		return nil, app.MapError(err)
	}
	return apigen.CreateBookingFeedback201Response{}, nil
}

// ListMentors implements the matching API operation.
func (h *Handler) ListMentors(ctx context.Context, req apigen.ListMentorsRequestObject) (apigen.ListMentorsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	q := ""
	if req.Params.Q != nil {
		q = *req.Params.Q
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	cards, err := h.svc.DiscoverMentors(ctx, q, limit)
	if err != nil {
		return nil, app.MapError(err)
	}
	out := make([]apigen.MentorCard, 0, len(cards))
	for _, c := range cards {
		out = append(out, toMentorCard(c))
	}
	return apigen.ListMentors200JSONResponse{Items: out}, nil
}

// RequestBookingReschedule implements POST /v1/bookings/{id}/reschedule (D-19).
func (h *Handler) RequestBookingReschedule(ctx context.Context, req apigen.RequestBookingRescheduleRequestObject) (apigen.RequestBookingRescheduleResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	store := h.svc.LifecycleStore()
	if store == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "rescheduling is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	r, err := h.svc.RequestReschedule(ctx, store, uid, req.Id, req.Body.ProposedStart, int(req.Body.Minutes))
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.RequestBookingReschedule201JSONResponse{
		Id:            r.ID,
		BookingId:     r.BookingID,
		RequestedBy:   r.RequestedBy,
		ProposedStart: r.ProposedStart,
		ProposedEnd:   r.ProposedEnd,
		State:         apigen.RequestBookingReschedule201JSONResponseBodyState(r.State),
	}, nil
}

// DecideBookingReschedule implements POST /v1/bookings/{id}/reschedule/{requestId}/decision (D-19).
func (h *Handler) DecideBookingReschedule(ctx context.Context, req apigen.DecideBookingRescheduleRequestObject) (apigen.DecideBookingRescheduleResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	store := h.svc.LifecycleStore()
	if store == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "rescheduling is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	r, err := h.svc.DecideReschedule(ctx, store, uid, req.Id, req.RequestId, req.Body.Accept)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.DecideBookingReschedule200JSONResponse{
		Id:        r.ID,
		BookingId: r.BookingID,
		State:     apigen.DecideBookingReschedule200JSONResponseBodyState(r.State),
	}, nil
}

// ObjectBookingCompletion implements POST /v1/bookings/{id}/complete/object (D-26, D-38).
func (h *Handler) ObjectBookingCompletion(ctx context.Context, req apigen.ObjectBookingCompletionRequestObject) (apigen.ObjectBookingCompletionResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	store := h.svc.LifecycleStore()
	if store == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "completion objection is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	if err := h.svc.ObjectCompletion(ctx, store, uid, req.Id, req.Body.Reason); err != nil {
		return nil, app.MapError(err)
	}
	return apigen.ObjectBookingCompletion204Response{}, nil
}

// ReplyToBookingFeedback implements POST /v1/bookings/{id}/feedback/reply (D-08).
func (h *Handler) ReplyToBookingFeedback(ctx context.Context, req apigen.ReplyToBookingFeedbackRequestObject) (apigen.ReplyToBookingFeedbackResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	store := h.svc.LifecycleStore()
	if store == nil {
		return nil, apperr.Wrap(apperr.KindUnavailable, "unavailable", "rating reply is not configured", nil)
	}
	if req.Body == nil {
		return nil, apperr.Wrap(apperr.KindValidation, "validation_failed", "request body is required", nil)
	}
	reply, err := h.svc.ReplyToRating(ctx, store, uid, req.Id, req.Body.Body)
	if err != nil {
		return nil, app.MapError(err)
	}
	return apigen.ReplyToBookingFeedback201JSONResponse{
		BookingId: reply.BookingID,
		MentorId:  reply.MentorID,
		Body:      reply.Body,
		CreatedAt: reply.CreatedAt,
	}, nil
}
