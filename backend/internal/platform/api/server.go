// Package api mounts the OpenAPI-generated handlers and implements the
// operations that still live in the platform shell (health, ready, ping).
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Server implements the generated StrictServerInterface for ops routes.
type Server struct {
	log      *slog.Logger
	ready    *httpx.Readiness
	deps     map[string]httpx.Pinger
	jwks     *apigen.Jwks
	identity interface {
		ExchangeToken(context.Context, apigen.ExchangeTokenRequestObject) (apigen.ExchangeTokenResponseObject, error)
		RefreshToken(context.Context, apigen.RefreshTokenRequestObject) (apigen.RefreshTokenResponseObject, error)
		Logout(context.Context, apigen.LogoutRequestObject) (apigen.LogoutResponseObject, error)
		GetMe(context.Context, apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error)
		UpdateMe(context.Context, apigen.UpdateMeRequestObject) (apigen.UpdateMeResponseObject, error)
		GetBootstrap(context.Context, apigen.GetBootstrapRequestObject) (apigen.GetBootstrapResponseObject, error)
		CreateWsTicket(context.Context, apigen.CreateWsTicketRequestObject) (apigen.CreateWsTicketResponseObject, error)
		GetStudentProfile(context.Context, apigen.GetStudentProfileRequestObject) (apigen.GetStudentProfileResponseObject, error)
		PutStudentProfile(context.Context, apigen.PutStudentProfileRequestObject) (apigen.PutStudentProfileResponseObject, error)
		GetMentorProfile(context.Context, apigen.GetMentorProfileRequestObject) (apigen.GetMentorProfileResponseObject, error)
		PutMentorProfile(context.Context, apigen.PutMentorProfileRequestObject) (apigen.PutMentorProfileResponseObject, error)
		SubmitMentorApplication(context.Context, apigen.SubmitMentorApplicationRequestObject) (apigen.SubmitMentorApplicationResponseObject, error)
		GetMyMentorApplication(context.Context, apigen.GetMyMentorApplicationRequestObject) (apigen.GetMyMentorApplicationResponseObject, error)
		ListMentorApplications(context.Context, apigen.ListMentorApplicationsRequestObject) (apigen.ListMentorApplicationsResponseObject, error)
		ApproveMentorApplication(context.Context, apigen.ApproveMentorApplicationRequestObject) (apigen.ApproveMentorApplicationResponseObject, error)
		RejectMentorApplication(context.Context, apigen.RejectMentorApplicationRequestObject) (apigen.RejectMentorApplicationResponseObject, error)
	}
	catalog interface {
		ListTracks(context.Context, apigen.ListTracksRequestObject) (apigen.ListTracksResponseObject, error)
		ListSkills(context.Context, apigen.ListSkillsRequestObject) (apigen.ListSkillsResponseObject, error)
		ListJobRoles(context.Context, apigen.ListJobRolesRequestObject) (apigen.ListJobRolesResponseObject, error)
		ListRoadmaps(context.Context, apigen.ListRoadmapsRequestObject) (apigen.ListRoadmapsResponseObject, error)
		GetRoadmap(context.Context, apigen.GetRoadmapRequestObject) (apigen.GetRoadmapResponseObject, error)
		ListAdminRoadmaps(context.Context, apigen.ListAdminRoadmapsRequestObject) (apigen.ListAdminRoadmapsResponseObject, error)
		CreateRoadmap(context.Context, apigen.CreateRoadmapRequestObject) (apigen.CreateRoadmapResponseObject, error)
		GetAdminRoadmap(context.Context, apigen.GetAdminRoadmapRequestObject) (apigen.GetAdminRoadmapResponseObject, error)
		PutAdminRoadmap(context.Context, apigen.PutAdminRoadmapRequestObject) (apigen.PutAdminRoadmapResponseObject, error)
		SubmitRoadmapReview(context.Context, apigen.SubmitRoadmapReviewRequestObject) (apigen.SubmitRoadmapReviewResponseObject, error)
		PublishRoadmap(context.Context, apigen.PublishRoadmapRequestObject) (apigen.PublishRoadmapResponseObject, error)
		ListAdminRubrics(context.Context, apigen.ListAdminRubricsRequestObject) (apigen.ListAdminRubricsResponseObject, error)
		CreateRubric(context.Context, apigen.CreateRubricRequestObject) (apigen.CreateRubricResponseObject, error)
		GetAdminRubric(context.Context, apigen.GetAdminRubricRequestObject) (apigen.GetAdminRubricResponseObject, error)
		PutAdminRubric(context.Context, apigen.PutAdminRubricRequestObject) (apigen.PutAdminRubricResponseObject, error)
		PublishRubric(context.Context, apigen.PublishRubricRequestObject) (apigen.PublishRubricResponseObject, error)
	}
	learning interface {
		GetRoadmapProgress(context.Context, apigen.GetRoadmapProgressRequestObject) (apigen.GetRoadmapProgressResponseObject, error)
		UpdateTopicProgress(context.Context, apigen.UpdateTopicProgressRequestObject) (apigen.UpdateTopicProgressResponseObject, error)
		GetActivity(context.Context, apigen.GetActivityRequestObject) (apigen.GetActivityResponseObject, error)
		GetAdvisorRecommendations(context.Context, apigen.GetAdvisorRecommendationsRequestObject) (apigen.GetAdvisorRecommendationsResponseObject, error)
		GetSkillState(context.Context, apigen.GetSkillStateRequestObject) (apigen.GetSkillStateResponseObject, error)
		GetGapReport(context.Context, apigen.GetGapReportRequestObject) (apigen.GetGapReportResponseObject, error)
		GetDashboard(context.Context, apigen.GetDashboardRequestObject) (apigen.GetDashboardResponseObject, error)
	}
	sim interface {
		ListSimulations(context.Context, apigen.ListSimulationsRequestObject) (apigen.ListSimulationsResponseObject, error)
		GetSimulation(context.Context, apigen.GetSimulationRequestObject) (apigen.GetSimulationResponseObject, error)
		CreateSimulationRun(context.Context, apigen.CreateSimulationRunRequestObject) (apigen.CreateSimulationRunResponseObject, error)
		GetSimulationRun(context.Context, apigen.GetSimulationRunRequestObject) (apigen.GetSimulationRunResponseObject, error)
		SubmitSimulationStep(context.Context, apigen.SubmitSimulationStepRequestObject) (apigen.SubmitSimulationStepResponseObject, error)
		GetCareerFit(context.Context, apigen.GetCareerFitRequestObject) (apigen.GetCareerFitResponseObject, error)
	}
	mission interface {
		ListMissions(context.Context, apigen.ListMissionsRequestObject) (apigen.ListMissionsResponseObject, error)
		GetMission(context.Context, apigen.GetMissionRequestObject) (apigen.GetMissionResponseObject, error)
		EnrollMission(context.Context, apigen.EnrollMissionRequestObject) (apigen.EnrollMissionResponseObject, error)
		CreateTeam(context.Context, apigen.CreateTeamRequestObject) (apigen.CreateTeamResponseObject, error)
		JoinTeam(context.Context, apigen.JoinTeamRequestObject) (apigen.JoinTeamResponseObject, error)
		LeaveTeam(context.Context, apigen.LeaveTeamRequestObject) (apigen.LeaveTeamResponseObject, error)
		CreateSubmission(context.Context, apigen.CreateSubmissionRequestObject) (apigen.CreateSubmissionResponseObject, error)
		GetSubmission(context.Context, apigen.GetSubmissionRequestObject) (apigen.GetSubmissionResponseObject, error)
		ResubmitSubmission(context.Context, apigen.ResubmitSubmissionRequestObject) (apigen.ResubmitSubmissionResponseObject, error)
		AppendProcessLog(context.Context, apigen.AppendProcessLogRequestObject) (apigen.AppendProcessLogResponseObject, error)
		ListProcessLog(context.Context, apigen.ListProcessLogRequestObject) (apigen.ListProcessLogResponseObject, error)
	}
	uploads Uploads
}

