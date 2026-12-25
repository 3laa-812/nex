// Package http is the identity module's HTTP adapter. It implements the
// generated strict interface and translates between wire types and app types.
package http

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/3laa-812/nex/backend/internal/modules/identity/app"
	"github.com/3laa-812/nex/backend/internal/modules/identity/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

// Handler implements the identity operations of the generated strict interface.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the identity service.
func New(log *slog.Logger, svc *app.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

func userID(ctx context.Context) (uuid.UUID, bool) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return uuid.Nil, false
	}
	return p.UserID, true
}

func problem(err error) error { return app.Translate(err) }

// ---- auth ----

// ExchangeToken implements the matching API operation.
func (h *Handler) ExchangeToken(ctx context.Context, req apigen.ExchangeTokenRequestObject) (apigen.ExchangeTokenResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	session, err := h.svc.Exchange(ctx, app.ExchangeCommand{Proof: req.Body.IdToken})
	if err != nil {
		return nil, problem(err)
	}
	me, err := h.svc.GetMe(ctx, session.User.ID)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.ExchangeToken200JSONResponse(toTokenPair(session, me)), nil
}

// RefreshToken implements the matching API operation.
func (h *Handler) RefreshToken(ctx context.Context, req apigen.RefreshTokenRequestObject) (apigen.RefreshTokenResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	session, err := h.svc.Refresh(ctx, app.RefreshCommand{Token: req.Body.RefreshToken})
	if err != nil {
		return nil, problem(err)
	}
	me, err := h.svc.GetMe(ctx, session.User.ID)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.RefreshToken200JSONResponse(toTokenPair(session, me)), nil
}

// Logout implements the matching API operation.
func (h *Handler) Logout(ctx context.Context, req apigen.LogoutRequestObject) (apigen.LogoutResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	var token string
	if req.Body != nil && req.Body.RefreshToken != nil {
		token = *req.Body.RefreshToken
	}
	if err := h.svc.Logout(ctx, app.LogoutCommand{RefreshToken: token, UserID: uid}); err != nil {
		return nil, problem(err)
	}
	return apigen.Logout204Response{}, nil
}

// RegisterEmail implements the matching API operation.
func (h *Handler) RegisterEmail(ctx context.Context, req apigen.RegisterEmailRequestObject) (apigen.RegisterEmailResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	cmd := app.RegisterEmailCommand{
		Email:       string(req.Body.Email),
		Password:    req.Body.Password,
		DisplayName: req.Body.DisplayName,
	}
	if req.Body.Locale != nil {
		cmd.Locale = domain.Locale(*req.Body.Locale)
	}
	if err := h.svc.RegisterEmail(ctx, cmd); err != nil {
		return nil, problem(err)
	}
	msg := "Check your email for the verification link."
	return apigen.RegisterEmail202JSONResponse{Accepted: true, Message: &msg}, nil
}

// VerifyEmail implements the matching API operation.
func (h *Handler) VerifyEmail(ctx context.Context, req apigen.VerifyEmailRequestObject) (apigen.VerifyEmailResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	session, err := h.svc.VerifyEmail(ctx, req.Body.Token, "")
	if err != nil {
		return nil, problem(err)
	}
	me, err := h.svc.GetMe(ctx, session.User.ID)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.VerifyEmail200JSONResponse(toTokenPair(session, me)), nil
}

// LoginEmail implements the matching API operation.
func (h *Handler) LoginEmail(ctx context.Context, req apigen.LoginEmailRequestObject) (apigen.LoginEmailResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	session, err := h.svc.LoginEmail(ctx, app.EmailLoginCommand{
		Email:     string(req.Body.Email),
		Password:  req.Body.Password,
		UserAgent: "",
	})
	if err != nil {
		return nil, problem(err)
	}
	me, err := h.svc.GetMe(ctx, session.User.ID)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.LoginEmail200JSONResponse(toTokenPair(session, me)), nil
}

