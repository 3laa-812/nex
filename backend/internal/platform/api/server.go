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

// Notify is the notify module HTTP adapter.
type Notify interface {
	ListNotifications(context.Context, apigen.ListNotificationsRequestObject) (apigen.ListNotificationsResponseObject, error)
	MarkNotificationsRead(context.Context, apigen.MarkNotificationsReadRequestObject) (apigen.MarkNotificationsReadResponseObject, error)
	GetSync(context.Context, apigen.GetSyncRequestObject) (apigen.GetSyncResponseObject, error)
	ApplySyncMutations(context.Context, apigen.ApplySyncMutationsRequestObject) (apigen.ApplySyncMutationsResponseObject, error)
	GetNotificationPreferences(context.Context, apigen.GetNotificationPreferencesRequestObject) (apigen.GetNotificationPreferencesResponseObject, error)
	PutNotificationPreferences(context.Context, apigen.PutNotificationPreferencesRequestObject) (apigen.PutNotificationPreferencesResponseObject, error)
	RegisterDevice(context.Context, apigen.RegisterDeviceRequestObject) (apigen.RegisterDeviceResponseObject, error)
	DeleteDevice(context.Context, apigen.DeleteDeviceRequestObject) (apigen.DeleteDeviceResponseObject, error)
}

// Search is the search module HTTP adapter.
type Search interface {
	SearchMentors(context.Context, apigen.SearchMentorsRequestObject) (apigen.SearchMentorsResponseObject, error)
	SearchRoadmaps(context.Context, apigen.SearchRoadmapsRequestObject) (apigen.SearchRoadmapsResponseObject, error)
	SearchRooms(context.Context, apigen.SearchRoomsRequestObject) (apigen.SearchRoomsResponseObject, error)
}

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
		RegisterEmail(context.Context, apigen.RegisterEmailRequestObject) (apigen.RegisterEmailResponseObject, error)
		VerifyEmail(context.Context, apigen.VerifyEmailRequestObject) (apigen.VerifyEmailResponseObject, error)
		LoginEmail(context.Context, apigen.LoginEmailRequestObject) (apigen.LoginEmailResponseObject, error)
		ResendEmailVerification(context.Context, apigen.ResendEmailVerificationRequestObject) (apigen.ResendEmailVerificationResponseObject, error)
		ForgotPassword(context.Context, apigen.ForgotPasswordRequestObject) (apigen.ForgotPasswordResponseObject, error)
		ResetPassword(context.Context, apigen.ResetPasswordRequestObject) (apigen.ResetPasswordResponseObject, error)
		RestoreAccount(context.Context, apigen.RestoreAccountRequestObject) (apigen.RestoreAccountResponseObject, error)
		RequestAccountDeletion(context.Context, apigen.RequestAccountDeletionRequestObject) (apigen.RequestAccountDeletionResponseObject, error)
		CancelAccountDeletion(context.Context, apigen.CancelAccountDeletionRequestObject) (apigen.CancelAccountDeletionResponseObject, error)
		ExportMyData(context.Context, apigen.ExportMyDataRequestObject) (apigen.ExportMyDataResponseObject, error)
		RequestAccountExport(context.Context, apigen.RequestAccountExportRequestObject) (apigen.RequestAccountExportResponseObject, error)
		GetAccountExport(context.Context, apigen.GetAccountExportRequestObject) (apigen.GetAccountExportResponseObject, error)
		DownloadAccountExport(context.Context, apigen.DownloadAccountExportRequestObject) (apigen.DownloadAccountExportResponseObject, error)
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
		ListMyRoadmaps(context.Context, apigen.ListMyRoadmapsRequestObject) (apigen.ListMyRoadmapsResponseObject, error)
		StartRoadmap(context.Context, apigen.StartRoadmapRequestObject) (apigen.StartRoadmapResponseObject, error)
		GetMyRoadmap(context.Context, apigen.GetMyRoadmapRequestObject) (apigen.GetMyRoadmapResponseObject, error)
		UpdateMyTopicProgress(context.Context, apigen.UpdateMyTopicProgressRequestObject) (apigen.UpdateMyTopicProgressResponseObject, error)
		AddTopicNote(context.Context, apigen.AddTopicNoteRequestObject) (apigen.AddTopicNoteResponseObject, error)
		GetStreak(context.Context, apigen.GetStreakRequestObject) (apigen.GetStreakResponseObject, error)
		GetActivity(context.Context, apigen.GetActivityRequestObject) (apigen.GetActivityResponseObject, error)
		GetAdvisorRecommendations(context.Context, apigen.GetAdvisorRecommendationsRequestObject) (apigen.GetAdvisorRecommendationsResponseObject, error)
		GetSkillState(context.Context, apigen.GetSkillStateRequestObject) (apigen.GetSkillStateResponseObject, error)
		GetGapReport(context.Context, apigen.GetGapReportRequestObject) (apigen.GetGapReportResponseObject, error)
		GetDashboard(context.Context, apigen.GetDashboardRequestObject) (apigen.GetDashboardResponseObject, error)
		ListMyCareerTargets(context.Context, apigen.ListMyCareerTargetsRequestObject) (apigen.ListMyCareerTargetsResponseObject, error)
		ActivateMyCareerTarget(context.Context, apigen.ActivateMyCareerTargetRequestObject) (apigen.ActivateMyCareerTargetResponseObject, error)
		DeactivateMyCareerTarget(context.Context, apigen.DeactivateMyCareerTargetRequestObject) (apigen.DeactivateMyCareerTargetResponseObject, error)
		AddRoadmapOverlay(context.Context, apigen.AddRoadmapOverlayRequestObject) (apigen.AddRoadmapOverlayResponseObject, error)
		DecideRoadmapOverlay(context.Context, apigen.DecideRoadmapOverlayRequestObject) (apigen.DecideRoadmapOverlayResponseObject, error)
	}
	sim interface {
		ListSimulations(context.Context, apigen.ListSimulationsRequestObject) (apigen.ListSimulationsResponseObject, error)
		GetSimulation(context.Context, apigen.GetSimulationRequestObject) (apigen.GetSimulationResponseObject, error)
		CreateSimulationRun(context.Context, apigen.CreateSimulationRunRequestObject) (apigen.CreateSimulationRunResponseObject, error)
		GetSimulationRun(context.Context, apigen.GetSimulationRunRequestObject) (apigen.GetSimulationRunResponseObject, error)
		SubmitSimulationStep(context.Context, apigen.SubmitSimulationStepRequestObject) (apigen.SubmitSimulationStepResponseObject, error)
		CompleteSimulationRun(context.Context, apigen.CompleteSimulationRunRequestObject) (apigen.CompleteSimulationRunResponseObject, error)
		SubmitSimulationReflection(context.Context, apigen.SubmitSimulationReflectionRequestObject) (apigen.SubmitSimulationReflectionResponseObject, error)
		GetCareerFit(context.Context, apigen.GetCareerFitRequestObject) (apigen.GetCareerFitResponseObject, error)
		ListAdminSimulations(context.Context, apigen.ListAdminSimulationsRequestObject) (apigen.ListAdminSimulationsResponseObject, error)
		CreateAdminSimulation(context.Context, apigen.CreateAdminSimulationRequestObject) (apigen.CreateAdminSimulationResponseObject, error)
		PublishAdminSimulation(context.Context, apigen.PublishAdminSimulationRequestObject) (apigen.PublishAdminSimulationResponseObject, error)
		ArchiveAdminSimulation(context.Context, apigen.ArchiveAdminSimulationRequestObject) (apigen.ArchiveAdminSimulationResponseObject, error)
	}
	mission interface {
		ListMissions(context.Context, apigen.ListMissionsRequestObject) (apigen.ListMissionsResponseObject, error)
		GetMission(context.Context, apigen.GetMissionRequestObject) (apigen.GetMissionResponseObject, error)
		EnrollMission(context.Context, apigen.EnrollMissionRequestObject) (apigen.EnrollMissionResponseObject, error)
		CreateTeam(context.Context, apigen.CreateTeamRequestObject) (apigen.CreateTeamResponseObject, error)
		AdminSetMissionPolicy(context.Context, apigen.AdminSetMissionPolicyRequestObject) (apigen.AdminSetMissionPolicyResponseObject, error)
		ListAdminMissions(context.Context, apigen.ListAdminMissionsRequestObject) (apigen.ListAdminMissionsResponseObject, error)
		CreateAdminMission(context.Context, apigen.CreateAdminMissionRequestObject) (apigen.CreateAdminMissionResponseObject, error)
		PublishAdminMission(context.Context, apigen.PublishAdminMissionRequestObject) (apigen.PublishAdminMissionResponseObject, error)
		ArchiveAdminMission(context.Context, apigen.ArchiveAdminMissionRequestObject) (apigen.ArchiveAdminMissionResponseObject, error)
		JoinTeam(context.Context, apigen.JoinTeamRequestObject) (apigen.JoinTeamResponseObject, error)
		LeaveTeam(context.Context, apigen.LeaveTeamRequestObject) (apigen.LeaveTeamResponseObject, error)
		CreateSubmission(context.Context, apigen.CreateSubmissionRequestObject) (apigen.CreateSubmissionResponseObject, error)
		GetSubmission(context.Context, apigen.GetSubmissionRequestObject) (apigen.GetSubmissionResponseObject, error)
		ResubmitSubmission(context.Context, apigen.ResubmitSubmissionRequestObject) (apigen.ResubmitSubmissionResponseObject, error)
		AppendProcessLog(context.Context, apigen.AppendProcessLogRequestObject) (apigen.AppendProcessLogResponseObject, error)
		ListProcessLog(context.Context, apigen.ListProcessLogRequestObject) (apigen.ListProcessLogResponseObject, error)
	}
	uploads   Uploads
	evidence  Evidence
	verify    Verify
	mentoring Mentoring
	rooms     Rooms
	admin     Admin
	notify    Notify
	search    Search
}