// Uploads is the media upload HTTP adapter.
type Uploads interface {
	PresignUpload(context.Context, apigen.PresignUploadRequestObject) (apigen.PresignUploadResponseObject, error)
	CompleteUpload(context.Context, apigen.CompleteUploadRequestObject) (apigen.CompleteUploadResponseObject, error)
}

// NewServer builds the platform ops handlers. jwks may be nil until auth keys
// are configured; the endpoint then answers 503.
func NewServer(log *slog.Logger, ready *httpx.Readiness, deps map[string]httpx.Pinger, jwks *apigen.Jwks) *Server {
	return &Server{log: log, ready: ready, deps: deps, jwks: jwks}
}

// SetIdentity mounts the identity HTTP adapter's handler.
func (s *Server) SetIdentity(h any) {
	if v, ok := h.(interface {
		ExchangeToken(context.Context, apigen.ExchangeTokenRequestObject) (apigen.ExchangeTokenResponseObject, error)
		RefreshToken(context.Context, apigen.RefreshTokenRequestObject) (apigen.RefreshTokenResponseObject, error)
		Logout(context.Context, apigen.LogoutRequestObject) (apigen.LogoutResponseObject, error)
		GetMe(context.Context, apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error)
		UpdateMe(context.Context, apigen.UpdateMeRequestObject) (apigen.UpdateMeResponseObject, error)
		GetBootstrap(context.Context, apigen.GetBootstrapRequestObject) (apigen.GetBootstrapResponseObject, error)
		CreateWsTicket(context.Context, apigen.CreateWsTicketRequestObject) (apigen.CreateWsTicketResponseObject, error)
		GetStudentProfile(context.Context, apigen.GetStudentProfileRequestObject) (apigen.GetStudentProfileResponseObject, error)
		PutStudentProfile(context.Context, apigen.PutStudentProfileRequestObject) (apigen.PutStudentProfileResponseObject, error)
		GetMentorProfile(context.Context, apigen.GetMentorProfileRequestObject) (apigen.GetMentorProfileResponseObject, error)
		PutMentorProfile(context.Context, apigen.PutMentorProfileRequestObject) (apigen.PutMentorProfileResponseObject, error)
		SubmitMentorApplication(context.Context, apigen.SubmitMentorApplicationRequestObject) (apigen.SubmitMentorApplicationResponseObject, error)
		GetMyMentorApplication(context.Context, apigen.GetMyMentorApplicationRequestObject) (apigen.GetMyMentorApplicationResponseObject, error)
		ListMentorApplications(context.Context, apigen.ListMentorApplicationsRequestObject) (apigen.ListMentorApplicationsResponseObject, error)
		ApproveMentorApplication(context.Context, apigen.ApproveMentorApplicationRequestObject) (apigen.ApproveMentorApplicationResponseObject, error)
		RejectMentorApplication(context.Context, apigen.RejectMentorApplicationRequestObject) (apigen.RejectMentorApplicationResponseObject, error)
	}); ok {
		s.identity = v
	}
}

