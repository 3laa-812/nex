package api

import (
	"context"
	"net/http"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

func identityNotMounted() (int, apigen.Problem) {
	detail := "identity module is not mounted yet"
	status := http.StatusNotImplemented
	return status, apigen.Problem{
		Type:   "about:blank",
		Title:  http.StatusText(status),
		Status: status,
		Code:   "not_implemented",
		Detail: &detail,
	}
}

// delegIdentity implements the matching API operation.
func (s *Server) delegIdentity() bool { return s.identity != nil }

// SubmitMentorApplication implements the matching API operation.
func (s *Server) SubmitMentorApplication(ctx context.Context, r apigen.SubmitMentorApplicationRequestObject) (apigen.SubmitMentorApplicationResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.SubmitMentorApplicationdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.SubmitMentorApplication(ctx, r)
}

// GetMyMentorApplication implements the matching API operation.
func (s *Server) GetMyMentorApplication(ctx context.Context, r apigen.GetMyMentorApplicationRequestObject) (apigen.GetMyMentorApplicationResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.GetMyMentorApplicationdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.GetMyMentorApplication(ctx, r)
}

// ListMentorApplications implements the matching API operation.
func (s *Server) ListMentorApplications(ctx context.Context, r apigen.ListMentorApplicationsRequestObject) (apigen.ListMentorApplicationsResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.ListMentorApplicationsdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.ListMentorApplications(ctx, r)
}

// ApproveMentorApplication implements the matching API operation.
func (s *Server) ApproveMentorApplication(ctx context.Context, r apigen.ApproveMentorApplicationRequestObject) (apigen.ApproveMentorApplicationResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.ApproveMentorApplicationdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.ApproveMentorApplication(ctx, r)
}

// RejectMentorApplication implements the matching API operation.
func (s *Server) RejectMentorApplication(ctx context.Context, r apigen.RejectMentorApplicationRequestObject) (apigen.RejectMentorApplicationResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.RejectMentorApplicationdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.RejectMentorApplication(ctx, r)
}

// ExchangeToken implements the matching API operation.
func (s *Server) ExchangeToken(ctx context.Context, r apigen.ExchangeTokenRequestObject) (apigen.ExchangeTokenResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.ExchangeTokendefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.ExchangeToken(ctx, r)
}

// RefreshToken implements the matching API operation.
func (s *Server) RefreshToken(ctx context.Context, r apigen.RefreshTokenRequestObject) (apigen.RefreshTokenResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.RefreshTokendefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.RefreshToken(ctx, r)
}

// Logout implements the matching API operation.
func (s *Server) Logout(ctx context.Context, r apigen.LogoutRequestObject) (apigen.LogoutResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.LogoutdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.Logout(ctx, r)
}

// UpdateMe implements the matching API operation.
func (s *Server) UpdateMe(ctx context.Context, r apigen.UpdateMeRequestObject) (apigen.UpdateMeResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.UpdateMedefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.UpdateMe(ctx, r)
}

// GetBootstrap implements the matching API operation.
func (s *Server) GetBootstrap(ctx context.Context, r apigen.GetBootstrapRequestObject) (apigen.GetBootstrapResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.GetBootstrapdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.GetBootstrap(ctx, r)
}

// CreateWsTicket implements the matching API operation.
func (s *Server) CreateWsTicket(ctx context.Context, r apigen.CreateWsTicketRequestObject) (apigen.CreateWsTicketResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.CreateWsTicketdefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.CreateWsTicket(ctx, r)
}

// GetStudentProfile implements the matching API operation.
func (s *Server) GetStudentProfile(ctx context.Context, r apigen.GetStudentProfileRequestObject) (apigen.GetStudentProfileResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.GetStudentProfiledefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.GetStudentProfile(ctx, r)
}

// PutStudentProfile implements the matching API operation.
func (s *Server) PutStudentProfile(ctx context.Context, r apigen.PutStudentProfileRequestObject) (apigen.PutStudentProfileResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.PutStudentProfiledefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.PutStudentProfile(ctx, r)
}

// GetMentorProfile implements the matching API operation.
func (s *Server) GetMentorProfile(ctx context.Context, r apigen.GetMentorProfileRequestObject) (apigen.GetMentorProfileResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.GetMentorProfiledefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.GetMentorProfile(ctx, r)
}

// PutMentorProfile implements the matching API operation.
func (s *Server) PutMentorProfile(ctx context.Context, r apigen.PutMentorProfileRequestObject) (apigen.PutMentorProfileResponseObject, error) {
	if !s.delegIdentity() {
		code, body := identityNotMounted()
		return apigen.PutMentorProfiledefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.identity.PutMentorProfile(ctx, r)
}

// GetMe implements the matching API operation.
func (s *Server) GetMe(ctx context.Context, r apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error) {
	if !s.delegIdentity() {
		detail := "identity module is not mounted yet"
		return apigen.GetMedefaultApplicationProblemPlusJSONResponse{
			StatusCode: http.StatusNotImplemented,
			Body: apigen.Problem{
				Type: "about:blank", Title: http.StatusText(http.StatusNotImplemented),
				Status: http.StatusNotImplemented, Code: "not_implemented", Detail: &detail,
			},
		}, nil
	}
	return s.identity.GetMe(ctx, r)
}
