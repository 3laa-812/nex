package api

import (
	"context"
	"net/http"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

// catalogNotMounted answers a catalog operation until the module is wired.
func catalogNotMounted() (int, apigen.Problem) {
	detail := "catalog module is not mounted yet"
	status := http.StatusNotImplemented
	return status, apigen.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   "not_implemented",
		Detail: &detail,
	}
}

func (s *Server) delegCatalog() bool { return s.catalog != nil }

// ListTracks implements the matching API operation.
func (s *Server) ListTracks(ctx context.Context, r apigen.ListTracksRequestObject) (apigen.ListTracksResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.ListTracksdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.ListTracks(ctx, r)
}

// ListSkills implements the matching API operation.
func (s *Server) ListSkills(ctx context.Context, r apigen.ListSkillsRequestObject) (apigen.ListSkillsResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.ListSkillsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.ListSkills(ctx, r)
}

// ListJobRoles implements the matching API operation.
func (s *Server) ListJobRoles(ctx context.Context, r apigen.ListJobRolesRequestObject) (apigen.ListJobRolesResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.ListJobRolesdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.ListJobRoles(ctx, r)
}

// ListRoadmaps implements the matching API operation.
func (s *Server) ListRoadmaps(ctx context.Context, r apigen.ListRoadmapsRequestObject) (apigen.ListRoadmapsResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.ListRoadmapsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.ListRoadmaps(ctx, r)
}

// GetRoadmap implements the matching API operation.
func (s *Server) GetRoadmap(ctx context.Context, r apigen.GetRoadmapRequestObject) (apigen.GetRoadmapResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.GetRoadmapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.GetRoadmap(ctx, r)
}

// ---- admin CMS: delegated to the catalog module (M3-T3) ----

// ListAdminRoadmaps implements the matching API operation.
func (s *Server) ListAdminRoadmaps(ctx context.Context, r apigen.ListAdminRoadmapsRequestObject) (apigen.ListAdminRoadmapsResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.ListAdminRoadmapsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.ListAdminRoadmaps(ctx, r)
}

// CreateRoadmap implements the matching API operation.
func (s *Server) CreateRoadmap(ctx context.Context, r apigen.CreateRoadmapRequestObject) (apigen.CreateRoadmapResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.CreateRoadmapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.CreateRoadmap(ctx, r)
}

// GetAdminRoadmap implements the matching API operation.
func (s *Server) GetAdminRoadmap(ctx context.Context, r apigen.GetAdminRoadmapRequestObject) (apigen.GetAdminRoadmapResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.GetAdminRoadmapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.GetAdminRoadmap(ctx, r)
}

// PutAdminRoadmap implements the matching API operation.
func (s *Server) PutAdminRoadmap(ctx context.Context, r apigen.PutAdminRoadmapRequestObject) (apigen.PutAdminRoadmapResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.PutAdminRoadmapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.PutAdminRoadmap(ctx, r)
}

// SubmitRoadmapReview implements the matching API operation.
func (s *Server) SubmitRoadmapReview(ctx context.Context, r apigen.SubmitRoadmapReviewRequestObject) (apigen.SubmitRoadmapReviewResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.SubmitRoadmapReviewdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.SubmitRoadmapReview(ctx, r)
}

// PublishRoadmap implements the matching API operation.
func (s *Server) PublishRoadmap(ctx context.Context, r apigen.PublishRoadmapRequestObject) (apigen.PublishRoadmapResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.PublishRoadmapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.PublishRoadmap(ctx, r)
}

// ListAdminRubrics implements the matching API operation.
func (s *Server) ListAdminRubrics(ctx context.Context, r apigen.ListAdminRubricsRequestObject) (apigen.ListAdminRubricsResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.ListAdminRubricsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.ListAdminRubrics(ctx, r)
}

// CreateRubric implements the matching API operation.
func (s *Server) CreateRubric(ctx context.Context, r apigen.CreateRubricRequestObject) (apigen.CreateRubricResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.CreateRubricdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.CreateRubric(ctx, r)
}

// GetAdminRubric implements the matching API operation.
func (s *Server) GetAdminRubric(ctx context.Context, r apigen.GetAdminRubricRequestObject) (apigen.GetAdminRubricResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.GetAdminRubricdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.GetAdminRubric(ctx, r)
}

// PutAdminRubric implements the matching API operation.
func (s *Server) PutAdminRubric(ctx context.Context, r apigen.PutAdminRubricRequestObject) (apigen.PutAdminRubricResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.PutAdminRubricdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.PutAdminRubric(ctx, r)
}

// PublishRubric implements the matching API operation.
func (s *Server) PublishRubric(ctx context.Context, r apigen.PublishRubricRequestObject) (apigen.PublishRubricResponseObject, error) {
	if !s.delegCatalog() {
		code, body := catalogNotMounted()
		return apigen.PublishRubricdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.catalog.PublishRubric(ctx, r)
}
