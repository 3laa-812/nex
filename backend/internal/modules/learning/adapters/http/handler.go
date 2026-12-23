// Package http is the learning module HTTP adapter.
package http

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/3laa-812/nex/backend/internal/modules/learning/app"
	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// Handler implements the learning HTTP operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the learning service.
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

// GetRoadmapProgress implements the matching API operation.
func (h *Handler) GetRoadmapProgress(ctx context.Context, req apigen.GetRoadmapProgressRequestObject) (apigen.GetRoadmapProgressResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	items, err := h.svc.GetRoadmapProgress(ctx, uid, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	topics := make([]apigen.TopicProgress, 0, len(items))
	for _, tp := range items {
		note := tp.Note
		topics = append(topics, apigen.TopicProgress{
			TopicId:   tp.TopicID,
			Status:    apigen.TopicProgressStatus(tp.Status),
			Note:      &note,
			Version:   tp.Version,
			UpdatedAt: tp.UpdatedAt,
		})
	}
	return apigen.GetRoadmapProgress200JSONResponse(apigen.RoadmapProgress{RoadmapId: req.Id, Topics: topics}), nil
}

// UpdateTopicProgress implements the matching API operation.
func (h *Handler) UpdateTopicProgress(ctx context.Context, req apigen.UpdateTopicProgressRequestObject) (apigen.UpdateTopicProgressResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	status := domain.TopicStatus("")
	if req.Body.Status != nil {
		status = domain.TopicStatus(*req.Body.Status)
	} else {
		status = domain.TopicNotStarted
	}
	note := ""
	if req.Body.Note != nil {
		note = *req.Body.Note
	}
	ifMatch := ""
	if req.Params.IfMatch != "" {
		ifMatch = req.Params.IfMatch
	}
	expected := 0
	if ifMatch != "" {
		raw := strings.Trim(strings.TrimSpace(ifMatch), `"`)
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return nil, apperr.BadRequest("If-Match must be the ETag from the last read")
		}
		expected = n
	}
	// For a brand-new topic progress row the client may omit If-Match; treat 0 as insert.
	tp, err := h.svc.UpdateTopicProgress(ctx, uid, req.Id, req.Params.TopicId, status, note, expected)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.UpdateTopicProgress200JSONResponse(apigen.TopicProgress{
		TopicId:   tp.TopicID,
		Status:    apigen.TopicProgressStatus(tp.Status),
		Note:      &tp.Note,
		Version:   tp.Version,
		UpdatedAt: tp.UpdatedAt,
	}), nil
}

// GetActivity implements the matching API operation.
func (h *Handler) GetActivity(ctx context.Context, req apigen.GetActivityRequestObject) (apigen.GetActivityResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	days := 30
	if req.Params.Days != nil {
		days = *req.Params.Days
	}
	items, err := h.svc.GetActivity(ctx, uid, days)
	if err != nil {
		return nil, app.Translate(err)
	}
	outDays := make([]apigen.ActivityDay, 0, len(items))
	for _, d := range items {
		outDays = append(outDays, apigen.ActivityDay{
			Day:   openapi_types.Date{Time: d.Day.UTC()},
			Count: d.Count,
		})
	}
	// compute streaks
	current, longest := streaks(items)
	return apigen.GetActivity200JSONResponse(apigen.ActivitySummary{
		CurrentStreak: current,
		LongestStreak: longest,
		Days:          outDays,
	}), nil
}

// GetAdvisorRecommendations implements the matching API operation.
func (h *Handler) GetAdvisorRecommendations(ctx context.Context, req apigen.GetAdvisorRecommendationsRequestObject) (apigen.GetAdvisorRecommendationsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	r := domain.AdvisorRequest{}
	if req.Body.TrackId != nil {
		id := *req.Body.TrackId
		r.TrackID = &id
	}
	if req.Body.Level != nil {
		r.Level = *req.Body.Level
	}
	if req.Body.Goals != nil {
		r.Goals = *req.Body.Goals
	}
	if req.Body.WeeklyHours != nil {
		r.WeeklyHours = *req.Body.WeeklyHours
	}
	recs, err := h.svc.AdvisorRecommendations(ctx, r)
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.AdvisorRecommendation, 0, len(recs))
	for _, rec := range recs {
		items = append(items, apigen.AdvisorRecommendation{
			RoadmapId: rec.RoadmapID,
			Slug:      rec.Slug,
			Title:     rec.Title,
			Reason:    rec.Reason,
		})
	}
	return apigen.GetAdvisorRecommendations200JSONResponse(apigen.AdvisorRecommendationList{Items: items}), nil
}