// Rooms is the rooms module HTTP adapter.
type Rooms interface {
	ListRooms(context.Context, apigen.ListRoomsRequestObject) (apigen.ListRoomsResponseObject, error)
	ListMyRooms(context.Context, apigen.ListMyRoomsRequestObject) (apigen.ListMyRoomsResponseObject, error)
	ListRoomMembers(context.Context, apigen.ListRoomMembersRequestObject) (apigen.ListRoomMembersResponseObject, error)
	GetCurrentRoomSession(context.Context, apigen.GetCurrentRoomSessionRequestObject) (apigen.GetCurrentRoomSessionResponseObject, error)
	CreateRoom(context.Context, apigen.CreateRoomRequestObject) (apigen.CreateRoomResponseObject, error)
	GetRoom(context.Context, apigen.GetRoomRequestObject) (apigen.GetRoomResponseObject, error)
	ListRoomMessages(context.Context, apigen.ListRoomMessagesRequestObject) (apigen.ListRoomMessagesResponseObject, error)
	JoinRoom(context.Context, apigen.JoinRoomRequestObject) (apigen.JoinRoomResponseObject, error)
	CloseRoom(context.Context, apigen.CloseRoomRequestObject) (apigen.CloseRoomResponseObject, error)
	LeaveRoom(context.Context, apigen.LeaveRoomRequestObject) (apigen.LeaveRoomResponseObject, error)
	MuteRoomMember(context.Context, apigen.MuteRoomMemberRequestObject) (apigen.MuteRoomMemberResponseObject, error)
	RemoveRoomMember(context.Context, apigen.RemoveRoomMemberRequestObject) (apigen.RemoveRoomMemberResponseObject, error)
	ScheduleRoomSession(context.Context, apigen.ScheduleRoomSessionRequestObject) (apigen.ScheduleRoomSessionResponseObject, error)
	StartRoomSession(context.Context, apigen.StartRoomSessionRequestObject) (apigen.StartRoomSessionResponseObject, error)
	EndRoomSession(context.Context, apigen.EndRoomSessionRequestObject) (apigen.EndRoomSessionResponseObject, error)
	PutRoomSessionGoal(context.Context, apigen.PutRoomSessionGoalRequestObject) (apigen.PutRoomSessionGoalResponseObject, error)
	RoomSessionCheckin(context.Context, apigen.RoomSessionCheckinRequestObject) (apigen.RoomSessionCheckinResponseObject, error)
}

// Verify is the verify module HTTP adapter.
type Verify interface {
	SubmitReview(context.Context, apigen.SubmitReviewRequestObject) (apigen.SubmitReviewResponseObject, error)
	PutReviewerSettings(context.Context, apigen.PutReviewerSettingsRequestObject) (apigen.PutReviewerSettingsResponseObject, error)
	ListReviewerQueue(context.Context, apigen.ListReviewerQueueRequestObject) (apigen.ListReviewerQueueResponseObject, error)
	GetReviewerAssignment(context.Context, apigen.GetReviewerAssignmentRequestObject) (apigen.GetReviewerAssignmentResponseObject, error)
	AdminReassignReviewer(context.Context, apigen.AdminReassignReviewerRequestObject) (apigen.AdminReassignReviewerResponseObject, error)
	AdminOverrideCOI(context.Context, apigen.AdminOverrideCOIRequestObject) (apigen.AdminOverrideCOIResponseObject, error)
	AdminAdjudicateSubmission(context.Context, apigen.AdminAdjudicateSubmissionRequestObject) (apigen.AdminAdjudicateSubmissionResponseObject, error)
}

