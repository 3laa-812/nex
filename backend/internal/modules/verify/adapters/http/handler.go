// Package http is the verify module HTTP adapter.
package http

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/3laa-812/nex/backend/internal/modules/verify/app"
	"github.com/3laa-812/nex/backend/internal/modules/verify/domain"
	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// Handler implements the verify HTTP operations.
type Handler struct {
	log *slog.Logger
	svc *app.Service
}

// New returns a handler over the verify service.
func New(log *slog.Logger, svc *app.Service) *Handler {
	return &Handler{log: log, svc: svc}
}

func callerID(ctx context.Context) uuid.UUID {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok {
		return uuid.Nil
	}
	return p.UserID
}

// SubmitReview implements the matching API operation.
func (h *Handler) SubmitReview(ctx context.Context, req apigen.SubmitReviewRequestObject) (apigen.SubmitReviewResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	scores := make([]domain.ReviewScore, 0, len(req.Body.Scores))
	for _, s := range req.Body.Scores {
		scores = append(scores, domain.ReviewScore{CriterionKey: s.CriterionKey, Score: s.Score})
	}
	result, err := h.svc.SubmitReview(ctx, req.Id, uid, domain.ReviewInput{
		RubricID: req.Body.RubricId,
		Scores:   scores,
		Verdict:  domain.Verdict(req.Body.Verdict),
		Feedback: req.Body.Feedback,
	})
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.SubmitReview201JSONResponse(apigen.ReviewResult{
		Id:              result.ID,
		SubmissionState: apigen.ReviewResultSubmissionState(result.SubmissionState),
		EvidenceCreated: result.EvidenceCreated,
	}), nil
}

// PutReviewerSettings implements the matching API operation.
func (h *Handler) PutReviewerSettings(ctx context.Context, req apigen.PutReviewerSettingsRequestObject) (apigen.PutReviewerSettingsResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	skills := make([]uuid.UUID, 0, len(req.Body.SkillIds))
	skills = append(skills, req.Body.SkillIds...)
	reviewer, err := h.svc.UpdateReviewerSettings(ctx, uid, req.Body.WeeklyCap, skills)
	if err != nil {
		return nil, app.Translate(err)
	}
	return apigen.PutReviewerSettings200JSONResponse(apigen.ReviewerSettings{
		WeeklyCap: reviewer.WeeklyCap,
		SkillIds:  reviewer.SkillIDs,
	}), nil
}

// ListReviewerQueue implements the matching API operation.
func (h *Handler) ListReviewerQueue(ctx context.Context, req apigen.ListReviewerQueueRequestObject) (apigen.ListReviewerQueueResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	state := ""
	if req.Params.State != nil {
		state = string(*req.Params.State)
	}
	cursor := ""
	if req.Params.Cursor != nil {
		cursor = *req.Params.Cursor
	}
	limit := 0
	if req.Params.Limit != nil {
		limit = *req.Params.Limit
	}
	page, err := h.svc.ListReviewerQueue(ctx, uid, state, cursor, limit)
	if err != nil {
		return nil, app.Translate(err)
	}
	items := make([]apigen.ReviewerQueueItem, 0, len(page.Items))
	for _, it := range page.Items {
		items = append(items, apigen.ReviewerQueueItem{
			Id:              it.ID,
			SubmissionId:    it.SubmissionID,
			MissionId:       it.MissionID,
			MissionTitle:    it.MissionTitle,
			State:           apigen.ReviewerQueueItemState(it.State),
			ReviewerKind:    apigen.ReviewerQueueItemReviewerKind(it.ReviewerKind),
			AssignedAt:      it.AssignedAt,
			DueAt:           it.DueAt,
			SubmissionState: apigen.ReviewerQueueItemSubmissionState(it.SubmissionState),
			Attempt:         it.Attempt,
			Difficulty:      it.Difficulty,
		})
	}
	out := apigen.ReviewerQueuePage{Items: items}
	if page.NextCursor != nil {
		out.NextCursor = nullable.NewNullableWithValue(*page.NextCursor)
	} else {
		out.NextCursor = nullable.NewNullNullable[string]()
	}
	return apigen.ListReviewerQueue200JSONResponse(out), nil
}