func streaks(days []domain.ActivityDay) (int, int) {
	// days sorted ascending by day
	daySet := map[string]bool{}
	for _, d := range days {
		if d.Count > 0 {
			daySet[d.Day.UTC().Format("2006-01-02")] = true
		}
	}
	longest := 0
	current := 0
	// iterate from earliest to latest
	// compute longest consecutive run
	run := 0
	var prev time.Time
	hasPrev := false
	for _, d := range days {
		if d.Count <= 0 {
			run = 0
			hasPrev = false
			continue
		}
		day := d.Day.UTC().Truncate(24 * time.Hour)
		if !hasPrev || day.Sub(prev) == 24*time.Hour {
			run++
		} else if day.Sub(prev) > 24*time.Hour {
			run = 1
		}
		if run > longest {
			longest = run
		}
		prev = day
		hasPrev = true
	}
	// current streak: consecutive days ending today or yesterday
	today := time.Now().UTC().Truncate(24 * time.Hour)
	cur := 0
	for i := 0; i < 365; i++ {
		day := today.AddDate(0, 0, -i)
		if daySet[day.Format("2006-01-02")] {
			cur++
		} else {
			if i == 0 {
				// allow starting from yesterday
				continue
			}
			break
		}
	}
	// adjust: if today missing, start yesterday
	if !daySet[today.Format("2006-01-02")] {
		cur = 0
		for i := 1; i <= 365; i++ {
			day := today.AddDate(0, 0, -i)
			if daySet[day.Format("2006-01-02")] {
				cur++
			} else {
				break
			}
		}
	}
	current = cur
	return current, longest
}

// GetSkillState returns the caller's per-skill state.
func (h *Handler) GetSkillState(ctx context.Context, _ apigen.GetSkillStateRequestObject) (apigen.GetSkillStateResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	userID := uid
	states, err := h.svc.GetSkillState(ctx, userID)
	if err != nil {
		return nil, err
	}
	items := make([]apigen.SkillState, 0, len(states))
	for _, st := range states {
		conf := float32(st.Confidence)
		items = append(items, apigen.SkillState{
			SkillId:    st.SkillID,
			Level:      st.Level,
			Confidence: &conf,
			UpdatedAt:  st.UpdatedAt,
		})
	}
	return apigen.GetSkillState200JSONResponse{Items: items}, nil
}

// GetGapReport returns the gap between the caller's skills and a target role.
func (h *Handler) GetGapReport(ctx context.Context, r apigen.GetGapReportRequestObject) (apigen.GetGapReportResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	userID := uid
	report, err := h.svc.GetGapReport(ctx, userID, r.Params.Role)
	if err != nil {
		return nil, err
	}
	items := make([]apigen.GapItem, 0, len(report.Items))
	for _, it := range report.Items {
		items = append(items, apigen.GapItem{
			SkillId:       it.SkillID,
			RequiredLevel: it.RequiredLevel,
			CurrentLevel:  it.CurrentLevel,
			Gap:           it.Gap,
		})
	}
	return apigen.GetGapReport200JSONResponse{RoleId: report.RoleID, Items: items}, nil
}

// GetDashboard returns the composed learning dashboard.
func (h *Handler) GetDashboard(ctx context.Context, _ apigen.GetDashboardRequestObject) (apigen.GetDashboardResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	d, err := h.svc.GetDashboard(ctx, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	// activity
	outDays := make([]apigen.ActivityDay, 0, len(d.Activity.Days))
	for _, day := range d.Activity.Days {
		outDays = append(outDays, apigen.ActivityDay{
			Day:   openapi_types.Date{Time: day.Day.UTC()},
			Count: day.Count,
		})
	}
	// skills
	skillItems := make([]apigen.SkillState, 0, len(d.Skills))
	for _, st := range d.Skills {
		conf := float32(st.Confidence)
		skillItems = append(skillItems, apigen.SkillState{
			SkillId:    st.SkillID,
			Level:      st.Level,
			Confidence: &conf,
			UpdatedAt:  st.UpdatedAt,
		})
	}
	// recommendations
	recItems := make([]apigen.AdvisorRecommendation, 0, len(d.Recommendations))
	for _, r := range d.Recommendations {
		recItems = append(recItems, apigen.AdvisorRecommendation{
			RoadmapId: r.RoadmapID,
			Slug:      r.Slug,
			Title:     r.Title,
			Reason:    r.Reason,
		})
	}
	// mentoring
	mentoringItems := make([]apigen.Booking, 0, len(d.UpcomingMentoring))
	for _, b := range d.UpcomingMentoring {
		item := apigen.Booking{
			Id:         b.ID,
			MentorId:   b.MentorID,
			StudentId:  b.StudentID,
			Start:      b.Start,
			End:        b.End,
			Kind:       b.Kind,
			State:      apigen.BookingState(b.State),
			MeetingUrl: b.MeetingURL,
		}
		mentoringItems = append(mentoringItems, item)
	}
	actionItems := make([]apigen.ActionItem, 0, len(d.OpenActionItems))
	for _, a := range d.OpenActionItems {
		ai := apigen.ActionItem{
			Id:        a.ID,
			BookingId: a.BookingID,
			Title:     a.Title,
			State:     apigen.ActionItemState(a.State),
			CreatedAt: a.CreatedAt,
		}
		if a.DueAt != nil {
			t := *a.DueAt
			ai.DueAt = &t
		}
		actionItems = append(actionItems, ai)
	}
	return apigen.GetDashboard200JSONResponse(apigen.Dashboard{
		Activity: apigen.ActivitySummary{
			CurrentStreak: d.Activity.CurrentStreak,
			LongestStreak: d.Activity.LongestStreak,
			Days:          outDays,
		},
		Skills:            apigen.SkillStateList{Items: skillItems},
		Recommendations:   apigen.AdvisorRecommendationList{Items: recItems},
		UpcomingMentoring: &mentoringItems,
		OpenActionItems:   &actionItems,
	}), nil
}
