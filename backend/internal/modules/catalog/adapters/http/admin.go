package http

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/app"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// The admin CMS writes. A caller needs the admin role; the router enforces it,
// and the handler still needs the caller id as the publisher.

// ---- roadmaps ----

// ListAdminRoadmaps implements the matching API operation.
func (h *Handler) ListAdminRoadmaps(ctx context.Context, req apigen.ListAdminRoadmapsRequestObject) (apigen.ListAdminRoadmapsResponseObject, error) {
	var status *domain.RoadmapStatus
	if req.Params.Status != nil {
		s := domain.RoadmapStatus(*req.Params.Status)
		status = &s
	}
	page, err := h.svc.ListRoadmapsAdmin(ctx, status, query(nil, req.Params.Cursor, req.Params.Limit))
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.RoadmapAdminSummary, 0, len(page.Items))
	for _, summary := range page.Items {
		items = append(items, toAdminSummary(summary))
	}
	return apigen.ListAdminRoadmaps200JSONResponse{
		Items:      items,
		NextCursor: cursorOrNull(page.NextCursor),
	}, nil
}

// CreateRoadmap implements the matching API operation.
func (h *Handler) CreateRoadmap(ctx context.Context, req apigen.CreateRoadmapRequestObject) (apigen.CreateRoadmapResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	in, err := roadmapInput(*req.Body)
	if err != nil {
		return nil, err
	}
	rm, err := h.svc.CreateRoadmap(ctx, in)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.CreateRoadmap201JSONResponse{
		Body:    toAdminRoadmap(rm),
		Headers: apigen.CreateRoadmap201ResponseHeaders{ETag: header(etagFor(rm.Version))},
	}, nil
}

