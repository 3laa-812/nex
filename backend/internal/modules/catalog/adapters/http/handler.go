// Package http is the catalog module's HTTP adapter. It implements the public
// catalog operations of the generated strict interface and translates between
// wire types and app types.
package http

import (
	"context"
	"log/slog"
	"strconv"
	"strings"

	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/3laa-812/nex/backend/internal/modules/catalog/app"
	"github.com/3laa-812/nex/backend/internal/modules/catalog/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

// Cache-Control values for the public reads. Lists change only on publish;
// snapshots let a client revalidate with the ETag.
const (
	listCacheControl     = "public, max-age=60, stale-while-revalidate=300"
	snapshotCacheControl = "public, max-age=60, stale-while-revalidate=600"
)

// Handler implements the public catalog operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the catalog service.
func New(log *slog.Logger, svc *app.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

// ListTracks implements the matching API operation.
func (h *Handler) ListTracks(ctx context.Context, _ apigen.ListTracksRequestObject) (apigen.ListTracksResponseObject, error) {
	tracks, err := h.svc.Tracks(ctx)
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.Track, 0, len(tracks))
	for _, track := range tracks {
		items = append(items, toTrack(track))
	}
	return apigen.ListTracks200JSONResponse{
		Body:    apigen.TrackList{Items: items},
		Headers: apigen.ListTracks200ResponseHeaders{CacheControl: header(listCacheControl)},
	}, nil
}

// ListSkills implements the matching API operation.
func (h *Handler) ListSkills(ctx context.Context, req apigen.ListSkillsRequestObject) (apigen.ListSkillsResponseObject, error) {
	page, err := h.svc.Skills(ctx, query(req.Params.TrackId, req.Params.Cursor, req.Params.Limit))
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.Skill, 0, len(page.Items))
	for _, skill := range page.Items {
		items = append(items, toSkill(skill))
	}
	body := apigen.SkillPage{Items: items}
	if page.NextCursor != nil {
		body.NextCursor = nullable.NewNullableWithValue(*page.NextCursor)
	} else {
		body.NextCursor = nullable.NewNullNullable[string]()
	}
	return apigen.ListSkills200JSONResponse{
		Body:    body,
		Headers: apigen.ListSkills200ResponseHeaders{CacheControl: header(listCacheControl)},
	}, nil
}

// ListJobRoles implements the matching API operation.
func (h *Handler) ListJobRoles(ctx context.Context, req apigen.ListJobRolesRequestObject) (apigen.ListJobRolesResponseObject, error) {
	page, err := h.svc.JobRoles(ctx, query(req.Params.TrackId, req.Params.Cursor, req.Params.Limit))
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.JobRole, 0, len(page.Items))
	for _, role := range page.Items {
		items = append(items, toJobRole(role))
	}
	body := apigen.JobRolePage{Items: items}
	if page.NextCursor != nil {
		body.NextCursor = nullable.NewNullableWithValue(*page.NextCursor)
	} else {
		body.NextCursor = nullable.NewNullNullable[string]()
	}
	return apigen.ListJobRoles200JSONResponse{
		Body:    body,
		Headers: apigen.ListJobRoles200ResponseHeaders{CacheControl: header(listCacheControl)},
	}, nil
}

// ListRoadmaps implements the matching API operation.
func (h *Handler) ListRoadmaps(ctx context.Context, req apigen.ListRoadmapsRequestObject) (apigen.ListRoadmapsResponseObject, error) {
	page, err := h.svc.Roadmaps(ctx, query(req.Params.TrackId, req.Params.Cursor, req.Params.Limit))
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.RoadmapSummary, 0, len(page.Items))
	for _, summary := range page.Items {
		items = append(items, toRoadmapSummary(summary))
	}
	body := apigen.RoadmapSummaryPage{Items: items}
	if page.NextCursor != nil {
		body.NextCursor = nullable.NewNullableWithValue(*page.NextCursor)
	} else {
		body.NextCursor = nullable.NewNullNullable[string]()
	}
	return apigen.ListRoadmaps200JSONResponse{
		Body:    body,
		Headers: apigen.ListRoadmaps200ResponseHeaders{CacheControl: header(listCacheControl)},
	}, nil
}

