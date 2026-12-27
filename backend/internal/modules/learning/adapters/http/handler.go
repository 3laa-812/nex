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
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// Handler implements the learning HTTP operations.
type Handler struct {
	log     *slog.Logger
	svc     *app.Service
	tx      db.TxRunner
	targets TargetsStore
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
	out, err := h.doUpdateTopicProgress(ctx, uid, req.Id, req.Params.TopicId, req.Body, req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateTopicProgress200JSONResponse(out), nil
}

// UpdateMyTopicProgress implements PUT /v1/me/roadmaps/{id}/topics/{topicId}.
func (h *Handler) UpdateMyTopicProgress(ctx context.Context, req apigen.UpdateMyTopicProgressRequestObject) (apigen.UpdateMyTopicProgressResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	out, err := h.doUpdateTopicProgress(ctx, uid, req.Id, req.TopicId, req.Body, req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	return apigen.UpdateMyTopicProgress200JSONResponse(out), nil
}

func (h *Handler) doUpdateTopicProgress(ctx context.Context, uid, roadmapID, topicID uuid.UUID, body *apigen.TopicProgressUpdate, ifMatch string) (apigen.TopicProgress, error) {
	if body == nil {
		return apigen.TopicProgress{}, apperr.BadRequest("missing body")
	}
	status := domain.TopicNotStarted
	if body.Status != nil {
		status = domain.TopicStatus(*body.Status)
	}
	note := ""
	if body.Note != nil {
		note = *body.Note
	}
	expected := 0
	if ifMatch != "" {
		raw := strings.Trim(strings.TrimSpace(ifMatch), `"`)
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return apigen.TopicProgress{}, apperr.BadRequest("If-Match must be the ETag from the last read")
		}
		expected = n
	}
	tp, err := h.svc.UpdateTopicProgress(ctx, uid, roadmapID, topicID, status, note, expected)
	if err != nil {
		return apigen.TopicProgress{}, app.Translate(err)
	}
	return topicProgressView(tp), nil
}

func topicProgressView(tp domain.TopicProgress) apigen.TopicProgress {
	return apigen.TopicProgress{
		TopicId:   tp.TopicID,
		Status:    apigen.TopicProgressStatus(tp.Status),
		Note:      &tp.Note,
		Version:   tp.Version,
		UpdatedAt: tp.UpdatedAt,
	}
}

func studentRoadmapView(rm domain.StudentRoadmap) apigen.StudentRoadmap {
	out := apigen.StudentRoadmap{
		Id:             rm.ID,
		RoadmapId:      rm.RoadmapID,
		RoadmapVersion: rm.RoadmapVersion,
		Status:         apigen.StudentRoadmapStatus(rm.Status),
		CreatedAt:      rm.CreatedAt,
	}
	if rm.TargetDate != nil {
		out.TargetDate = &openapi_types.Date{Time: rm.TargetDate.UTC()}
	}
	return out
}

// ListMyRoadmaps implements GET /v1/me/roadmaps.
func (h *Handler) ListMyRoadmaps(ctx context.Context, _ apigen.ListMyRoadmapsRequestObject) (apigen.ListMyRoadmapsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	items, err := h.svc.ListStudentRoadmaps(ctx, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	out := make([]apigen.StudentRoadmap, 0, len(items))
	for _, rm := range items {
		out = append(out, studentRoadmapView(rm))
	}
	return apigen.ListMyRoadmaps200JSONResponse(apigen.StudentRoadmapList{Items: out}), nil
}

// StartRoadmap implements POST /v1/me/roadmaps.
func (h *Handler) StartRoadmap(ctx context.Context, req apigen.StartRoadmapRequestObject) (apigen.StartRoadmapResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	var target *time.Time
	if req.Body.TargetDate != nil {
		t := req.Body.TargetDate.UTC()
		target = &t
	}
	rm, err := h.svc.StartRoadmap(ctx, uid, req.Body.RoadmapId, target)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.StartRoadmap201JSONResponse(studentRoadmapView(rm)), nil
}

// GetMyRoadmap implements GET /v1/me/roadmaps/{id}.
func (h *Handler) GetMyRoadmap(ctx context.Context, req apigen.GetMyRoadmapRequestObject) (apigen.GetMyRoadmapResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	rm, progress, err := h.svc.GetStudentRoadmap(ctx, uid, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	topics := make([]apigen.TopicProgress, 0, len(progress))
	for _, tp := range progress {
		topics = append(topics, topicProgressView(tp))
	}
	out := apigen.StudentRoadmapDetail{
		Id:             rm.ID,
		RoadmapId:      rm.RoadmapID,
		RoadmapVersion: rm.RoadmapVersion,
		Status:         apigen.StudentRoadmapDetailStatus(rm.Status),
		CreatedAt:      rm.CreatedAt,
		Topics:         topics,
	}
	if rm.TargetDate != nil {
		out.TargetDate = &openapi_types.Date{Time: rm.TargetDate.UTC()}
	}
	return apigen.GetMyRoadmap200JSONResponse(out), nil
}

// AddTopicNote implements POST /v1/me/topics/{topicId}/notes.
func (h *Handler) AddTopicNote(ctx context.Context, req apigen.AddTopicNoteRequestObject) (apigen.AddTopicNoteResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	note, err := h.svc.AppendTopicNote(ctx, uid, req.TopicId, req.Body.ClientId, req.Body.Body)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.AddTopicNote201JSONResponse(apigen.TopicNote{
		Id:        note.ID,
		TopicId:   note.TopicID,
		ClientId:  note.ClientID,
		Body:      note.Body,
		CreatedAt: note.CreatedAt,
	}), nil
}

// GetStreak implements GET /v1/me/streak.
func (h *Handler) GetStreak(ctx context.Context, _ apigen.GetStreakRequestObject) (apigen.GetStreakResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	st, err := h.svc.GetStreak(ctx, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.GetStreak200JSONResponse(apigen.Streak{
		CurrentStreak: st.Current, LongestStreak: st.Longest, FreezesLeft: st.FreezesLeft,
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
	st, err := h.svc.GetStreak(ctx, uid)
	if err != nil {
		return nil, app.Translate(err)
	}
	freezes := st.FreezesLeft
	return apigen.GetActivity200JSONResponse(apigen.ActivitySummary{
		CurrentStreak: st.Current,
		LongestStreak: st.Longest,
		FreezesLeft:   &freezes,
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
	recs, err := h.svc.AdvisorRecommendations(ctx, uid, r)
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.AdvisorRecommendation, 0, len(recs))
	for _, rec := range recs {
		items = append(items, apigen.AdvisorRecommendation{
			RoadmapId: rec.RoadmapID,
			Slug:      rec.Slug,
			Title:     rec.Title,
			Score:     rec.Score,
			Reasons:   rec.Reasons,
		})
	}
	return apigen.GetAdvisorRecommendations200JSONResponse(apigen.AdvisorRecommendationList{Items: items}), nil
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
			Score:     r.Score,
			Reasons:   r.Reasons,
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