// Mentoring is the mentoring module HTTP adapter.
type Mentoring interface {
	ListMentors(context.Context, apigen.ListMentorsRequestObject) (apigen.ListMentorsResponseObject, error)
	GetMentorAvailability(context.Context, apigen.GetMentorAvailabilityRequestObject) (apigen.GetMentorAvailabilityResponseObject, error)
	PutMyAvailability(context.Context, apigen.PutMyAvailabilityRequestObject) (apigen.PutMyAvailabilityResponseObject, error)
	CreateBooking(context.Context, apigen.CreateBookingRequestObject) (apigen.CreateBookingResponseObject, error)
	ListMyBookings(context.Context, apigen.ListMyBookingsRequestObject) (apigen.ListMyBookingsResponseObject, error)
	GetBooking(context.Context, apigen.GetBookingRequestObject) (apigen.GetBookingResponseObject, error)
	GetBookingBrief(context.Context, apigen.GetBookingBriefRequestObject) (apigen.GetBookingBriefResponseObject, error)
	CancelBooking(context.Context, apigen.CancelBookingRequestObject) (apigen.CancelBookingResponseObject, error)
	CompleteBooking(context.Context, apigen.CompleteBookingRequestObject) (apigen.CompleteBookingResponseObject, error)
	NoShowBooking(context.Context, apigen.NoShowBookingRequestObject) (apigen.NoShowBookingResponseObject, error)
	PutBookingMeetingLink(context.Context, apigen.PutBookingMeetingLinkRequestObject) (apigen.PutBookingMeetingLinkResponseObject, error)
	GetBookingNotes(context.Context, apigen.GetBookingNotesRequestObject) (apigen.GetBookingNotesResponseObject, error)
	PutBookingNotes(context.Context, apigen.PutBookingNotesRequestObject) (apigen.PutBookingNotesResponseObject, error)
	ListActionItems(context.Context, apigen.ListActionItemsRequestObject) (apigen.ListActionItemsResponseObject, error)
	CreateActionItem(context.Context, apigen.CreateActionItemRequestObject) (apigen.CreateActionItemResponseObject, error)
	PatchActionItem(context.Context, apigen.PatchActionItemRequestObject) (apigen.PatchActionItemResponseObject, error)
	ListBookingFeedback(context.Context, apigen.ListBookingFeedbackRequestObject) (apigen.ListBookingFeedbackResponseObject, error)
	CreateBookingFeedback(context.Context, apigen.CreateBookingFeedbackRequestObject) (apigen.CreateBookingFeedbackResponseObject, error)
	RequestBookingReschedule(context.Context, apigen.RequestBookingRescheduleRequestObject) (apigen.RequestBookingRescheduleResponseObject, error)
	DecideBookingReschedule(context.Context, apigen.DecideBookingRescheduleRequestObject) (apigen.DecideBookingRescheduleResponseObject, error)
	ObjectBookingCompletion(context.Context, apigen.ObjectBookingCompletionRequestObject) (apigen.ObjectBookingCompletionResponseObject, error)
	ReplyToBookingFeedback(context.Context, apigen.ReplyToBookingFeedbackRequestObject) (apigen.ReplyToBookingFeedbackResponseObject, error)
}

// Evidence is the evidence module HTTP adapter.
type Evidence interface {
	GetMyEvidence(context.Context, apigen.GetMyEvidenceRequestObject) (apigen.GetMyEvidenceResponseObject, error)
	UpdateProfileVisibility(context.Context, apigen.UpdateProfileVisibilityRequestObject) (apigen.UpdateProfileVisibilityResponseObject, error)
	GetPublicProfile(context.Context, apigen.GetPublicProfileRequestObject) (apigen.GetPublicProfileResponseObject, error)
	UpdateMyEvidenceLifecycle(context.Context, apigen.UpdateMyEvidenceLifecycleRequestObject) (apigen.UpdateMyEvidenceLifecycleResponseObject, error)
	LinkEvidenceToTarget(context.Context, apigen.LinkEvidenceToTargetRequestObject) (apigen.LinkEvidenceToTargetResponseObject, error)
	UnlinkEvidenceFromTarget(context.Context, apigen.UnlinkEvidenceFromTargetRequestObject) (apigen.UnlinkEvidenceFromTargetResponseObject, error)
}

// Uploads is the media upload HTTP adapter.
type Uploads interface {
	PresignUpload(context.Context, apigen.PresignUploadRequestObject) (apigen.PresignUploadResponseObject, error)
	CompleteUpload(context.Context, apigen.CompleteUploadRequestObject) (apigen.CompleteUploadResponseObject, error)
}

