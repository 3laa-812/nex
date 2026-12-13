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

// ListSimulations is a stub.
func (s *Server) ListSimulations(_ context.Context, _ apigen.ListSimulationsRequestObject) (apigen.ListSimulationsResponseObject, error) {
	code, body := simNotMounted()
	return apigen.ListSimulationsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
}

// GetSimulation is a stub.
func (s *Server) GetSimulation(_ context.Context, _ apigen.GetSimulationRequestObject) (apigen.GetSimulationResponseObject, error) {
	code, body := simNotMounted()
	return apigen.GetSimulationdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
}

// CreateSimulationRun is a stub.
func (s *Server) CreateSimulationRun(_ context.Context, _ apigen.CreateSimulationRunRequestObject) (apigen.CreateSimulationRunResponseObject, error) {
	code, body := simNotMounted()
	return apigen.CreateSimulationRundefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
}

// GetSimulationRun is a stub.
func (s *Server) GetSimulationRun(_ context.Context, _ apigen.GetSimulationRunRequestObject) (apigen.GetSimulationRunResponseObject, error) {
	code, body := simNotMounted()
	return apigen.GetSimulationRundefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
}

// SubmitSimulationStep is a stub.
func (s *Server) SubmitSimulationStep(_ context.Context, _ apigen.SubmitSimulationStepRequestObject) (apigen.SubmitSimulationStepResponseObject, error) {
	code, body := simNotMounted()
	return apigen.SubmitSimulationStepdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
}

// GetCareerFit is a stub.
func (s *Server) GetCareerFit(_ context.Context, _ apigen.GetCareerFitRequestObject) (apigen.GetCareerFitResponseObject, error) {
	code, body := simNotMounted()
	return apigen.GetCareerFitdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
}
