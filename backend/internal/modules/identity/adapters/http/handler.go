// Package http is the identity module's HTTP adapter. It implements the
// generated strict interface and translates between wire types and app types.
package http

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"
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
		WeeklyHours:    nullableIntPtr(req.Body.WeeklyHours),
		Bio:            nullableStringPtr(req.Body.Bio),
		OnboardingDone: boolPtr(req.Body.OnboardingDone),
	}
	if v, err := req.Body.Goal.Get(); err == nil {
		g := domain.Goal(v)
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
	if v, err := req.Body.Bio.Get(); err == nil {
		s := v
		edit.Bio = &s
	}
	if v, err := req.Body.Company.Get(); err == nil {
		s := v
		edit.Company = &s
	}
	if v, err := req.Body.Level.Get(); err == nil {
		l := domain.MentorLevel(v)
		edit.Level = &l
	}
	if v, err := req.Body.YearsExperience.Get(); err == nil {
		n := v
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
	if v, err := req.Body.Bio.Get(); err == nil {
		s := v
		payload.Bio = &s
	}
	if v, err := req.Body.Company.Get(); err == nil {
		s := v
		payload.Company = &s
	}
	if v, err := req.Body.Level.Get(); err == nil {
		s := string(v)
		payload.Level = &s
	}
	if v, err := req.Body.YearsExperience.Get(); err == nil {
		n := v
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
		out.NextCursor = nullable.NewNullableWithValue(c)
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
		out.Handle = nullable.NewNullableWithValue(*m.User.Handle)
	}
	if m.User.AvatarID != nil {
		out.AvatarMediaId = nullable.NewNullableWithValue(*m.User.AvatarID)
	}
	if m.HandleChangedAt != nil {
		out.HandleChangedAt = nullable.NewNullableWithValue(*m.HandleChangedAt)
	}
	if m.HandleChangeableAt != nil {
		out.HandleChangeableAt = nullable.NewNullableWithValue(*m.HandleChangeableAt)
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
		out.University = nullable.NewNullableWithValue(*p.University)
	}
	if p.Faculty != nil {
		out.Faculty = nullable.NewNullableWithValue(*p.Faculty)
	}
	if p.StudyYear != nil {
		out.StudyYear = nullable.NewNullableWithValue(*p.StudyYear)
	}
	if p.Goal != nil {
		out.Goal = nullable.NewNullableWithValue(apigen.Goal(*p.Goal))
	}
	if p.WeeklyHours != nil {
		out.WeeklyHours = nullable.NewNullableWithValue(*p.WeeklyHours)
	}
	if p.Bio != nil {
		out.Bio = nullable.NewNullableWithValue(*p.Bio)
	}
	for _, l := range p.Links {
		out.Links = append(out.Links, apigen.ProfileLink{Label: l.Label, Url: l.URL})
	}
	out.TrackInterest = append(out.TrackInterest, p.TrackInterest...)
	if !p.UpdatedAt.IsZero() {
		out.UpdatedAt = nullable.NewNullableWithValue(p.UpdatedAt)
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
		out.Bio = nullable.NewNullableWithValue(*p.Bio)
	}
	if p.Company != nil {
		out.Company = nullable.NewNullableWithValue(*p.Company)
	}
	if p.Level != nil {
		out.Level = nullable.NewNullableWithValue(apigen.MentorLevel(*p.Level))
	}
	if p.YearsExperience != nil {
		out.YearsExperience = nullable.NewNullableWithValue(*p.YearsExperience)
	}
	out.TrackIds = append(out.TrackIds, p.TrackIDs...)
	if !p.UpdatedAt.IsZero() {
		out.UpdatedAt = nullable.NewNullableWithValue(p.UpdatedAt)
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
		out.Bio = nullable.NewNullableWithValue(*a.Payload.Bio)
	}
	if a.Payload.Company != nil {
		out.Company = nullable.NewNullableWithValue(*a.Payload.Company)
	}
	if a.Payload.Level != nil {
		out.Level = nullable.NewNullableWithValue(apigen.MentorLevel(*a.Payload.Level))
	}
	if a.Payload.YearsExperience != nil {
		out.YearsExperience = nullable.NewNullableWithValue(*a.Payload.YearsExperience)
	}
	out.TrackIds = []openapi_types.UUID{}
	for _, s := range a.Payload.TrackIDs {
		if id, err := uuid.Parse(s); err == nil {
			out.TrackIds = append(out.TrackIds, id)
		}
	}
	if a.ReviewedBy != nil {
		out.ReviewedBy = nullable.NewNullableWithValue(*a.ReviewedBy)
	}
	if a.ReviewedAt != nil {
		out.ReviewedAt = nullable.NewNullableWithValue(*a.ReviewedAt)
	}
	if a.Reason != nil {
		out.Reason = nullable.NewNullableWithValue(*a.Reason)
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

func nullableStringPtr(n nullable.Nullable[string]) *string {
	v, err := n.Get()
	if err != nil {
		return nil
	}
	return &v
}

func nullableIntPtr(n nullable.Nullable[int]) *int {
	v, err := n.Get()
	if err != nil {
		return nil
	}
	return &v
}

func unauthorized() error {
	return apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "Sign in first.", nil)
}
