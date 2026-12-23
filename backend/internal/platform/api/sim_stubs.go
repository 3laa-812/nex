// Package api sim delegation.
package api

import (
	"context"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

func simNotMounted() (int, apigen.Problem) {
	detail := "sim module is not mounted yet"
	status := 501
	return status, apigen.Problem{
		Type:   "about:blank",
		Title:  "Not Implemented",
		Status: status,
		Detail: &detail,
	}
}

func (s *Server) delegSim() bool { return s.sim != nil }

// ListSimulations delegates to the sim module.
func (s *Server) ListSimulations(ctx context.Context, r apigen.ListSimulationsRequestObject) (apigen.ListSimulationsResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.ListSimulationsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.ListSimulations(ctx, r)
}

// GetSimulation delegates to the sim module.
func (s *Server) GetSimulation(ctx context.Context, r apigen.GetSimulationRequestObject) (apigen.GetSimulationResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.GetSimulationdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.GetSimulation(ctx, r)
}

// CreateSimulationRun delegates to the sim module.
func (s *Server) CreateSimulationRun(ctx context.Context, r apigen.CreateSimulationRunRequestObject) (apigen.CreateSimulationRunResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.CreateSimulationRundefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.CreateSimulationRun(ctx, r)
}

// GetSimulationRun delegates to the sim module.
func (s *Server) GetSimulationRun(ctx context.Context, r apigen.GetSimulationRunRequestObject) (apigen.GetSimulationRunResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.GetSimulationRundefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.GetSimulationRun(ctx, r)
}

// SubmitSimulationStep delegates to the sim module.
func (s *Server) SubmitSimulationStep(ctx context.Context, r apigen.SubmitSimulationStepRequestObject) (apigen.SubmitSimulationStepResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.SubmitSimulationStepdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.SubmitSimulationStep(ctx, r)
}

// GetCareerFit delegates to the sim module.
func (s *Server) GetCareerFit(ctx context.Context, r apigen.GetCareerFitRequestObject) (apigen.GetCareerFitResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.GetCareerFitdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.GetCareerFit(ctx, r)
}

// CompleteSimulationRun delegates to the sim module.
func (s *Server) CompleteSimulationRun(ctx context.Context, r apigen.CompleteSimulationRunRequestObject) (apigen.CompleteSimulationRunResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.CompleteSimulationRundefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.CompleteSimulationRun(ctx, r)
}

// SubmitSimulationReflection delegates to the sim module.
func (s *Server) SubmitSimulationReflection(ctx context.Context, r apigen.SubmitSimulationReflectionRequestObject) (apigen.SubmitSimulationReflectionResponseObject, error) {
	if !s.delegSim() {
		code, body := simNotMounted()
		return apigen.SubmitSimulationReflectiondefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.sim.SubmitSimulationReflection(ctx, r)
}