// SetCatalog mounts the catalog HTTP adapter: the public reads and the admin
// CMS.
func (s *Server) SetCatalog(h any) {
	if v, ok := h.(interface {
		ListTracks(context.Context, apigen.ListTracksRequestObject) (apigen.ListTracksResponseObject, error)
		ListSkills(context.Context, apigen.ListSkillsRequestObject) (apigen.ListSkillsResponseObject, error)
		ListJobRoles(context.Context, apigen.ListJobRolesRequestObject) (apigen.ListJobRolesResponseObject, error)
		ListRoadmaps(context.Context, apigen.ListRoadmapsRequestObject) (apigen.ListRoadmapsResponseObject, error)
		GetRoadmap(context.Context, apigen.GetRoadmapRequestObject) (apigen.GetRoadmapResponseObject, error)
		ListAdminRoadmaps(context.Context, apigen.ListAdminRoadmapsRequestObject) (apigen.ListAdminRoadmapsResponseObject, error)
		CreateRoadmap(context.Context, apigen.CreateRoadmapRequestObject) (apigen.CreateRoadmapResponseObject, error)
		GetAdminRoadmap(context.Context, apigen.GetAdminRoadmapRequestObject) (apigen.GetAdminRoadmapResponseObject, error)
		PutAdminRoadmap(context.Context, apigen.PutAdminRoadmapRequestObject) (apigen.PutAdminRoadmapResponseObject, error)
		SubmitRoadmapReview(context.Context, apigen.SubmitRoadmapReviewRequestObject) (apigen.SubmitRoadmapReviewResponseObject, error)
		PublishRoadmap(context.Context, apigen.PublishRoadmapRequestObject) (apigen.PublishRoadmapResponseObject, error)
		ListAdminRubrics(context.Context, apigen.ListAdminRubricsRequestObject) (apigen.ListAdminRubricsResponseObject, error)
		CreateRubric(context.Context, apigen.CreateRubricRequestObject) (apigen.CreateRubricResponseObject, error)
		GetAdminRubric(context.Context, apigen.GetAdminRubricRequestObject) (apigen.GetAdminRubricResponseObject, error)
		PutAdminRubric(context.Context, apigen.PutAdminRubricRequestObject) (apigen.PutAdminRubricResponseObject, error)
		PublishRubric(context.Context, apigen.PublishRubricRequestObject) (apigen.PublishRubricResponseObject, error)
	}); ok {
		s.catalog = v
	}
}