// GetRoadmap implements the matching API operation. The ETag is the published
// version, so a new publish changes it; If-None-Match gives 304.
func (h *Handler) GetRoadmap(ctx context.Context, req apigen.GetRoadmapRequestObject) (apigen.GetRoadmapResponseObject, error) {
	snap, err := h.svc.Roadmap(ctx, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	etag := etagFor(snap.Version)
	if req.Params.IfNoneMatch != nil && etagMatches(*req.Params.IfNoneMatch, etag) {
		return apigen.GetRoadmap304Response{
			Headers: apigen.GetRoadmap304ResponseHeaders{ETag: header(etag)},
		}, nil
	}
	return apigen.GetRoadmap200JSONResponse{
		Body: toRoadmap(snap),
		Headers: apigen.GetRoadmap200ResponseHeaders{
			ETag:         header(etag),
			CacheControl: header(snapshotCacheControl),
		},
	}, nil
}

// ---- helpers ----

func header(v string) *string { return &v }

// etagFor renders the published version as a strong ETag.
func etagFor(version int) string { return `"` + strconv.Itoa(version) + `"` }

// etagMatches reports whether an If-None-Match header names the given ETag.
// It accepts a weak prefix and a comma-separated list, as RFC 9110 allows.
func etagMatches(ifNoneMatch, etag string) bool {
	for _, part := range strings.Split(ifNoneMatch, ",") {
		candidate := strings.TrimSpace(part)
		candidate = strings.TrimPrefix(candidate, "W/")
		if candidate == "*" || candidate == etag {
			return true
		}
	}
	return false
}

func query(trackID *openapi_types.UUID, cursor *apigen.Cursor, limit *apigen.Limit) app.PageQuery {
	q := app.PageQuery{}
	q.TrackID = trackID
	if cursor != nil {
		q.Cursor = *cursor
	}
	if limit != nil {
		q.Limit = *limit
	}
	return q
}

// ---- wire mapping ----

func toText(t domain.LocalizedText) apigen.LocalizedText {
	return apigen.LocalizedText{Ar: t.AR, En: t.EN}
}

func toTrack(t domain.Track) apigen.Track {
	return apigen.Track{
		Id:       t.ID,
		Slug:     t.Slug,
		Name:     toText(t.Name),
		Family:   apigen.TrackFamily(t.Family),
		Position: t.Position,
	}
}

func toSkill(s domain.Skill) apigen.Skill {
	return apigen.Skill{
		Id:          s.ID,
		TrackId:     s.TrackID,
		Slug:        s.Slug,
		Name:        toText(s.Name),
		Description: toText(s.Description),
	}
}

func toJobRole(j domain.JobRole) apigen.JobRole {
	skills := make([]apigen.RoleSkill, 0, len(j.Skills))
	for _, s := range j.Skills {
		skills = append(skills, apigen.RoleSkill{
			SkillId:       s.SkillID,
			RequiredLevel: s.RequiredLevel,
			Weight:        s.Weight,
		})
	}
	return apigen.JobRole{
		Id:      j.ID,
		TrackId: j.TrackID,
		Slug:    j.Slug,
		Name:    toText(j.Name),
		Level:   apigen.JobRoleLevel(j.Level),
		Skills:  skills,
	}
}

func toRoadmapSummary(s domain.PublishedSummary) apigen.RoadmapSummary {
	out := apigen.RoadmapSummary{
		Id:        s.ID,
		TrackId:   s.TrackID,
		Slug:      s.Slug,
		Title:     toText(s.Title),
		Summary:   toText(s.Summary),
		Version:   s.Version,
		UpdatedAt: s.UpdatedAt,
	}
	if s.ReviewExpiresAt != nil {
		out.ReviewExpiresAt = nullable.NewNullableWithValue(*s.ReviewExpiresAt)
	}
	return out
}

func toRoadmap(p domain.Published) apigen.Roadmap {
	stages := make([]apigen.RoadmapStage, 0, len(p.Stages))
	for _, stage := range p.Stages {
		stages = append(stages, apigen.RoadmapStage{
			Id:       stage.ID,
			Position: stage.Position,
			Title:    toText(stage.Title),
			Topics:   toTopics(stage.Topics),
		})
	}
	out := apigen.Roadmap{
		Id:          p.ID,
		TrackId:     p.TrackID,
		Slug:        p.Slug,
		Title:       toText(p.Title),
		Summary:     toText(p.Summary),
		Version:     p.Version,
		Stages:      stages,
		PublishedAt: p.PublishedAt,
	}
	if p.ReviewExpiresAt != nil {
		out.ReviewExpiresAt = nullable.NewNullableWithValue(*p.ReviewExpiresAt)
	}
	return out
}

func toTopics(topics []domain.Topic) []apigen.RoadmapTopic {
	out := make([]apigen.RoadmapTopic, 0, len(topics))
	for _, topic := range topics {
		item := apigen.RoadmapTopic{
			Id:          topic.ID,
			Position:    topic.Position,
			Title:       toText(topic.Title),
			Description: toText(topic.Description),
			Outcome:     toText(topic.Outcome),
			SkillIds:    topic.SkillIDs,
			Resources:   make([]apigen.TopicResource, 0, len(topic.Resources)),
		}
		if topic.EstMinutes != nil {
			item.EstMinutes = nullable.NewNullableWithValue(*topic.EstMinutes)
		}
		for _, resource := range topic.Resources {
			item.Resources = append(item.Resources, apigen.TopicResource{
				Title: toText(resource.Title),
				Url:   resource.URL,
			})
		}
		out = append(out, item)
	}
	return out
}