// Admin is the admin module HTTP adapter.
type Admin interface {
	CreateReport(context.Context, apigen.CreateReportRequestObject) (apigen.CreateReportResponseObject, error)
	GetAdminAnalytics(context.Context, apigen.GetAdminAnalyticsRequestObject) (apigen.GetAdminAnalyticsResponseObject, error)
	ListAdminReports(context.Context, apigen.ListAdminReportsRequestObject) (apigen.ListAdminReportsResponseObject, error)
	ResolveAdminReport(context.Context, apigen.ResolveAdminReportRequestObject) (apigen.ResolveAdminReportResponseObject, error)
	ListAdminFlags(context.Context, apigen.ListAdminFlagsRequestObject) (apigen.ListAdminFlagsResponseObject, error)
	UpdateAdminFlag(context.Context, apigen.UpdateAdminFlagRequestObject) (apigen.UpdateAdminFlagResponseObject, error)
	ListAdminAuditLog(context.Context, apigen.ListAdminAuditLogRequestObject) (apigen.ListAdminAuditLogResponseObject, error)
	AdminGrantRole(context.Context, apigen.AdminGrantRoleRequestObject) (apigen.AdminGrantRoleResponseObject, error)
	AdminRevokeRole(context.Context, apigen.AdminRevokeRoleRequestObject) (apigen.AdminRevokeRoleResponseObject, error)
	AdminSuspendUser(context.Context, apigen.AdminSuspendUserRequestObject) (apigen.AdminSuspendUserResponseObject, error)
	AdminReactivateUser(context.Context, apigen.AdminReactivateUserRequestObject) (apigen.AdminReactivateUserResponseObject, error)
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
		RegisterEmail(context.Context, apigen.RegisterEmailRequestObject) (apigen.RegisterEmailResponseObject, error)
		VerifyEmail(context.Context, apigen.VerifyEmailRequestObject) (apigen.VerifyEmailResponseObject, error)
		LoginEmail(context.Context, apigen.LoginEmailRequestObject) (apigen.LoginEmailResponseObject, error)
		ResendEmailVerification(context.Context, apigen.ResendEmailVerificationRequestObject) (apigen.ResendEmailVerificationResponseObject, error)
		ForgotPassword(context.Context, apigen.ForgotPasswordRequestObject) (apigen.ForgotPasswordResponseObject, error)
		ResetPassword(context.Context, apigen.ResetPasswordRequestObject) (apigen.ResetPasswordResponseObject, error)
		RestoreAccount(context.Context, apigen.RestoreAccountRequestObject) (apigen.RestoreAccountResponseObject, error)
		RequestAccountDeletion(context.Context, apigen.RequestAccountDeletionRequestObject) (apigen.RequestAccountDeletionResponseObject, error)
		CancelAccountDeletion(context.Context, apigen.CancelAccountDeletionRequestObject) (apigen.CancelAccountDeletionResponseObject, error)
		ExportMyData(context.Context, apigen.ExportMyDataRequestObject) (apigen.ExportMyDataResponseObject, error)
		RequestAccountExport(context.Context, apigen.RequestAccountExportRequestObject) (apigen.RequestAccountExportResponseObject, error)
		GetAccountExport(context.Context, apigen.GetAccountExportRequestObject) (apigen.GetAccountExportResponseObject, error)
		DownloadAccountExport(context.Context, apigen.DownloadAccountExportRequestObject) (apigen.DownloadAccountExportResponseObject, error)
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
		ListMyRoadmaps(context.Context, apigen.ListMyRoadmapsRequestObject) (apigen.ListMyRoadmapsResponseObject, error)
		StartRoadmap(context.Context, apigen.StartRoadmapRequestObject) (apigen.StartRoadmapResponseObject, error)
		GetMyRoadmap(context.Context, apigen.GetMyRoadmapRequestObject) (apigen.GetMyRoadmapResponseObject, error)
		UpdateMyTopicProgress(context.Context, apigen.UpdateMyTopicProgressRequestObject) (apigen.UpdateMyTopicProgressResponseObject, error)
		AddTopicNote(context.Context, apigen.AddTopicNoteRequestObject) (apigen.AddTopicNoteResponseObject, error)
		GetStreak(context.Context, apigen.GetStreakRequestObject) (apigen.GetStreakResponseObject, error)
		GetActivity(context.Context, apigen.GetActivityRequestObject) (apigen.GetActivityResponseObject, error)
		GetAdvisorRecommendations(context.Context, apigen.GetAdvisorRecommendationsRequestObject) (apigen.GetAdvisorRecommendationsResponseObject, error)
		GetSkillState(context.Context, apigen.GetSkillStateRequestObject) (apigen.GetSkillStateResponseObject, error)
		GetGapReport(context.Context, apigen.GetGapReportRequestObject) (apigen.GetGapReportResponseObject, error)
		GetDashboard(context.Context, apigen.GetDashboardRequestObject) (apigen.GetDashboardResponseObject, error)
		ListMyCareerTargets(context.Context, apigen.ListMyCareerTargetsRequestObject) (apigen.ListMyCareerTargetsResponseObject, error)
		ActivateMyCareerTarget(context.Context, apigen.ActivateMyCareerTargetRequestObject) (apigen.ActivateMyCareerTargetResponseObject, error)
		DeactivateMyCareerTarget(context.Context, apigen.DeactivateMyCareerTargetRequestObject) (apigen.DeactivateMyCareerTargetResponseObject, error)
		AddRoadmapOverlay(context.Context, apigen.AddRoadmapOverlayRequestObject) (apigen.AddRoadmapOverlayResponseObject, error)
		DecideRoadmapOverlay(context.Context, apigen.DecideRoadmapOverlayRequestObject) (apigen.DecideRoadmapOverlayResponseObject, error)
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
		CompleteSimulationRun(context.Context, apigen.CompleteSimulationRunRequestObject) (apigen.CompleteSimulationRunResponseObject, error)
		SubmitSimulationReflection(context.Context, apigen.SubmitSimulationReflectionRequestObject) (apigen.SubmitSimulationReflectionResponseObject, error)
		GetCareerFit(context.Context, apigen.GetCareerFitRequestObject) (apigen.GetCareerFitResponseObject, error)
		ListAdminSimulations(context.Context, apigen.ListAdminSimulationsRequestObject) (apigen.ListAdminSimulationsResponseObject, error)
		CreateAdminSimulation(context.Context, apigen.CreateAdminSimulationRequestObject) (apigen.CreateAdminSimulationResponseObject, error)
		PublishAdminSimulation(context.Context, apigen.PublishAdminSimulationRequestObject) (apigen.PublishAdminSimulationResponseObject, error)
		ArchiveAdminSimulation(context.Context, apigen.ArchiveAdminSimulationRequestObject) (apigen.ArchiveAdminSimulationResponseObject, error)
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
		AdminSetMissionPolicy(context.Context, apigen.AdminSetMissionPolicyRequestObject) (apigen.AdminSetMissionPolicyResponseObject, error)
		ListAdminMissions(context.Context, apigen.ListAdminMissionsRequestObject) (apigen.ListAdminMissionsResponseObject, error)
		CreateAdminMission(context.Context, apigen.CreateAdminMissionRequestObject) (apigen.CreateAdminMissionResponseObject, error)
		PublishAdminMission(context.Context, apigen.PublishAdminMissionRequestObject) (apigen.PublishAdminMissionResponseObject, error)
		ArchiveAdminMission(context.Context, apigen.ArchiveAdminMissionRequestObject) (apigen.ArchiveAdminMissionResponseObject, error)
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

// SetEvidence mounts the evidence HTTP adapter.
func (s *Server) SetEvidence(h Evidence) { s.evidence = h }

// SetVerify mounts the verify HTTP adapter.
func (s *Server) SetVerify(v Verify) { s.verify = v }

// SetMentoring mounts the mentoring HTTP adapter.
func (s *Server) SetMentoring(v Mentoring) { s.mentoring = v }

// SetRooms mounts the rooms HTTP adapter.
func (s *Server) SetRooms(v Rooms) { s.rooms = v }

// SetAdmin mounts the admin HTTP adapter.
func (s *Server) SetAdmin(v Admin) { s.admin = v }

// SetNotify mounts the notify HTTP adapter.
func (s *Server) SetNotify(v Notify) { s.notify = v }

// ListNotifications delegates to notify handler.
func (s *Server) ListNotifications(ctx context.Context, r apigen.ListNotificationsRequestObject) (apigen.ListNotificationsResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.ListNotifications(ctx, r)
}

// MarkNotificationsRead delegates to notify handler.
func (s *Server) MarkNotificationsRead(ctx context.Context, r apigen.MarkNotificationsReadRequestObject) (apigen.MarkNotificationsReadResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.MarkNotificationsRead(ctx, r)
}

// GetSync delegates to notify handler.
func (s *Server) GetSync(ctx context.Context, r apigen.GetSyncRequestObject) (apigen.GetSyncResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.GetSync(ctx, r)
}

// ApplySyncMutations delegates to notify handler.
func (s *Server) ApplySyncMutations(ctx context.Context, r apigen.ApplySyncMutationsRequestObject) (apigen.ApplySyncMutationsResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.ApplySyncMutations(ctx, r)
}

// PutNotificationPreferences delegates to notify handler.
func (s *Server) PutNotificationPreferences(ctx context.Context, r apigen.PutNotificationPreferencesRequestObject) (apigen.PutNotificationPreferencesResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.PutNotificationPreferences(ctx, r)
}

// RegisterDevice delegates to notify handler.
func (s *Server) RegisterDevice(ctx context.Context, r apigen.RegisterDeviceRequestObject) (apigen.RegisterDeviceResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.RegisterDevice(ctx, r)
}

// DeleteDevice delegates to notify handler.
func (s *Server) DeleteDevice(ctx context.Context, r apigen.DeleteDeviceRequestObject) (apigen.DeleteDeviceResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.DeleteDevice(ctx, r)
}

// SetSearch mounts the search HTTP adapter.
func (s *Server) SetSearch(v Search) { s.search = v }

// SearchMentors delegates to the search handler when mounted.
func (s *Server) SearchMentors(ctx context.Context, r apigen.SearchMentorsRequestObject) (apigen.SearchMentorsResponseObject, error) {
	if s.search == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "search is not mounted", nil)
	}
	return s.search.SearchMentors(ctx, r)
}