// ResendEmailVerification implements the matching API operation.
func (h *Handler) ResendEmailVerification(ctx context.Context, req apigen.ResendEmailVerificationRequestObject) (apigen.ResendEmailVerificationResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	if err := h.svc.ResendVerification(ctx, string(req.Body.Email)); err != nil {
		return nil, problem(err)
	}
	msg := "If the account exists and is unverified, a new link was sent."
	return apigen.ResendEmailVerification202JSONResponse{Accepted: true, Message: &msg}, nil
}

// ForgotPassword implements the matching API operation.
func (h *Handler) ForgotPassword(ctx context.Context, req apigen.ForgotPasswordRequestObject) (apigen.ForgotPasswordResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	if err := h.svc.ForgotPassword(ctx, string(req.Body.Email)); err != nil {
		return nil, problem(err)
	}
	msg := "If the account exists, a reset link was sent."
	return apigen.ForgotPassword202JSONResponse{Accepted: true, Message: &msg}, nil
}

// ResetPassword implements the matching API operation.
func (h *Handler) ResetPassword(ctx context.Context, req apigen.ResetPasswordRequestObject) (apigen.ResetPasswordResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	if err := h.svc.ResetPassword(ctx, req.Body.Token, req.Body.NewPassword); err != nil {
		return nil, problem(err)
	}
	return apigen.ResetPassword204Response{}, nil
}

// ---- me ----

