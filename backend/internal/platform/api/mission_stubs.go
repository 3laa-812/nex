// Package api mission delegation.
package api

import (
	"context"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

func missionNotMounted() (int, apigen.Problem) {
	detail := "mission module is not mounted yet"
	status := 501
	return status, apigen.Problem{
		Type:   "about:blank",
		Title:  "Not Implemented",
		Status: status,
		Detail: &detail,
	}
}

func (s *Server) delegMission() bool { return s.mission != nil }

// ListMissions delegates to the mission module.
func (s *Server) ListMissions(ctx context.Context, r apigen.ListMissionsRequestObject) (apigen.ListMissionsResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.ListMissionsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.ListMissions(ctx, r)
}

// GetMission delegates to the mission module.
func (s *Server) GetMission(ctx context.Context, r apigen.GetMissionRequestObject) (apigen.GetMissionResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.GetMissiondefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.GetMission(ctx, r)
}

// EnrollMission delegates to the mission module.
func (s *Server) EnrollMission(ctx context.Context, r apigen.EnrollMissionRequestObject) (apigen.EnrollMissionResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.EnrollMissiondefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.EnrollMission(ctx, r)
}

// CreateTeam delegates to the mission module.
func (s *Server) CreateTeam(ctx context.Context, r apigen.CreateTeamRequestObject) (apigen.CreateTeamResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.CreateTeamdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.CreateTeam(ctx, r)
}

// JoinTeam delegates to the mission module.
func (s *Server) JoinTeam(ctx context.Context, r apigen.JoinTeamRequestObject) (apigen.JoinTeamResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.JoinTeamdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.JoinTeam(ctx, r)
}

// CreateSubmission delegates to the mission module.
func (s *Server) CreateSubmission(ctx context.Context, r apigen.CreateSubmissionRequestObject) (apigen.CreateSubmissionResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.CreateSubmissiondefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.CreateSubmission(ctx, r)
}

// GetSubmission delegates to the mission module.
func (s *Server) GetSubmission(ctx context.Context, r apigen.GetSubmissionRequestObject) (apigen.GetSubmissionResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.GetSubmissiondefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.GetSubmission(ctx, r)
}

// ResubmitSubmission delegates to the mission module.
func (s *Server) ResubmitSubmission(ctx context.Context, r apigen.ResubmitSubmissionRequestObject) (apigen.ResubmitSubmissionResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.ResubmitSubmissiondefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.ResubmitSubmission(ctx, r)
}

// AppendProcessLog delegates to the mission module.
func (s *Server) AppendProcessLog(ctx context.Context, r apigen.AppendProcessLogRequestObject) (apigen.AppendProcessLogResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.AppendProcessLogdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.AppendProcessLog(ctx, r)
}

// ListProcessLog delegates to the mission module.
func (s *Server) ListProcessLog(ctx context.Context, r apigen.ListProcessLogRequestObject) (apigen.ListProcessLogResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.ListProcessLogdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.ListProcessLog(ctx, r)
}

// LeaveTeam delegates to the mission module.
func (s *Server) LeaveTeam(ctx context.Context, r apigen.LeaveTeamRequestObject) (apigen.LeaveTeamResponseObject, error) {
	if !s.delegMission() {
		code, body := missionNotMounted()
		return apigen.LeaveTeamdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.mission.LeaveTeam(ctx, r)
}