// SearchRoadmaps delegates to the search handler when mounted.
func (s *Server) SearchRoadmaps(ctx context.Context, r apigen.SearchRoadmapsRequestObject) (apigen.SearchRoadmapsResponseObject, error) {
	if s.search == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "search is not mounted", nil)
	}
	return s.search.SearchRoadmaps(ctx, r)
}

// SearchRooms delegates to the search handler when mounted.
func (s *Server) SearchRooms(ctx context.Context, r apigen.SearchRoomsRequestObject) (apigen.SearchRoomsResponseObject, error) {
	if s.search == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "search is not mounted", nil)
	}
	return s.search.SearchRooms(ctx, r)
}

// ListRooms delegates to the rooms handler when mounted.
func (s *Server) ListRooms(ctx context.Context, r apigen.ListRoomsRequestObject) (apigen.ListRoomsResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.ListRooms(ctx, r)
}

// CreateRoom delegates to the rooms handler when mounted.
func (s *Server) CreateRoom(ctx context.Context, r apigen.CreateRoomRequestObject) (apigen.CreateRoomResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.CreateRoom(ctx, r)
}

// GetRoom delegates to the rooms handler when mounted.
func (s *Server) GetRoom(ctx context.Context, r apigen.GetRoomRequestObject) (apigen.GetRoomResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.GetRoom(ctx, r)
}

// CloseRoom delegates to the rooms handler when mounted.
func (s *Server) CloseRoom(ctx context.Context, r apigen.CloseRoomRequestObject) (apigen.CloseRoomResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.CloseRoom(ctx, r)
}

// ListRoomMessages delegates to the rooms handler when mounted.
func (s *Server) ListRoomMessages(ctx context.Context, r apigen.ListRoomMessagesRequestObject) (apigen.ListRoomMessagesResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.ListRoomMessages(ctx, r)
}

// JoinRoom delegates to the rooms handler when mounted.
func (s *Server) JoinRoom(ctx context.Context, r apigen.JoinRoomRequestObject) (apigen.JoinRoomResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.JoinRoom(ctx, r)
}

// LeaveRoom delegates to the rooms handler when mounted.
func (s *Server) LeaveRoom(ctx context.Context, r apigen.LeaveRoomRequestObject) (apigen.LeaveRoomResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.LeaveRoom(ctx, r)
}

// MuteRoomMember delegates to the rooms handler when mounted.
func (s *Server) MuteRoomMember(ctx context.Context, r apigen.MuteRoomMemberRequestObject) (apigen.MuteRoomMemberResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.MuteRoomMember(ctx, r)
}

// RemoveRoomMember delegates to the rooms handler when mounted.
func (s *Server) RemoveRoomMember(ctx context.Context, r apigen.RemoveRoomMemberRequestObject) (apigen.RemoveRoomMemberResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.RemoveRoomMember(ctx, r)
}

// CreateReport delegates to the admin handler when mounted.
func (s *Server) CreateReport(ctx context.Context, r apigen.CreateReportRequestObject) (apigen.CreateReportResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.CreateReport(ctx, r)
}

// GetAdminAnalytics delegates to the admin handler when mounted.
func (s *Server) GetAdminAnalytics(ctx context.Context, r apigen.GetAdminAnalyticsRequestObject) (apigen.GetAdminAnalyticsResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.GetAdminAnalytics(ctx, r)
}

// ListAdminReports delegates to the admin handler when mounted.
func (s *Server) ListAdminReports(ctx context.Context, r apigen.ListAdminReportsRequestObject) (apigen.ListAdminReportsResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.ListAdminReports(ctx, r)
}

// ResolveAdminReport delegates to the admin handler when mounted.
func (s *Server) ResolveAdminReport(ctx context.Context, r apigen.ResolveAdminReportRequestObject) (apigen.ResolveAdminReportResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.ResolveAdminReport(ctx, r)
}

// ListAdminFlags delegates to the admin handler when mounted.
func (s *Server) ListAdminFlags(ctx context.Context, r apigen.ListAdminFlagsRequestObject) (apigen.ListAdminFlagsResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.ListAdminFlags(ctx, r)
}

// UpdateAdminFlag delegates to the admin handler when mounted.
func (s *Server) UpdateAdminFlag(ctx context.Context, r apigen.UpdateAdminFlagRequestObject) (apigen.UpdateAdminFlagResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.UpdateAdminFlag(ctx, r)
}

// ListAdminAuditLog delegates to the admin handler when mounted.
func (s *Server) ListAdminAuditLog(ctx context.Context, r apigen.ListAdminAuditLogRequestObject) (apigen.ListAdminAuditLogResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.ListAdminAuditLog(ctx, r)
}

// ScheduleRoomSession delegates to the rooms handler when mounted.
func (s *Server) ScheduleRoomSession(ctx context.Context, r apigen.ScheduleRoomSessionRequestObject) (apigen.ScheduleRoomSessionResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.ScheduleRoomSession(ctx, r)
}

