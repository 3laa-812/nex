// Package http is the search module HTTP adapter.
package http

import (
	"context"
	"log/slog"
	"strconv"

	"github.com/google/uuid"

	openapi_types "github.com/oapi-codegen/runtime/types"

	searchapp "github.com/3laa-812/nex/backend/internal/modules/search/app"
	searchdomain "github.com/3laa-812/nex/backend/internal/modules/search/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

// Handler exposes search query endpoints.
type Handler struct {
	log *slog.Logger
	svc *searchapp.Service
}

// New returns a handler over the search service.
func New(log *slog.Logger, svc *searchapp.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

//nolint:revive
func (h *Handler) SearchMentors(ctx context.Context, req apigen.SearchMentorsRequestObject) (apigen.SearchMentorsResponseObject, error) {
	q := ""
	if req.Params.Q != nil {
		q = *req.Params.Q
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var trackID *uuid.UUID
	if req.Params.TrackId != nil {
		id := *req.Params.TrackId
		trackID = &id
	}
	kind := ""
	if req.Params.Kind != nil {
		kind = *req.Params.Kind
	}
	// Mentor search always shows approved mentors only.
	docs, err := h.svc.SearchMentors(ctx, q, trackID, kind, "approved", limit)
	if err != nil {
		return nil, err
	}
	out := apigen.SearchMentors200JSONResponse{Items: make([]struct {
		Headline          *string               `json:"headline"`
		Id                openapi_types.UUID    `json:"id"` //nolint:revive // must match the generated response struct
		Kind              *string               `json:"kind,omitempty"`
		Languages         *[]string             `json:"languages,omitempty"`
		Level             *string               `json:"level"`
		Name              string                `json:"name"`
		RatingAvg         *float32              `json:"ratingAvg"`
		RatingCount       *int                  `json:"ratingCount,omitempty"`
		Status            *string               `json:"status,omitempty"`
		Topics            *string               `json:"topics,omitempty"`
		TrackIds          *[]openapi_types.UUID `json:"trackIds,omitempty"`
		VerificationLevel *string               `json:"verificationLevel,omitempty"`
	}, 0, len(docs))}
	for _, d := range docs {
		item := struct {
			Headline          *string               `json:"headline"`
			Id                openapi_types.UUID    `json:"id"` //nolint:revive // must match the generated response struct
			Kind              *string               `json:"kind,omitempty"`
			Languages         *[]string             `json:"languages,omitempty"`
			Level             *string               `json:"level"`
			Name              string                `json:"name"`
			RatingAvg         *float32              `json:"ratingAvg"`
			RatingCount       *int                  `json:"ratingCount,omitempty"`
			Status            *string               `json:"status,omitempty"`
			Topics            *string               `json:"topics,omitempty"`
			TrackIds          *[]openapi_types.UUID `json:"trackIds,omitempty"`
			VerificationLevel *string               `json:"verificationLevel,omitempty"`
		}{}
		item.Id = d.MentorID
		item.Name = nameOrNorm(d.Name, d.NameNorm)
		if d.HeadlineNorm != "" {
			hl := d.HeadlineNorm
			item.Headline = &hl
		}
		if d.TopicsNorm != "" {
			t := d.TopicsNorm
			item.Topics = &t
		}
		if d.Kind != "" {
			k := d.Kind
			item.Kind = &k
		}
		item.Level = d.Level
		if len(d.Languages) > 0 {
			ls := d.Languages
			item.Languages = &ls
		}
		if d.VerificationLevel != "" {
			v := d.VerificationLevel
			item.VerificationLevel = &v
		}
		if d.RatingAvg != nil {
			r := float32(*d.RatingAvg)
			item.RatingAvg = &r
		}
		rc := d.RatingCount
		item.RatingCount = &rc
		if d.Status != "" {
			s := d.Status
			item.Status = &s
		}
		if len(d.TrackIDs) > 0 {
			ts := append([]openapi_types.UUID(nil), d.TrackIDs...)
			item.TrackIds = &ts
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

//nolint:revive
func (h *Handler) SearchRoadmaps(ctx context.Context, req apigen.SearchRoadmapsRequestObject) (apigen.SearchRoadmapsResponseObject, error) {
	q := ""
	if req.Params.Q != nil {
		q = *req.Params.Q
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var trackID *uuid.UUID
	if req.Params.TrackId != nil {
		id := *req.Params.TrackId
		trackID = &id
	}
	status := "published"
	if req.Params.Status != nil && *req.Params.Status != "" {
		status = *req.Params.Status
	}
	docs, err := h.svc.SearchRoadmaps(ctx, q, trackID, status, limit)
	if err != nil {
		return nil, err
	}
	out := apigen.SearchRoadmaps200JSONResponse{Items: make([]struct {
		DocVersion *int                `json:"docVersion,omitempty"`
		Id         openapi_types.UUID  `json:"id"` //nolint:revive // must match the generated response struct
		Status     *string             `json:"status,omitempty"`
		Summary    *string             `json:"summary,omitempty"`
		Title      string              `json:"title"`
		TrackId    *openapi_types.UUID `json:"trackId,omitempty"` //nolint:revive // must match the generated response struct
	}, 0, len(docs))}
	for _, d := range docs {
		item := struct {
			DocVersion *int                `json:"docVersion,omitempty"`
			Id         openapi_types.UUID  `json:"id"` //nolint:revive // must match the generated response struct
			Status     *string             `json:"status,omitempty"`
			Summary    *string             `json:"summary,omitempty"`
			Title      string              `json:"title"`
			TrackId    *openapi_types.UUID `json:"trackId,omitempty"` //nolint:revive // must match the generated response struct
		}{}
		item.Id = d.RoadmapID
		item.Title = d.TitleNorm
		if d.SummaryNorm != "" {
			s := d.SummaryNorm
			item.Summary = &s
		}
		if d.TrackID != uuid.Nil {
			t := d.TrackID
			item.TrackId = &t
		}
		if d.Status != "" {
			s := d.Status
			item.Status = &s
		}
		v := d.DocVersion
		item.DocVersion = &v
		out.Items = append(out.Items, item)
	}
	return out, nil
}

//nolint:revive
func (h *Handler) SearchRooms(ctx context.Context, req apigen.SearchRoomsRequestObject) (apigen.SearchRoomsResponseObject, error) {
	q := ""
	if req.Params.Q != nil {
		q = *req.Params.Q
	}
	limit := 20
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	status := ""
	if req.Params.Status != nil {
		status = *req.Params.Status
	}
	docs, err := h.svc.SearchRooms(ctx, q, status, limit)
	if err != nil {
		return nil, err
	}
	out := apigen.SearchRooms200JSONResponse{Items: make([]struct {
		DocVersion *int               `json:"docVersion,omitempty"`
		Id         openapi_types.UUID `json:"id"` //nolint:revive // must match the generated response struct
		Status     *string            `json:"status,omitempty"`
		Subject    *string            `json:"subject,omitempty"`
		Title      string             `json:"title"`
	}, 0, len(docs))}
	for _, d := range docs {
		item := struct {
			DocVersion *int               `json:"docVersion,omitempty"`
			Id         openapi_types.UUID `json:"id"` //nolint:revive // must match the generated response struct
			Status     *string            `json:"status,omitempty"`
			Subject    *string            `json:"subject,omitempty"`
			Title      string             `json:"title"`
		}{}
		item.Id = d.RoomID
		item.Title = d.TitleNorm
		if d.SubjectNorm != "" {
			s := d.SubjectNorm
			item.Subject = &s
		}
		if d.Status != "" {
			s := d.Status
			item.Status = &s
		}
		v := d.DocVersion
		item.DocVersion = &v
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func nameOrNorm(name, norm string) string {
	if name != "" {
		return name
	}
	return norm
}

var (
	_ = searchdomain.MentorDoc{}
	_ = searchapp.Service{}
	_ = apigen.SearchMentorsRequestObject{}
	_ = openapi_types.UUID{}
	_ = strconv.Atoi
)
