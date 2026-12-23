// Package api learning delegation.
package api

import (
	"context"
	"net/http"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

func learningNotMounted() (int, apigen.Problem) {
	detail := "learning module is not mounted yet"
	status := http.StatusNotImplemented
	return status, apigen.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   "not_implemented",
		Detail: &detail,
	}
}

func (s *Server) delegLearning() bool { return s.learning != nil }

// GetRoadmapProgress delegates to the learning module.
func (s *Server) GetRoadmapProgress(ctx context.Context, r apigen.GetRoadmapProgressRequestObject) (apigen.GetRoadmapProgressResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetRoadmapProgressdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetRoadmapProgress(ctx, r)
}

// UpdateTopicProgress delegates to the learning module.
func (s *Server) UpdateTopicProgress(ctx context.Context, r apigen.UpdateTopicProgressRequestObject) (apigen.UpdateTopicProgressResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.UpdateTopicProgressdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.UpdateTopicProgress(ctx, r)
}

// GetActivity delegates to the learning module.
func (s *Server) GetActivity(ctx context.Context, r apigen.GetActivityRequestObject) (apigen.GetActivityResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetActivitydefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetActivity(ctx, r)
}

// GetAdvisorRecommendations delegates to the learning module.
func (s *Server) GetAdvisorRecommendations(ctx context.Context, r apigen.GetAdvisorRecommendationsRequestObject) (apigen.GetAdvisorRecommendationsResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetAdvisorRecommendationsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetAdvisorRecommendations(ctx, r)
}

// GetSkillState delegates to the learning module.
func (s *Server) GetSkillState(ctx context.Context, r apigen.GetSkillStateRequestObject) (apigen.GetSkillStateResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetSkillStatedefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetSkillState(ctx, r)
}

// GetGapReport delegates to the learning module.
func (s *Server) GetGapReport(ctx context.Context, r apigen.GetGapReportRequestObject) (apigen.GetGapReportResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetGapReportdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetGapReport(ctx, r)
}

// GetDashboard delegates to the learning module.
func (s *Server) GetDashboard(ctx context.Context, r apigen.GetDashboardRequestObject) (apigen.GetDashboardResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetDashboarddefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetDashboard(ctx, r)
}

// ListMyRoadmaps delegates to the learning module.
func (s *Server) ListMyRoadmaps(ctx context.Context, r apigen.ListMyRoadmapsRequestObject) (apigen.ListMyRoadmapsResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.ListMyRoadmapsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.ListMyRoadmaps(ctx, r)
}

// StartRoadmap delegates to the learning module.
func (s *Server) StartRoadmap(ctx context.Context, r apigen.StartRoadmapRequestObject) (apigen.StartRoadmapResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.StartRoadmapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.StartRoadmap(ctx, r)
}

// GetMyRoadmap delegates to the learning module.
func (s *Server) GetMyRoadmap(ctx context.Context, r apigen.GetMyRoadmapRequestObject) (apigen.GetMyRoadmapResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetMyRoadmapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetMyRoadmap(ctx, r)
}

// UpdateMyTopicProgress delegates to the learning module.
func (s *Server) UpdateMyTopicProgress(ctx context.Context, r apigen.UpdateMyTopicProgressRequestObject) (apigen.UpdateMyTopicProgressResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.UpdateMyTopicProgressdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.UpdateMyTopicProgress(ctx, r)
}

// AddTopicNote delegates to the learning module.
func (s *Server) AddTopicNote(ctx context.Context, r apigen.AddTopicNoteRequestObject) (apigen.AddTopicNoteResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.AddTopicNotedefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.AddTopicNote(ctx, r)
}

// GetStreak delegates to the learning module.
func (s *Server) GetStreak(ctx context.Context, r apigen.GetStreakRequestObject) (apigen.GetStreakResponseObject, error) {
	if !s.delegLearning() {
		code, body := learningNotMounted()
		return apigen.GetStreakdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.learning.GetStreak(ctx, r)
}