// StartRoomSession delegates to the rooms handler when mounted.
func (s *Server) StartRoomSession(ctx context.Context, r apigen.StartRoomSessionRequestObject) (apigen.StartRoomSessionResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.StartRoomSession(ctx, r)
}

// EndRoomSession delegates to the rooms handler when mounted.
func (s *Server) EndRoomSession(ctx context.Context, r apigen.EndRoomSessionRequestObject) (apigen.EndRoomSessionResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.EndRoomSession(ctx, r)
}

// PutRoomSessionGoal delegates to the rooms handler when mounted.
func (s *Server) PutRoomSessionGoal(ctx context.Context, r apigen.PutRoomSessionGoalRequestObject) (apigen.PutRoomSessionGoalResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.PutRoomSessionGoal(ctx, r)
}

// RoomSessionCheckin delegates to the rooms handler when mounted.
func (s *Server) RoomSessionCheckin(ctx context.Context, r apigen.RoomSessionCheckinRequestObject) (apigen.RoomSessionCheckinResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.RoomSessionCheckin(ctx, r)
}

// SubmitReview delegates to the verify handler when mounted.
func (s *Server) SubmitReview(ctx context.Context, r apigen.SubmitReviewRequestObject) (apigen.SubmitReviewResponseObject, error) {
	if s.verify == nil {
		return nil, apperr.NotImplemented("verify is not mounted")
	}
	return s.verify.SubmitReview(ctx, r)
}

// ListReviewerQueue delegates to the verify handler when mounted.
func (s *Server) ListReviewerQueue(ctx context.Context, r apigen.ListReviewerQueueRequestObject) (apigen.ListReviewerQueueResponseObject, error) {
	if s.verify == nil {
		return nil, apperr.NotImplemented("verify is not mounted")
	}
	return s.verify.ListReviewerQueue(ctx, r)
}

// GetReviewerAssignment delegates to the verify handler when mounted.
func (s *Server) GetReviewerAssignment(ctx context.Context, r apigen.GetReviewerAssignmentRequestObject) (apigen.GetReviewerAssignmentResponseObject, error) {
	if s.verify == nil {
		return nil, apperr.NotImplemented("verify is not mounted")
	}
	return s.verify.GetReviewerAssignment(ctx, r)
}

// PutReviewerSettings delegates to the verify handler when mounted.
func (s *Server) PutReviewerSettings(ctx context.Context, r apigen.PutReviewerSettingsRequestObject) (apigen.PutReviewerSettingsResponseObject, error) {
	if s.verify == nil {
		return nil, apperr.NotImplemented("verify is not mounted")
	}
	return s.verify.PutReviewerSettings(ctx, r)
}

// GetMyEvidence delegates to the evidence handler when mounted.
func (s *Server) GetMyEvidence(ctx context.Context, r apigen.GetMyEvidenceRequestObject) (apigen.GetMyEvidenceResponseObject, error) {
	if s.evidence == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "evidence is not mounted", nil)
	}
	return s.evidence.GetMyEvidence(ctx, r)
}

// UpdateProfileVisibility delegates to the evidence handler when mounted.
func (s *Server) UpdateProfileVisibility(ctx context.Context, r apigen.UpdateProfileVisibilityRequestObject) (apigen.UpdateProfileVisibilityResponseObject, error) {
	if s.evidence == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "evidence is not mounted", nil)
	}
	return s.evidence.UpdateProfileVisibility(ctx, r)
}

// GetPublicProfile delegates to the evidence handler when mounted.
func (s *Server) GetPublicProfile(ctx context.Context, r apigen.GetPublicProfileRequestObject) (apigen.GetPublicProfileResponseObject, error) {
	if s.evidence == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "evidence is not mounted", nil)
	}
	return s.evidence.GetPublicProfile(ctx, r)
}

// GetMentorAvailability delegates to the mentoring handler when mounted.
func (s *Server) GetMentorAvailability(ctx context.Context, r apigen.GetMentorAvailabilityRequestObject) (apigen.GetMentorAvailabilityResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.GetMentorAvailability(ctx, r)
}

// PutMyAvailability delegates to the mentoring handler when mounted.
func (s *Server) PutMyAvailability(ctx context.Context, r apigen.PutMyAvailabilityRequestObject) (apigen.PutMyAvailabilityResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.PutMyAvailability(ctx, r)
}

// CreateBooking delegates to the mentoring handler when mounted.
func (s *Server) CreateBooking(ctx context.Context, r apigen.CreateBookingRequestObject) (apigen.CreateBookingResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.CreateBooking(ctx, r)
}

// ListMyBookings delegates to the mentoring handler when mounted.
func (s *Server) ListMyBookings(ctx context.Context, r apigen.ListMyBookingsRequestObject) (apigen.ListMyBookingsResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.ListMyBookings(ctx, r)
}

// GetBooking delegates to the mentoring handler when mounted.
func (s *Server) GetBooking(ctx context.Context, r apigen.GetBookingRequestObject) (apigen.GetBookingResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.GetBooking(ctx, r)
}

// GetBookingBrief delegates to the mentoring handler when mounted.
func (s *Server) GetBookingBrief(ctx context.Context, r apigen.GetBookingBriefRequestObject) (apigen.GetBookingBriefResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.GetBookingBrief(ctx, r)
}

// CancelBooking delegates to the mentoring handler when mounted.
func (s *Server) CancelBooking(ctx context.Context, r apigen.CancelBookingRequestObject) (apigen.CancelBookingResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.CancelBooking(ctx, r)
}

// CompleteBooking delegates to the mentoring handler when mounted.
func (s *Server) CompleteBooking(ctx context.Context, r apigen.CompleteBookingRequestObject) (apigen.CompleteBookingResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.CompleteBooking(ctx, r)
}

// NoShowBooking delegates to the mentoring handler when mounted.
func (s *Server) NoShowBooking(ctx context.Context, r apigen.NoShowBookingRequestObject) (apigen.NoShowBookingResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.NoShowBooking(ctx, r)
}

// PutBookingMeetingLink delegates to the mentoring handler when mounted.
func (s *Server) PutBookingMeetingLink(ctx context.Context, r apigen.PutBookingMeetingLinkRequestObject) (apigen.PutBookingMeetingLinkResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.PutBookingMeetingLink(ctx, r)
}

// GetBookingNotes delegates to the mentoring handler when mounted.
func (s *Server) GetBookingNotes(ctx context.Context, r apigen.GetBookingNotesRequestObject) (apigen.GetBookingNotesResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.GetBookingNotes(ctx, r)
}