// SetLearning mounts the learning HTTP adapter.
func (s *Server) SetLearning(h any) {
	if v, ok := h.(interface {
		GetRoadmapProgress(context.Context, apigen.GetRoadmapProgressRequestObject) (apigen.GetRoadmapProgressResponseObject, error)
		UpdateTopicProgress(context.Context, apigen.UpdateTopicProgressRequestObject) (apigen.UpdateTopicProgressResponseObject, error)
		GetActivity(context.Context, apigen.GetActivityRequestObject) (apigen.GetActivityResponseObject, error)
		GetAdvisorRecommendations(context.Context, apigen.GetAdvisorRecommendationsRequestObject) (apigen.GetAdvisorRecommendationsResponseObject, error)
		GetSkillState(context.Context, apigen.GetSkillStateRequestObject) (apigen.GetSkillStateResponseObject, error)
		GetGapReport(context.Context, apigen.GetGapReportRequestObject) (apigen.GetGapReportResponseObject, error)
		GetDashboard(context.Context, apigen.GetDashboardRequestObject) (apigen.GetDashboardResponseObject, error)
	}); ok {
		s.learning = v
	}
}

// SetSim mounts the sim HTTP adapter.
func (s *Server) SetSim(h any) {
	if v, ok := h.(interface {
		ListSimulations(context.Context, apigen.ListSimulationsRequestObject) (apigen.ListSimulationsResponseObject, error)
		GetSimulation(context.Context, apigen.GetSimulationRequestObject) (apigen.GetSimulationResponseObject, error)
		CreateSimulationRun(context.Context, apigen.CreateSimulationRunRequestObject) (apigen.CreateSimulationRunResponseObject, error)
		GetSimulationRun(context.Context, apigen.GetSimulationRunRequestObject) (apigen.GetSimulationRunResponseObject, error)
		SubmitSimulationStep(context.Context, apigen.SubmitSimulationStepRequestObject) (apigen.SubmitSimulationStepResponseObject, error)
		GetCareerFit(context.Context, apigen.GetCareerFitRequestObject) (apigen.GetCareerFitResponseObject, error)
	}); ok {
		s.sim = v
	}
}