// GetAdminRoadmap implements the matching API operation.
func (h *Handler) GetAdminRoadmap(ctx context.Context, req apigen.GetAdminRoadmapRequestObject) (apigen.GetAdminRoadmapResponseObject, error) {
	rm, err := h.svc.GetRoadmapAdmin(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.GetAdminRoadmap200JSONResponse{
		Body:    toAdminRoadmap(rm),
		Headers: apigen.GetAdminRoadmap200ResponseHeaders{ETag: header(etagFor(rm.Version))},
	}, nil
}

// PutAdminRoadmap implements the matching API operation.
func (h *Handler) PutAdminRoadmap(ctx context.Context, req apigen.PutAdminRoadmapRequestObject) (apigen.PutAdminRoadmapResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	expected, err := parseVersion(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	in, err := roadmapInput(*req.Body)
	if err != nil {
		return nil, err
	}
	rm, err := h.svc.UpdateRoadmap(ctx, req.Id, in, expected)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.PutAdminRoadmap200JSONResponse{
		Body:    toAdminRoadmap(rm),
		Headers: apigen.PutAdminRoadmap200ResponseHeaders{ETag: header(etagFor(rm.Version))},
	}, nil
}

// SubmitRoadmapReview implements the matching API operation.
func (h *Handler) SubmitRoadmapReview(ctx context.Context, req apigen.SubmitRoadmapReviewRequestObject) (apigen.SubmitRoadmapReviewResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	rm, err := h.svc.SubmitReview(ctx, req.Id, req.Body.ReviewedBy)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.SubmitRoadmapReview200JSONResponse(toAdminRoadmap(rm)), nil
}

// PublishRoadmap implements the matching API operation.
func (h *Handler) PublishRoadmap(ctx context.Context, req apigen.PublishRoadmapRequestObject) (apigen.PublishRoadmapResponseObject, error) {
	rm, err := h.svc.PublishRoadmap(ctx, req.Id, callerID(ctx))
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.PublishRoadmap200JSONResponse(toAdminRoadmap(rm)), nil
}

// ---- rubrics ----

// ListAdminRubrics implements the matching API operation.
func (h *Handler) ListAdminRubrics(ctx context.Context, req apigen.ListAdminRubricsRequestObject) (apigen.ListAdminRubricsResponseObject, error) {
	var status *domain.RubricStatus
	if req.Params.Status != nil {
		s := domain.RubricStatus(*req.Params.Status)
		status = &s
	}
	page, err := h.svc.ListRubrics(ctx, status, query(nil, req.Params.Cursor, req.Params.Limit))
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.Rubric, 0, len(page.Items))
	for _, rubric := range page.Items {
		items = append(items, toRubric(rubric))
	}
	return apigen.ListAdminRubrics200JSONResponse{
		Items:      items,
		NextCursor: cursorOrNull(page.NextCursor),
	}, nil
}

// CreateRubric implements the matching API operation.
func (h *Handler) CreateRubric(ctx context.Context, req apigen.CreateRubricRequestObject) (apigen.CreateRubricResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	rubric, err := h.svc.CreateRubric(ctx, rubricInput(*req.Body))
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.CreateRubric201JSONResponse{
		Body:    toRubric(rubric),
		Headers: apigen.CreateRubric201ResponseHeaders{ETag: header(rubricETag(rubric))},
	}, nil
}

// GetAdminRubric implements the matching API operation.
func (h *Handler) GetAdminRubric(ctx context.Context, req apigen.GetAdminRubricRequestObject) (apigen.GetAdminRubricResponseObject, error) {
	rubric, err := h.svc.GetRubric(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.GetAdminRubric200JSONResponse{
		Body:    toRubric(rubric),
		Headers: apigen.GetAdminRubric200ResponseHeaders{ETag: header(rubricETag(rubric))},
	}, nil
}

// PutAdminRubric implements the matching API operation.
func (h *Handler) PutAdminRubric(ctx context.Context, req apigen.PutAdminRubricRequestObject) (apigen.PutAdminRubricResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	expected, err := parseRubricVersion(req.Params.IfMatch)
	if err != nil {
		return nil, err
	}
	rubric, err := h.svc.UpdateRubric(ctx, req.Id, rubricInput(*req.Body), expected)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.PutAdminRubric200JSONResponse{
		Body:    toRubric(rubric),
		Headers: apigen.PutAdminRubric200ResponseHeaders{ETag: header(rubricETag(rubric))},
	}, nil
}

// PublishRubric implements the matching API operation.
func (h *Handler) PublishRubric(ctx context.Context, req apigen.PublishRubricRequestObject) (apigen.PublishRubricResponseObject, error) {
	rubric, err := h.svc.PublishRubric(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.PublishRubric200JSONResponse(toRubric(rubric)), nil
}

// ---- helpers ----

// callerID returns the authenticated caller. The router rejects a request
// without the admin role, so a zero id never reaches a write.
func callerID(ctx context.Context) uuid.UUID {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return uuid.Nil
	}
	return p.UserID
}

func cursorOrNull(cursor *string) nullable.Nullable[string] {
	if cursor == nil {
		return nullable.NewNullNullable[string]()
	}
	return nullable.NewNullableWithValue(*cursor)
}

// parseVersion reads the working-copy version from an If-Match header.
func parseVersion(ifMatch string) (int, error) {
	raw := strings.Trim(strings.TrimSpace(ifMatch), `"`)
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, apperr.BadRequest("If-Match must be the ETag from the last read")
	}
	return n, nil
}

// rubricETag is the update time in nanoseconds: the ETag of a rubric version.
func rubricETag(r domain.Rubric) string {
	return `"` + strconv.FormatInt(r.UpdatedAt.UnixNano(), 10) + `"`
}

// parseRubricVersion reads the ETag of a rubric version from If-Match.
func parseRubricVersion(ifMatch string) (time.Time, error) {
	raw := strings.Trim(strings.TrimSpace(ifMatch), `"`)
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n <= 0 {
		return time.Time{}, apperr.BadRequest("If-Match must be the ETag from the last read")
	}
	return time.Unix(0, n).UTC(), nil
}

// roadmapInput maps the wire input to the app input.
func roadmapInput(in apigen.RoadmapInput) (app.RoadmapInput, error) {
	out := app.RoadmapInput{
		TrackID: in.TrackId,
		Slug:    in.Slug,
		Title:   toDomainText(in.Title),
	}
	if in.Summary != nil {
		out.Summary = toDomainText(*in.Summary)
	}
	if in.AdvisorMeta != nil {
		out.AdvisorMeta = toDomainMeta(*in.AdvisorMeta)
	}
	out.Stages = make([]domain.Stage, 0, len(in.Stages))
	for _, stage := range in.Stages {
		item := domain.Stage{
			Position: stage.Position,
			Title:    toDomainText(stage.Title),
			Topics:   make([]domain.Topic, 0, len(stage.Topics)),
		}
		if stage.Id != nil {
			item.ID = *stage.Id
		}
		for _, topic := range stage.Topics {
			item.Topics = append(item.Topics, toDomainTopic(topic))
		}
		out.Stages = append(out.Stages, item)
	}
	return out, nil
}

func toDomainMeta(m apigen.AdvisorMeta) domain.AdvisorMeta {
	out := domain.AdvisorMeta{
		Goals:            []string{},
		WeeklyHoursMin:   intOrZero(m.WeeklyHoursMin),
		WeeklyHoursIdeal: intOrZero(m.WeeklyHoursIdeal),
	}
	if m.Levels != nil {
		for _, level := range *m.Levels {
			out.Levels = append(out.Levels, domain.AdvisorLevel(level))
		}
	}
	if m.Goals != nil {
		for _, goal := range *m.Goals {
			out.Goals = append(out.Goals, string(goal))
		}
	}
	return out
}

func intOrZero(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func toDomainTopic(in apigen.RoadmapTopicInput) domain.Topic {
	out := domain.Topic{
		Position:  in.Position,
		Title:     toDomainText(in.Title),
		SkillIDs:  []uuid.UUID{},
		Resources: []domain.Resource{},
	}
	if in.Id != nil {
		out.ID = *in.Id
	}
	if in.Description != nil {
		out.Description = toDomainText(*in.Description)
	}
	if in.Outcome != nil {
		out.Outcome = toDomainText(*in.Outcome)
	}
	if v, err := in.EstMinutes.Get(); err == nil {
		minutes := v
		out.EstMinutes = &minutes
	}
	if in.SkillIds != nil {
		out.SkillIDs = *in.SkillIds
	}
	if in.Resources != nil {
		for _, resource := range *in.Resources {
			out.Resources = append(out.Resources, domain.Resource{
				Title: toDomainText(resource.Title),
				URL:   resource.Url,
			})
		}
	}
	return out
}

// rubricInput maps the wire input to the app input.
func rubricInput(in apigen.RubricInput) app.RubricInput {
	out := app.RubricInput{
		Slug:     in.Slug,
		Title:    toDomainText(in.Title),
		Criteria: make([]domain.Criterion, 0, len(in.Criteria)),
	}
	for _, criterion := range in.Criteria {
		item := domain.Criterion{
			Key:     criterion.Key,
			Label:   toDomainText(criterion.Label),
			SkillID: criterion.SkillId,
			Weight:  criterion.Weight,
			Levels:  make([]domain.Level, 0, len(criterion.Levels)),
		}
		for _, level := range criterion.Levels {
			item.Levels = append(item.Levels, domain.Level{
				Score:       level.Score,
				Description: toDomainText(level.Description),
			})
		}
		out.Criteria = append(out.Criteria, item)
	}
	return out
}

func toDomainText(t apigen.LocalizedText) domain.LocalizedText {
	return domain.LocalizedText{AR: t.Ar, EN: t.En}
}

// ---- wire mapping (admin) ----

func toAdminSummary(s domain.Summary) apigen.RoadmapAdminSummary {
	return apigen.RoadmapAdminSummary{
		Id:             s.ID,
		TrackId:        s.TrackID,
		Slug:           s.Slug,
		Title:          toText(s.Title),
		Status:         apigen.RoadmapStatus(s.Status),
		CurrentVersion: s.CurrentVersion,
		Version:        s.Version,
		UpdatedAt:      s.UpdatedAt,
	}
}

func toAdminRoadmap(r domain.Roadmap) apigen.RoadmapAdmin {
	out := apigen.RoadmapAdmin{
		Id:             r.ID,
		TrackId:        r.TrackID,
		Slug:           r.Slug,
		Title:          toText(r.Title),
		Summary:        headerText(r.Summary),
		AdvisorMeta:    toWireMeta(r.AdvisorMeta),
		Status:         apigen.RoadmapStatus(r.Status),
		CurrentVersion: r.CurrentVersion,
		Version:        r.Version,
		Stages:         toStages(r.Stages),
		UpdatedAt:      r.UpdatedAt,
	}
	if r.ReviewedBy != nil {
		out.ReviewedBy = nullable.NewNullableWithValue(*r.ReviewedBy)
	}
	if r.ReviewedAt != nil {
		out.ReviewedAt = nullable.NewNullableWithValue(*r.ReviewedAt)
	}
	if r.ReviewExpiresAt != nil {
		out.ReviewExpiresAt = nullable.NewNullableWithValue(*r.ReviewExpiresAt)
	}
	return out
}

func headerText(t domain.LocalizedText) *apigen.LocalizedText {
	wire := toText(t)
	return &wire
}

func toWireMeta(m domain.AdvisorMeta) *apigen.AdvisorMeta {
	levels := make([]apigen.AdvisorLevel, 0, len(m.Levels))
	for _, level := range m.Levels {
		levels = append(levels, apigen.AdvisorLevel(level))
	}
	goals := make([]apigen.Goal, 0, len(m.Goals))
	for _, goal := range m.Goals {
		goals = append(goals, apigen.Goal(goal))
	}
	hoursMin, hoursIdeal := m.WeeklyHoursMin, m.WeeklyHoursIdeal
	return &apigen.AdvisorMeta{
		Levels:           &levels,
		Goals:            &goals,
		WeeklyHoursMin:   &hoursMin,
		WeeklyHoursIdeal: &hoursIdeal,
	}
}

func toStages(stages []domain.Stage) []apigen.RoadmapStage {
	out := make([]apigen.RoadmapStage, 0, len(stages))
	for _, stage := range stages {
		out = append(out, apigen.RoadmapStage{
			Id:       stage.ID,
			Position: stage.Position,
			Title:    toText(stage.Title),
			Topics:   toTopics(stage.Topics),
		})
	}
	return out
}

func toRubric(r domain.Rubric) apigen.Rubric {
	criteria := make([]apigen.RubricCriterion, 0, len(r.Criteria))
	for _, criterion := range r.Criteria {
		levels := make([]apigen.RubricLevel, 0, len(criterion.Levels))
		for _, level := range criterion.Levels {
			levels = append(levels, apigen.RubricLevel{
				Score:       level.Score,
				Description: toText(level.Description),
			})
		}
		criteria = append(criteria, apigen.RubricCriterion{
			Key:     criterion.Key,
			Label:   toText(criterion.Label),
			SkillId: criterion.SkillID,
			Weight:  criterion.Weight,
			Levels:  levels,
		})
	}
	return apigen.Rubric{
		Id:       r.ID,
		Slug:     r.Slug,
		Version:  r.Version,
		Title:    toText(r.Title),
		Status:   apigen.RubricStatus(r.Status),
		Criteria: criteria,
	}
}