// GetMe implements the matching API operation.
func (h *Handler) GetMe(ctx context.Context, _ apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	me, err := h.svc.GetMe(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	gm := toMe(me)
	etag := fmt.Sprintf("W/\"%d\"", me.User.UpdatedAt.UnixNano())
	return apigen.GetMe200JSONResponse{Body: gm, Headers: apigen.GetMe200ResponseHeaders{ETag: &etag}}, nil
}

// UpdateMe implements the matching API operation.
func (h *Handler) UpdateMe(ctx context.Context, req apigen.UpdateMeRequestObject) (apigen.UpdateMeResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	cmd := app.UpdateMeCommand{UserID: uid}
	if req.Body.DisplayName != nil {
		v := *req.Body.DisplayName
		cmd.DisplayName = &v
	}
	if req.Body.Locale != nil {
		l := domain.Locale(*req.Body.Locale)
		cmd.Locale = &l
	}
	if req.Body.Timezone != nil {
		v := *req.Body.Timezone
		cmd.Timezone = &v
	}
	if req.Body.Handle != nil {
		v := *req.Body.Handle
		cmd.Handle = &v
	}
	me, err := h.svc.UpdateMe(ctx, cmd)
	if err != nil {
		return nil, problem(err)
	}
	gm := toMe(me)
	etag := fmt.Sprintf("W/\"%d\"", me.User.UpdatedAt.UnixNano())
	return apigen.UpdateMe200JSONResponse{Body: gm, Headers: apigen.UpdateMe200ResponseHeaders{ETag: &etag}}, nil
}

// GetBootstrap implements the matching API operation.
func (h *Handler) GetBootstrap(ctx context.Context, _ apigen.GetBootstrapRequestObject) (apigen.GetBootstrapResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	b, err := h.svc.Bootstrap(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	out := apigen.Bootstrap{
		OnboardingDone: b.OnboardingDone,
		SyncCursor:     b.SyncCursor,
		UnreadCount:    b.UnreadCount,
		User:           toMe(b.Me),
	}
	return apigen.GetBootstrap200JSONResponse(out), nil
}

// RestoreAccount implements the matching API operation.
func (h *Handler) RestoreAccount(ctx context.Context, req apigen.RestoreAccountRequestObject) (apigen.RestoreAccountResponseObject, error) {
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	session, err := h.svc.RestoreAccount(ctx, app.EmailLoginCommand{
		Email:     string(req.Body.Email),
		Password:  req.Body.Password,
		UserAgent: "",
	})
	if err != nil {
		return nil, problem(err)
	}
	me, err := h.svc.GetMe(ctx, session.User.ID)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.RestoreAccount200JSONResponse(toTokenPair(session, me)), nil
}

// RequestAccountDeletion implements the matching API operation.
func (h *Handler) RequestAccountDeletion(ctx context.Context, _ apigen.RequestAccountDeletionRequestObject) (apigen.RequestAccountDeletionResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	state, err := h.svc.RequestDeletion(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.RequestAccountDeletion202JSONResponse{
		Status:     apigen.AccountDeletionStatus(state.Status),
		PurgeAfter: state.PurgeAfter,
	}, nil
}

// CancelAccountDeletion implements the matching API operation.
func (h *Handler) CancelAccountDeletion(ctx context.Context, _ apigen.CancelAccountDeletionRequestObject) (apigen.CancelAccountDeletionResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if err := h.svc.CancelDeletion(ctx, uid); err != nil {
		return nil, problem(err)
	}
	return apigen.CancelAccountDeletion204Response{}, nil
}

// ExportMyData implements the matching API operation.
func (h *Handler) ExportMyData(ctx context.Context, _ apigen.ExportMyDataRequestObject) (apigen.ExportMyDataResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	exp, err := h.svc.ExportAccountData(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	out := apigen.AccountExport{
		GeneratedAt:       exp.GeneratedAt,
		Account:           toMe(exp.Account),
		Roles:             make([]apigen.Role, 0, len(exp.Roles)),
		StudentProfile:    nil,
		MentorProfile:     nil,
		MentorApplication: nil,
	}
	for _, r := range exp.Roles {
		out.Roles = append(out.Roles, apigen.Role(r))
	}
	if exp.StudentProfile != nil {
		v := toStudentProfile(*exp.StudentProfile)
		out.StudentProfile = &v
	}
	if exp.MentorProfile != nil {
		v := toMentorProfile(*exp.MentorProfile)
		out.MentorProfile = &v
	}
	if exp.MentorApplication != nil {
		v := toMentorApplication(*exp.MentorApplication)
		out.MentorApplication = &v
	}
	out.Categories = exp.Categories
	if out.Categories == nil {
		out.Categories = map[string]any{}
	}
	return apigen.ExportMyData200JSONResponse(out), nil
}

// RequestAccountExport implements the matching API operation.
func (h *Handler) RequestAccountExport(ctx context.Context, _ apigen.RequestAccountExportRequestObject) (apigen.RequestAccountExportResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	st, err := h.svc.RequestAccountExport(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	out := apigen.AccountExportStatus{
		Id:        st.ID,
		Status:    apigen.AccountExportStatusStatus(st.Status),
		CreatedAt: st.CreatedAt,
		ExpiresAt: st.ExpiresAt,
	}
	if st.DownloadURL != "" {
		v := st.DownloadURL
		out.DownloadUrl = &v
	}
	if st.Error != "" {
		v := st.Error
		out.Error = &v
	}
	return apigen.RequestAccountExport202JSONResponse(out), nil
}

// GetAccountExport implements the matching API operation.
func (h *Handler) GetAccountExport(ctx context.Context, req apigen.GetAccountExportRequestObject) (apigen.GetAccountExportResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	id, err := uuid.Parse(req.Id.String())
	if err != nil {
		return nil, apperr.BadRequest("bad id")
	}
	st, err := h.svc.GetAccountExport(ctx, uid, id)
	if err != nil {
		return nil, problem(err)
	}
	out := apigen.AccountExportStatus{
		Id:        st.ID,
		Status:    apigen.AccountExportStatusStatus(st.Status),
		CreatedAt: st.CreatedAt,
		ExpiresAt: st.ExpiresAt,
	}
	if st.DownloadURL != "" {
		v := st.DownloadURL
		out.DownloadUrl = &v
	}
	if st.Error != "" {
		v := st.Error
		out.Error = &v
	}
	return apigen.GetAccountExport200JSONResponse(out), nil
}

// DownloadAccountExport implements the matching API operation.
func (h *Handler) DownloadAccountExport(ctx context.Context, req apigen.DownloadAccountExportRequestObject) (apigen.DownloadAccountExportResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	id, err := uuid.Parse(req.Id.String())
	if err != nil {
		return nil, apperr.BadRequest("bad id")
	}
	data, err := h.svc.DownloadAccountExport(ctx, uid, id, "")
	if err != nil {
		return nil, problem(err)
	}
	var exp app.ExportAccount
	if err := json.Unmarshal(data, &exp); err != nil {
		return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "bad export data: "+err.Error(), err)
	}
	out := apigen.AccountExport{
		GeneratedAt:       exp.GeneratedAt,
		Account:           toMe(exp.Account),
		Roles:             make([]apigen.Role, 0, len(exp.Roles)),
		StudentProfile:    nil,
		MentorProfile:     nil,
		MentorApplication: nil,
	}
	for _, r := range exp.Roles {
		out.Roles = append(out.Roles, apigen.Role(r))
	}
	if exp.StudentProfile != nil {
		v := toStudentProfile(*exp.StudentProfile)
		out.StudentProfile = &v
	}
	if exp.MentorProfile != nil {
		v := toMentorProfile(*exp.MentorProfile)
		out.MentorProfile = &v
	}
	if exp.MentorApplication != nil {
		v := toMentorApplication(*exp.MentorApplication)
		out.MentorApplication = &v
	}
	if len(exp.Categories) > 0 {
		m := exp.Categories
		out.Categories = m
	} else {
		out.Categories = map[string]any{}
	}
	return apigen.DownloadAccountExport200JSONResponse(out), nil
}

// ---- realtime ----

// CreateWsTicket implements the matching API operation.
func (h *Handler) CreateWsTicket(ctx context.Context, _ apigen.CreateWsTicketRequestObject) (apigen.CreateWsTicketResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	t, err := h.svc.IssueWSTicket(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.CreateWsTicket200JSONResponse{Ticket: t.Ticket, ExpiresAt: t.ExpiresAt}, nil
}

// ---- student profile ----

// GetStudentProfile implements the matching API operation.
func (h *Handler) GetStudentProfile(ctx context.Context, _ apigen.GetStudentProfileRequestObject) (apigen.GetStudentProfileResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	v, err := h.svc.GetStudentProfile(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	sp := toStudentProfile(v)
	etag := fmt.Sprintf("W/\"%d\"", v.Version)
	return apigen.GetStudentProfile200JSONResponse{Body: sp, Headers: apigen.GetStudentProfile200ResponseHeaders{ETag: &etag}}, nil
}

// PutStudentProfile implements the matching API operation.
func (h *Handler) PutStudentProfile(ctx context.Context, req apigen.PutStudentProfileRequestObject) (apigen.PutStudentProfileResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	version, err := parseVersion(req.Params.IfMatch)
	if err != nil {
		return nil, apperr.BadRequest("bad If-Match")
	}
	edit := domain.StudentProfileEdit{
		University:     nullableStringPtr(req.Body.University),
		Faculty:        nullableStringPtr(req.Body.Faculty),
		StudyYear:      nullableIntPtr(req.Body.StudyYear),
		GraduationYear: nullableIntPtr(req.Body.GraduationYear),
		WeeklyHours:    nullableIntPtr(req.Body.WeeklyHours),
		Bio:            nullableStringPtr(req.Body.Bio),
		OnboardingDone: boolPtr(req.Body.OnboardingDone),
	}
	// The catalog owns job roles; the id is parsed here so a malformed one is a
	// 400 and not a database error.
	if req.Body.TargetRoleId != nil {
		roleID, err := uuid.Parse(req.Body.TargetRoleId.String())
		if err != nil {
			return nil, apperr.BadRequest("bad targetRoleId")
		}
		edit.TargetRoleID = &roleID
	}
	if req.Body.Goal != nil {
		g := domain.Goal(*req.Body.Goal)
		edit.Goal = &g
	}
	if req.Body.Links != nil {
		links := make([]domain.Link, 0, len(*req.Body.Links))
		for _, l := range *req.Body.Links {
			links = append(links, domain.Link{Label: l.Label, URL: l.Url})
		}
		edit.Links = links
	}
	if req.Body.TrackInterest != nil {
		edit.TrackInterest = append([]uuid.UUID{}, *req.Body.TrackInterest...)
	}
	v, err := h.svc.PutStudentProfile(ctx, app.PutStudentProfileCommand{
		UserID:          uid,
		Edit:            edit,
		ExpectedVersion: version,
	})
	if err != nil {
		return nil, problem(err)
	}
	sp := toStudentProfile(v)
	etag := fmt.Sprintf("W/\"%d\"", v.Version)
	return apigen.PutStudentProfile200JSONResponse{Body: sp, Headers: apigen.PutStudentProfile200ResponseHeaders{ETag: &etag}}, nil
}

// ---- mentor profile ----

// GetMentorProfile implements the matching API operation.
func (h *Handler) GetMentorProfile(ctx context.Context, _ apigen.GetMentorProfileRequestObject) (apigen.GetMentorProfileResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	v, err := h.svc.GetMentorProfile(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	mp := toMentorProfile(v)
	etag := fmt.Sprintf("W/\"%d\"", v.Version)
	return apigen.GetMentorProfile200JSONResponse{Body: mp, Headers: apigen.GetMentorProfile200ResponseHeaders{ETag: &etag}}, nil
}

// PutMentorProfile implements the matching API operation.
func (h *Handler) PutMentorProfile(ctx context.Context, req apigen.PutMentorProfileRequestObject) (apigen.PutMentorProfileResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	version, err := parseVersion(req.Params.IfMatch)
	if err != nil {
		return nil, apperr.BadRequest("bad If-Match")
	}
	edit := domain.MentorProfileEdit{
		Kind:               domain.MentorKind(req.Body.Kind),
		Headline:           req.Body.Headline,
		HideCompany:        boolPtr(req.Body.HideCompany),
		MaxSessionsPerWeek: intPtrVal(req.Body.MaxSessionsPerWeek),
	}
	if req.Body.Bio != nil {
		s := *req.Body.Bio
		edit.Bio = &s
	}
	if req.Body.Company != nil {
		s := *req.Body.Company
		edit.Company = &s
	}
	if req.Body.Level != nil {
		l := domain.MentorLevel(*req.Body.Level)
		edit.Level = &l
	}
	if req.Body.YearsExperience != nil {
		n := *req.Body.YearsExperience
		edit.YearsExperience = &n
	}
	if req.Body.Languages != nil {
		edit.Languages = *req.Body.Languages
	}
	if req.Body.Topics != nil {
		edit.Topics = *req.Body.Topics
	}
	if req.Body.TrackIds != nil {
		edit.TrackIDs = append([]uuid.UUID{}, *req.Body.TrackIds...)
	}
	v, err := h.svc.PutMentorProfile(ctx, app.PutMentorProfileCommand{
		UserID:          uid,
		Edit:            edit,
		ExpectedVersion: version,
	})
	if err != nil {
		return nil, problem(err)
	}
	mp := toMentorProfile(v)
	etag := fmt.Sprintf("W/\"%d\"", v.Version)
	return apigen.PutMentorProfile200JSONResponse{Body: mp, Headers: apigen.PutMentorProfile200ResponseHeaders{ETag: &etag}}, nil
}

// ---- mentor applications ----

// SubmitMentorApplication implements the matching API operation.
func (h *Handler) SubmitMentorApplication(ctx context.Context, req apigen.SubmitMentorApplicationRequestObject) (apigen.SubmitMentorApplicationResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	payload := domain.ApplicationPayload{
		Kind:       domain.MentorKind(req.Body.Kind),
		Headline:   req.Body.Headline,
		ProofLinks: []string{},
		Topics:     []string{},
		TrackIDs:   []string{},
	}
	if req.Body.Bio != nil {
		s := *req.Body.Bio
		payload.Bio = &s
	}
	if req.Body.Company != nil {
		s := *req.Body.Company
		payload.Company = &s
	}
	if req.Body.Level != nil {
		s := string(*req.Body.Level)
		payload.Level = &s
	}
	if req.Body.YearsExperience != nil {
		n := *req.Body.YearsExperience
		payload.YearsExperience = &n
	}
	if req.Body.Topics != nil {
		payload.Topics = *req.Body.Topics
	}
	if req.Body.TrackIds != nil {
		for _, id := range *req.Body.TrackIds {
			payload.TrackIDs = append(payload.TrackIDs, id.String())
		}
	}
	if req.Body.ProofLinks != nil {
		payload.ProofLinks = *req.Body.ProofLinks
	}
	v, err := h.svc.SubmitApplication(ctx, app.SubmitApplicationCommand{UserID: uid, Payload: payload})
	if err != nil {
		return nil, problem(err)
	}
	return apigen.SubmitMentorApplication201JSONResponse(toMentorApplication(v.Application)), nil
}

// GetMyMentorApplication implements the matching API operation.
func (h *Handler) GetMyMentorApplication(ctx context.Context, _ apigen.GetMyMentorApplicationRequestObject) (apigen.GetMyMentorApplicationResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	v, err := h.svc.MyApplication(ctx, uid)
	if err != nil {
		return nil, problem(err)
	}
	return apigen.GetMyMentorApplication200JSONResponse(toMentorApplication(v.Application)), nil
}

// ListMentorApplications implements the matching API operation.
func (h *Handler) ListMentorApplications(ctx context.Context, req apigen.ListMentorApplicationsRequestObject) (apigen.ListMentorApplicationsResponseObject, error) {
	_, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	state := domain.ApplicationSubmitted
	if req.Params.State != nil {
		state = domain.ApplicationState(*req.Params.State)
	}
	limit := 0
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	var after *app.Cursor
	if req.Params.Cursor != nil && *req.Params.Cursor != "" {
		var c app.Cursor
		if err := httpx.DecodeCursor(*req.Params.Cursor, &c); err != nil {
			return nil, err
		}
		after = &c
	}
	page, err := h.svc.ListApplications(ctx, app.ListApplicationsQuery{State: state, After: after, Limit: limit})
	if err != nil {
		return nil, problem(err)
	}
	items := make([]apigen.MentorApplication, 0, len(page.Items))
	for _, it := range page.Items {
		items = append(items, toMentorApplication(it.Application))
	}
	out := apigen.MentorApplicationPage{Items: items}
	if page.NextCursor != nil {
		c, err := httpx.EncodeCursor(*page.NextCursor)
		if err != nil {
			return nil, apperr.Wrap(apperr.KindInternal, "internal_error", "cursor encode failed", err)
		}
		out.NextCursor = &c
	}
	return apigen.ListMentorApplications200JSONResponse(out), nil
}

// ApproveMentorApplication implements the matching API operation.
func (h *Handler) ApproveMentorApplication(ctx context.Context, req apigen.ApproveMentorApplicationRequestObject) (apigen.ApproveMentorApplicationResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	id, err := uuid.Parse(req.Id.String())
	if err != nil {
		return nil, apperr.BadRequest("bad id")
	}
	v, err := h.svc.DecideApplication(ctx, app.DecideApplicationCommand{ApplicationID: id, ReviewerID: uid, Approve: true})
	if err != nil {
		return nil, problem(err)
	}
	return apigen.ApproveMentorApplication200JSONResponse(toMentorApplication(v.Application)), nil
}

// RejectMentorApplication implements the matching API operation.
func (h *Handler) RejectMentorApplication(ctx context.Context, req apigen.RejectMentorApplicationRequestObject) (apigen.RejectMentorApplicationResponseObject, error) {
	uid, ok := userID(ctx)
	if !ok {
		return nil, unauthorized()
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	id, err := uuid.Parse(req.Id.String())
	if err != nil {
		return nil, apperr.BadRequest("bad id")
	}
	v, err := h.svc.DecideApplication(ctx, app.DecideApplicationCommand{ApplicationID: id, ReviewerID: uid, Approve: false, Reason: req.Body.Reason})
	if err != nil {
		return nil, problem(err)
	}
	return apigen.RejectMentorApplication200JSONResponse(toMentorApplication(v.Application)), nil
}

// ---- helpers ----

func toMe(m app.Me) apigen.Me {
	out := apigen.Me{
		Id:           m.User.ID,
		Email:        openapi_types.Email(m.User.Email),
		DisplayName:  m.User.DisplayName,
		Locale:       apigen.Locale(m.User.Locale),
		Timezone:     m.User.Timezone,
		Entitlements: m.Entitlements,
		Flags:        m.Flags,
		CreatedAt:    m.User.CreatedAt,
		Roles:        make([]apigen.Role, 0, len(m.User.Roles)),
	}
	for _, r := range m.User.Roles {
		out.Roles = append(out.Roles, apigen.Role(r))
	}
	if m.User.Handle != nil {
		v := *m.User.Handle
		out.Handle = &v
	}
	if m.User.AvatarID != nil {
		v := *m.User.AvatarID
		out.AvatarMediaId = &v
	}
	if m.HandleChangedAt != nil {
		v := *m.HandleChangedAt
		out.HandleChangedAt = &v
	}
	if m.HandleChangeableAt != nil {
		v := *m.HandleChangeableAt
		out.HandleChangeableAt = &v
	}
	if out.Flags == nil {
		out.Flags = map[string]bool{}
	}
	if out.Entitlements == nil {
		out.Entitlements = []string{}
	}
	if out.Roles == nil {
		out.Roles = []apigen.Role{}
	}
	return out
}

func toTokenPair(s app.Session, m app.Me) apigen.TokenPair {
	return apigen.TokenPair{
		AccessToken:      s.AccessToken,
		AccessExpiresAt:  s.AccessExpiry,
		RefreshToken:     s.RefreshToken,
		RefreshExpiresAt: s.RefreshExpiry,
		User:             toMe(m),
	}
}

func toStudentProfile(v app.StudentProfileView) apigen.StudentProfile {
	p := v.Profile
	out := apigen.StudentProfile{
		UserId:         p.UserID,
		Version:        v.Version,
		OnboardingDone: p.OnboardingDone,
		Links:          []apigen.ProfileLink{},
		TrackInterest:  []openapi_types.UUID{},
	}
	if p.University != nil {
		v := *p.University
		out.University = &v
	}
	if p.Faculty != nil {
		v := *p.Faculty
		out.Faculty = &v
	}
	if p.StudyYear != nil {
		v := *p.StudyYear
		out.StudyYear = &v
	}
	if p.GraduationYear != nil {
		v := *p.GraduationYear
		out.GraduationYear = &v
	}
	if p.TargetRoleID != nil {
		// openapi_types.UUID is an alias of uuid.UUID, so no conversion is needed.
		out.TargetRoleId = p.TargetRoleID
	}
	if p.Goal != nil {
		v := apigen.Goal(*p.Goal)
		out.Goal = &v
	}
	if p.WeeklyHours != nil {
		v := *p.WeeklyHours
		out.WeeklyHours = &v
	}
	if p.Bio != nil {
		v := *p.Bio
		out.Bio = &v
	}
	for _, l := range p.Links {
		out.Links = append(out.Links, apigen.ProfileLink{Label: l.Label, Url: l.URL})
	}
	out.TrackInterest = append(out.TrackInterest, p.TrackInterest...)
	if !p.UpdatedAt.IsZero() {
		v := p.UpdatedAt
		out.UpdatedAt = &v
	}
	return out
}

func toMentorProfile(v app.MentorProfileView) apigen.MentorProfile {
	p := v.Profile
	out := apigen.MentorProfile{
		UserId:             p.UserID,
		Kind:               apigen.MentorKind(p.Kind),
		Headline:           p.Headline,
		HideCompany:        p.HideCompany,
		Languages:          p.Languages,
		MaxSessionsPerWeek: p.MaxSessionsPerWeek,
		Status:             apigen.MentorStatus(p.Status),
		Topics:             p.Topics,
		TrackIds:           []openapi_types.UUID{},
		VerificationLevel:  apigen.VerificationLevel(p.VerificationLevel),
		Version:            v.Version,
	}
	if p.Bio != nil {
		v := *p.Bio
		out.Bio = &v
	}
	if p.Company != nil {
		v := *p.Company
		out.Company = &v
	}
	if p.Level != nil {
		v := apigen.MentorLevel(*p.Level)
		out.Level = &v
	}
	if p.YearsExperience != nil {
		v := *p.YearsExperience
		out.YearsExperience = &v
	}
	out.TrackIds = append(out.TrackIds, p.TrackIDs...)
	if !p.UpdatedAt.IsZero() {
		v := p.UpdatedAt
		out.UpdatedAt = &v
	}
	if out.Languages == nil {
		out.Languages = []string{}
	}
	if out.Topics == nil {
		out.Topics = []string{}
	}
	return out
}

func toMentorApplication(a domain.MentorApplication) apigen.MentorApplication {
	out := apigen.MentorApplication{
		Id:         a.ID,
		UserId:     a.UserID,
		Headline:   a.Payload.Headline,
		Kind:       apigen.MentorKind(a.Payload.Kind),
		ProofLinks: a.Payload.ProofLinks,
		Topics:     a.Payload.Topics,
		CreatedAt:  a.CreatedAt,
		State:      apigen.ApplicationState(a.State),
	}
	if a.Payload.Bio != nil {
		v := *a.Payload.Bio
		out.Bio = &v
	}
	if a.Payload.Company != nil {
		v := *a.Payload.Company
		out.Company = &v
	}
	if a.Payload.Level != nil {
		v := apigen.MentorLevel(*a.Payload.Level)
		out.Level = &v
	}
	if a.Payload.YearsExperience != nil {
		v := *a.Payload.YearsExperience
		out.YearsExperience = &v
	}
	out.TrackIds = []openapi_types.UUID{}
	for _, s := range a.Payload.TrackIDs {
		if id, err := uuid.Parse(s); err == nil {
			out.TrackIds = append(out.TrackIds, id)
		}
	}
	if a.ReviewedBy != nil {
		v := *a.ReviewedBy
		out.ReviewedBy = &v
	}
	if a.ReviewedAt != nil {
		v := *a.ReviewedAt
		out.ReviewedAt = &v
	}
	if a.Reason != nil {
		v := *a.Reason
		out.Reason = &v
	}
	if out.ProofLinks == nil {
		out.ProofLinks = []string{}
	}
	if out.Topics == nil {
		out.Topics = []string{}
	}
	if out.TrackIds == nil {
		out.TrackIds = []openapi_types.UUID{}
	}
	return out
}

func parseVersion(s string) (int, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "W/")
	s = strings.Trim(s, "\"")
	if s == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func boolPtr(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}

func intPtrVal(i *int) int {
	if i == nil {
		return 0
	}
	return *i
}

func nullableStringPtr(n *string) *string {
	return n
}

func nullableIntPtr(n *int) *int {
	return n
}

func unauthorized() error {
	return apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "Sign in first.", nil)
}