// SetMission mounts the mission HTTP adapter.
func (s *Server) SetMission(h any) {
	if v, ok := h.(interface {
		ListMissions(context.Context, apigen.ListMissionsRequestObject) (apigen.ListMissionsResponseObject, error)
		GetMission(context.Context, apigen.GetMissionRequestObject) (apigen.GetMissionResponseObject, error)
		EnrollMission(context.Context, apigen.EnrollMissionRequestObject) (apigen.EnrollMissionResponseObject, error)
		CreateTeam(context.Context, apigen.CreateTeamRequestObject) (apigen.CreateTeamResponseObject, error)
		JoinTeam(context.Context, apigen.JoinTeamRequestObject) (apigen.JoinTeamResponseObject, error)
		LeaveTeam(context.Context, apigen.LeaveTeamRequestObject) (apigen.LeaveTeamResponseObject, error)
		CreateSubmission(context.Context, apigen.CreateSubmissionRequestObject) (apigen.CreateSubmissionResponseObject, error)
		GetSubmission(context.Context, apigen.GetSubmissionRequestObject) (apigen.GetSubmissionResponseObject, error)
		ResubmitSubmission(context.Context, apigen.ResubmitSubmissionRequestObject) (apigen.ResubmitSubmissionResponseObject, error)
		AppendProcessLog(context.Context, apigen.AppendProcessLogRequestObject) (apigen.AppendProcessLogResponseObject, error)
		ListProcessLog(context.Context, apigen.ListProcessLogRequestObject) (apigen.ListProcessLogResponseObject, error)
	}); ok {
		s.mission = v
	}
}

// SetUploads mounts the media upload HTTP adapter.
func (s *Server) SetUploads(u Uploads) { s.uploads = u }

// Mount registers every OpenAPI operation on r.
func (s *Server) Mount(r chi.Router) {
	handler := apigen.NewStrictHandlerWithOptions(s, nil, apigen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			httpx.WriteError(s.log, w, r, apperr.BadRequest(err.Error()))
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			httpx.WriteError(s.log, w, r, err)
		},
	})
	apigen.HandlerFromMux(handler, r)
}

// Healthz is liveness: the process is up.
func (s *Server) Healthz(context.Context, apigen.HealthzRequestObject) (apigen.HealthzResponseObject, error) {
	return apigen.Healthz200JSONResponse{Status: "ok"}, nil
}

// Readyz fails while draining or when a dependency is down.
func (s *Server) Readyz(ctx context.Context, _ apigen.ReadyzRequestObject) (apigen.ReadyzResponseObject, error) {
	if s.ready != nil && !s.ready.Ready() {
		status := "draining"
		return apigen.Readyz503JSONResponse{Status: status}, nil
	}
	checks := make(map[string]string, len(s.deps))
	ok := true
	cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for name, d := range s.deps {
		if err := d.Ping(cctx); err != nil {
			checks[name] = "down"
			ok = false
			continue
		}
		checks[name] = "ok"
	}
	body := apigen.Health{Status: http.StatusText(http.StatusOK), Checks: &checks}
	if !ok {
		body.Status = http.StatusText(http.StatusServiceUnavailable)
		return apigen.Readyz503JSONResponse(body), nil
	}
	return apigen.Readyz200JSONResponse(body), nil
}

// Ping proves the generated /v1 surface is mounted.
func (s *Server) Ping(context.Context, apigen.PingRequestObject) (apigen.PingResponseObject, error) {
	return apigen.Ping200JSONResponse{Status: "ok"}, nil
}

// GetJwks publishes the public keys that verify access tokens.
func (s *Server) GetJwks(context.Context, apigen.GetJwksRequestObject) (apigen.GetJwksResponseObject, error) {
	if s.jwks == nil {
		detail := "auth keys are not configured"
		return apigen.GetJwksdefaultApplicationProblemPlusJSONResponse{
			StatusCode: http.StatusServiceUnavailable,
			Body: apigen.Problem{
				Type:   "about:blank",
				Title:  http.StatusText(http.StatusServiceUnavailable),
				Status: http.StatusServiceUnavailable,
				Code:   "unavailable",
				Detail: &detail,
			},
		}, nil
	}
	return apigen.GetJwks200JSONResponse(*s.jwks), nil
}