// PutBookingNotes delegates to the mentoring handler when mounted.
func (s *Server) PutBookingNotes(ctx context.Context, r apigen.PutBookingNotesRequestObject) (apigen.PutBookingNotesResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.PutBookingNotes(ctx, r)
}

// ListActionItems delegates to the mentoring handler when mounted.
func (s *Server) ListActionItems(ctx context.Context, r apigen.ListActionItemsRequestObject) (apigen.ListActionItemsResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.ListActionItems(ctx, r)
}

// CreateActionItem delegates to the mentoring handler when mounted.
func (s *Server) CreateActionItem(ctx context.Context, r apigen.CreateActionItemRequestObject) (apigen.CreateActionItemResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.CreateActionItem(ctx, r)
}

// PatchActionItem delegates to the mentoring handler when mounted.
func (s *Server) PatchActionItem(ctx context.Context, r apigen.PatchActionItemRequestObject) (apigen.PatchActionItemResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.PatchActionItem(ctx, r)
}

// ListBookingFeedback delegates to the mentoring handler when mounted.
func (s *Server) ListBookingFeedback(ctx context.Context, r apigen.ListBookingFeedbackRequestObject) (apigen.ListBookingFeedbackResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.ListBookingFeedback(ctx, r)
}

// ListMentors delegates to the mentoring handler when mounted.
func (s *Server) ListMentors(ctx context.Context, r apigen.ListMentorsRequestObject) (apigen.ListMentorsResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.ListMentors(ctx, r)
}

// CreateBookingFeedback delegates to the mentoring handler when mounted.
func (s *Server) CreateBookingFeedback(ctx context.Context, r apigen.CreateBookingFeedbackRequestObject) (apigen.CreateBookingFeedbackResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.CreateBookingFeedback(ctx, r)
}

// RequestBookingReschedule delegates to the mentoring handler when mounted.
func (s *Server) RequestBookingReschedule(ctx context.Context, r apigen.RequestBookingRescheduleRequestObject) (apigen.RequestBookingRescheduleResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.RequestBookingReschedule(ctx, r)
}

// DecideBookingReschedule delegates to the mentoring handler when mounted.
func (s *Server) DecideBookingReschedule(ctx context.Context, r apigen.DecideBookingRescheduleRequestObject) (apigen.DecideBookingRescheduleResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.DecideBookingReschedule(ctx, r)
}

// ObjectBookingCompletion delegates to the mentoring handler when mounted.
func (s *Server) ObjectBookingCompletion(ctx context.Context, r apigen.ObjectBookingCompletionRequestObject) (apigen.ObjectBookingCompletionResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.ObjectBookingCompletion(ctx, r)
}

// ReplyToBookingFeedback delegates to the mentoring handler when mounted.
func (s *Server) ReplyToBookingFeedback(ctx context.Context, r apigen.ReplyToBookingFeedbackRequestObject) (apigen.ReplyToBookingFeedbackResponseObject, error) {
	if s.mentoring == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mentoring is not mounted", nil)
	}
	return s.mentoring.ReplyToBookingFeedback(ctx, r)
}

// AdminGrantRole delegates to the admin handler when mounted.
func (s *Server) AdminGrantRole(ctx context.Context, r apigen.AdminGrantRoleRequestObject) (apigen.AdminGrantRoleResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.AdminGrantRole(ctx, r)
}

// AdminRevokeRole delegates to the admin handler when mounted.
func (s *Server) AdminRevokeRole(ctx context.Context, r apigen.AdminRevokeRoleRequestObject) (apigen.AdminRevokeRoleResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.AdminRevokeRole(ctx, r)
}

// AdminSuspendUser delegates to the admin handler when mounted.
func (s *Server) AdminSuspendUser(ctx context.Context, r apigen.AdminSuspendUserRequestObject) (apigen.AdminSuspendUserResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.AdminSuspendUser(ctx, r)
}

// AdminReactivateUser delegates to the admin handler when mounted.
func (s *Server) AdminReactivateUser(ctx context.Context, r apigen.AdminReactivateUserRequestObject) (apigen.AdminReactivateUserResponseObject, error) {
	if s.admin == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "admin is not mounted", nil)
	}
	return s.admin.AdminReactivateUser(ctx, r)
}

// ListMyCareerTargets delegates to the learning handler when mounted.
func (s *Server) ListMyCareerTargets(ctx context.Context, r apigen.ListMyCareerTargetsRequestObject) (apigen.ListMyCareerTargetsResponseObject, error) {
	if s.learning == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "learning is not mounted", nil)
	}
	return s.learning.ListMyCareerTargets(ctx, r)
}

// ActivateMyCareerTarget delegates to the learning handler when mounted.
func (s *Server) ActivateMyCareerTarget(ctx context.Context, r apigen.ActivateMyCareerTargetRequestObject) (apigen.ActivateMyCareerTargetResponseObject, error) {
	if s.learning == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "learning is not mounted", nil)
	}
	return s.learning.ActivateMyCareerTarget(ctx, r)
}

// DeactivateMyCareerTarget delegates to the learning handler when mounted.
func (s *Server) DeactivateMyCareerTarget(ctx context.Context, r apigen.DeactivateMyCareerTargetRequestObject) (apigen.DeactivateMyCareerTargetResponseObject, error) {
	if s.learning == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "learning is not mounted", nil)
	}
	return s.learning.DeactivateMyCareerTarget(ctx, r)
}

// AddRoadmapOverlay delegates to the learning handler when mounted.
func (s *Server) AddRoadmapOverlay(ctx context.Context, r apigen.AddRoadmapOverlayRequestObject) (apigen.AddRoadmapOverlayResponseObject, error) {
	if s.learning == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "learning is not mounted", nil)
	}
	return s.learning.AddRoadmapOverlay(ctx, r)
}

// DecideRoadmapOverlay delegates to the learning handler when mounted.
func (s *Server) DecideRoadmapOverlay(ctx context.Context, r apigen.DecideRoadmapOverlayRequestObject) (apigen.DecideRoadmapOverlayResponseObject, error) {
	if s.learning == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "learning is not mounted", nil)
	}
	return s.learning.DecideRoadmapOverlay(ctx, r)
}

// UpdateMyEvidenceLifecycle delegates to the evidence handler when mounted.
func (s *Server) UpdateMyEvidenceLifecycle(ctx context.Context, r apigen.UpdateMyEvidenceLifecycleRequestObject) (apigen.UpdateMyEvidenceLifecycleResponseObject, error) {
	if s.evidence == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "evidence is not mounted", nil)
	}
	return s.evidence.UpdateMyEvidenceLifecycle(ctx, r)
}