// GetReviewerAssignment implements the matching API operation.
func (h *Handler) GetReviewerAssignment(ctx context.Context, req apigen.GetReviewerAssignmentRequestObject) (apigen.GetReviewerAssignmentResponseObject, error) {
	uid := callerID(ctx)
	if uid == uuid.Nil {
		return nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	d, err := h.svc.GetReviewerAssignment(ctx, uid, req.Id)
	if err != nil {
		return nil, app.Translate(err)
	}
	snapshot := apigen.ReviewSnapshot{
		SubmissionId: d.Snapshot.SubmissionID,
		MissionId:    d.Snapshot.MissionID,
		State:        d.Snapshot.State,
		Attempt:      d.Snapshot.Attempt,
		Artifacts:    make([]apigen.SubmissionArtifact, 0, len(d.Snapshot.Artifacts)),
	}
	if d.Snapshot.TeamID != nil {
		snapshot.TeamId = nullable.NewNullableWithValue(*d.Snapshot.TeamID)
	} else {
		snapshot.TeamId = nullable.NewNullNullable[openapi_types.UUID]()
	}
	if d.Snapshot.SubmittedBy != uuid.Nil {
		id := d.Snapshot.SubmittedBy
		snapshot.SubmittedBy = &id
	}
	snapshot.Summary = toNullableString(d.Snapshot.Summary)
	snapshot.RepoUrl = toNullableString(d.Snapshot.RepoURL)
	snapshot.CommitSha = toNullableString(d.Snapshot.CommitSHA)
	snapshot.SnapshotKey = toNullableString(d.Snapshot.SnapshotKey)
	snapshot.SnapshotUrl = toNullableString(d.Snapshot.SnapshotURL)
	if d.Snapshot.SnapshotURLExpiresAt != nil {
		snapshot.SnapshotUrlExpiresAt = nullable.NewNullableWithValue(*d.Snapshot.SnapshotURLExpiresAt)
	} else {
		snapshot.SnapshotUrlExpiresAt = nullable.NewNullNullable[time.Time]()
	}
	if d.Snapshot.SubmittedAt != nil {
		snapshot.SubmittedAt = nullable.NewNullableWithValue(*d.Snapshot.SubmittedAt)
	} else {
		snapshot.SubmittedAt = nullable.NewNullNullable[time.Time]()
	}
	for _, a := range d.Snapshot.Artifacts {
		snapshot.Artifacts = append(snapshot.Artifacts, apigen.SubmissionArtifact{
			UploadId:       a.MediaID,
			DeliverableKey: a.DeliverableKey,
		})
	}
	logItems := make([]apigen.ProcessLogEntry, 0, len(d.ProcessLog))
	for _, e := range d.ProcessLog {
		entry := apigen.ProcessLogEntry{
			Id:           e.ID,
			SubmissionId: e.SubmissionID,
			AuthorId:     e.AuthorID,
			ClientId:     e.ClientID,
			Kind:         apigen.ProcessLogEntryKind(e.Kind),
			CreatedAt:    e.CreatedAt,
		}
		entry.Body.Text = e.Text
		logItems = append(logItems, entry)
	}
	return apigen.GetReviewerAssignment200JSONResponse(apigen.ReviewerAssignmentDetail{
		Id:              d.ID,
		SubmissionId:    d.SubmissionID,
		MissionId:       d.MissionID,
		MissionTitle:    d.MissionTitle,
		State:           apigen.ReviewerAssignmentDetailState(d.State),
		ReviewerKind:    apigen.ReviewerAssignmentDetailReviewerKind(d.ReviewerKind),
		AssignedAt:      d.AssignedAt,
		DueAt:           d.DueAt,
		SubmissionState: apigen.ReviewerAssignmentDetailSubmissionState(d.SubmissionState),
		Attempt:         d.Attempt,
		Difficulty:      d.Difficulty,
		Snapshot:        snapshot,
		ProcessLog:      logItems,
		Rubric:          toAPIRubric(d.Rubric),
	}), nil
}

func toNullableString(v *string) nullable.Nullable[string] {
	if v == nil {
		return nullable.NewNullNullable[string]()
	}
	return nullable.NewNullableWithValue(*v)
}

func toAPIRubric(r domain.Rubric) apigen.Rubric {
	out := apigen.Rubric{
		Id:       r.ID,
		Slug:     r.Slug,
		Version:  r.Version,
		Title:    apigen.LocalizedText{Ar: r.Title["ar"], En: r.Title["en"]},
		Status:   apigen.RubricStatus(r.Status),
		Criteria: make([]apigen.RubricCriterion, 0, len(r.Criteria)),
	}
	for _, c := range r.Criteria {
		criterion := apigen.RubricCriterion{
			Key:     c.Key,
			Label:   apigen.LocalizedText{Ar: c.Label["ar"], En: c.Label["en"]},
			SkillId: c.SkillID,
			Weight:  c.Weight,
			Levels:  make([]apigen.RubricLevel, 0, len(c.Levels)),
		}
		for _, l := range c.Levels {
			criterion.Levels = append(criterion.Levels, apigen.RubricLevel{
				Score:       l.Score,
				Description: apigen.LocalizedText{Ar: l.Description["ar"], En: l.Description["en"]},
			})
		}
		out.Criteria = append(out.Criteria, criterion)
	}
	return out
}