// LinkEvidenceToTarget delegates to the evidence handler when mounted.
func (s *Server) LinkEvidenceToTarget(ctx context.Context, r apigen.LinkEvidenceToTargetRequestObject) (apigen.LinkEvidenceToTargetResponseObject, error) {
	if s.evidence == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "evidence is not mounted", nil)
	}
	return s.evidence.LinkEvidenceToTarget(ctx, r)
}

// UnlinkEvidenceFromTarget delegates to the evidence handler when mounted.
func (s *Server) UnlinkEvidenceFromTarget(ctx context.Context, r apigen.UnlinkEvidenceFromTargetRequestObject) (apigen.UnlinkEvidenceFromTargetResponseObject, error) {
	if s.evidence == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "evidence is not mounted", nil)
	}
	return s.evidence.UnlinkEvidenceFromTarget(ctx, r)
}

// AdminSetMissionPolicy delegates to the mission handler when mounted.
func (s *Server) AdminSetMissionPolicy(ctx context.Context, r apigen.AdminSetMissionPolicyRequestObject) (apigen.AdminSetMissionPolicyResponseObject, error) {
	if s.mission == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mission is not mounted", nil)
	}
	return s.mission.AdminSetMissionPolicy(ctx, r)
}

// ListAdminMissions delegates to the mission handler when mounted.
func (s *Server) ListAdminMissions(ctx context.Context, r apigen.ListAdminMissionsRequestObject) (apigen.ListAdminMissionsResponseObject, error) {
	if s.mission == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mission is not mounted", nil)
	}
	return s.mission.ListAdminMissions(ctx, r)
}

// CreateAdminMission delegates to the mission handler when mounted.
func (s *Server) CreateAdminMission(ctx context.Context, r apigen.CreateAdminMissionRequestObject) (apigen.CreateAdminMissionResponseObject, error) {
	if s.mission == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mission is not mounted", nil)
	}
	return s.mission.CreateAdminMission(ctx, r)
}

// PublishAdminMission delegates to the mission handler when mounted.
func (s *Server) PublishAdminMission(ctx context.Context, r apigen.PublishAdminMissionRequestObject) (apigen.PublishAdminMissionResponseObject, error) {
	if s.mission == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mission is not mounted", nil)
	}
	return s.mission.PublishAdminMission(ctx, r)
}

// ArchiveAdminMission delegates to the mission handler when mounted.
func (s *Server) ArchiveAdminMission(ctx context.Context, r apigen.ArchiveAdminMissionRequestObject) (apigen.ArchiveAdminMissionResponseObject, error) {
	if s.mission == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "mission is not mounted", nil)
	}
	return s.mission.ArchiveAdminMission(ctx, r)
}

// ListAdminSimulations delegates to the sim handler when mounted.
func (s *Server) ListAdminSimulations(ctx context.Context, r apigen.ListAdminSimulationsRequestObject) (apigen.ListAdminSimulationsResponseObject, error) {
	if s.sim == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "sim is not mounted", nil)
	}
	return s.sim.ListAdminSimulations(ctx, r)
}

// CreateAdminSimulation delegates to the sim handler when mounted.
func (s *Server) CreateAdminSimulation(ctx context.Context, r apigen.CreateAdminSimulationRequestObject) (apigen.CreateAdminSimulationResponseObject, error) {
	if s.sim == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "sim is not mounted", nil)
	}
	return s.sim.CreateAdminSimulation(ctx, r)
}

// PublishAdminSimulation delegates to the sim handler when mounted.
func (s *Server) PublishAdminSimulation(ctx context.Context, r apigen.PublishAdminSimulationRequestObject) (apigen.PublishAdminSimulationResponseObject, error) {
	if s.sim == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "sim is not mounted", nil)
	}
	return s.sim.PublishAdminSimulation(ctx, r)
}

// ArchiveAdminSimulation delegates to the sim handler when mounted.
func (s *Server) ArchiveAdminSimulation(ctx context.Context, r apigen.ArchiveAdminSimulationRequestObject) (apigen.ArchiveAdminSimulationResponseObject, error) {
	if s.sim == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "sim is not mounted", nil)
	}
	return s.sim.ArchiveAdminSimulation(ctx, r)
}

// AdminReassignReviewer delegates to the verify handler when mounted.
func (s *Server) AdminReassignReviewer(ctx context.Context, r apigen.AdminReassignReviewerRequestObject) (apigen.AdminReassignReviewerResponseObject, error) {
	if s.verify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "verify is not mounted", nil)
	}
	return s.verify.AdminReassignReviewer(ctx, r)
}

// AdminOverrideCOI delegates to the verify handler when mounted.
func (s *Server) AdminOverrideCOI(ctx context.Context, r apigen.AdminOverrideCOIRequestObject) (apigen.AdminOverrideCOIResponseObject, error) {
	if s.verify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "verify is not mounted", nil)
	}
	return s.verify.AdminOverrideCOI(ctx, r)
}

// AdminAdjudicateSubmission delegates to the verify handler when mounted.
func (s *Server) AdminAdjudicateSubmission(ctx context.Context, r apigen.AdminAdjudicateSubmissionRequestObject) (apigen.AdminAdjudicateSubmissionResponseObject, error) {
	if s.verify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "verify is not mounted", nil)
	}
	return s.verify.AdminAdjudicateSubmission(ctx, r)
}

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

// ListMyRooms delegates to the rooms handler when mounted.
func (s *Server) ListMyRooms(ctx context.Context, r apigen.ListMyRoomsRequestObject) (apigen.ListMyRoomsResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.ListMyRooms(ctx, r)
}

// ListRoomMembers delegates to the rooms handler when mounted.
func (s *Server) ListRoomMembers(ctx context.Context, r apigen.ListRoomMembersRequestObject) (apigen.ListRoomMembersResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.ListRoomMembers(ctx, r)
}

// GetCurrentRoomSession delegates to the rooms handler when mounted.
func (s *Server) GetCurrentRoomSession(ctx context.Context, r apigen.GetCurrentRoomSessionRequestObject) (apigen.GetCurrentRoomSessionResponseObject, error) {
	if s.rooms == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "rooms is not mounted", nil)
	}
	return s.rooms.GetCurrentRoomSession(ctx, r)
}

// GetNotificationPreferences delegates to notify handler.
func (s *Server) GetNotificationPreferences(ctx context.Context, r apigen.GetNotificationPreferencesRequestObject) (apigen.GetNotificationPreferencesResponseObject, error) {
	if s.notify == nil {
		return nil, apperr.Wrap(apperr.KindInternal, "not_implemented", "notify is not mounted", nil)
	}
	return s.notify.GetNotificationPreferences(ctx, r)
}
