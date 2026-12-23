package media

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/auth"
)

// Handler implements the upload HTTP operations.
type Handler struct {
	svc *Service
	log *slog.Logger
}

// NewHandler returns a handler over svc.
func NewHandler(log *slog.Logger, svc *Service) *Handler {
	return &Handler{svc: svc, log: log}
}

func requireCaller(ctx context.Context) (uuid.UUID, error) {
	p, ok := auth.PrincipalFrom(ctx)
	if !ok || p.UserID == uuid.Nil {
		return uuid.Nil, apperr.Wrap(apperr.KindUnauthorized, "unauthenticated", "sign in first", nil)
	}
	return p.UserID, nil
}

func translate(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, ErrQuotaExceeded):
		return apperr.Wrap(apperr.KindRateLimited, "upload_quota_exceeded", "daily upload limit reached", nil)
	case errors.Is(err, ErrTooLarge):
		return apperr.Wrap(apperr.KindValidation, "payload_too_large", "the upload would pass the 100 MB submission cap", nil)
	case errors.Is(err, ErrInvalidUpload):
		return apperr.BadRequest("invalid upload")
	case errors.Is(err, ErrNotFound):
		return apperr.NotFound("the upload does not exist")
	default:
		return apperr.Wrap(apperr.KindInternal, "internal_error", "upload request failed", err)
	}
}

// PresignUpload implements the port.
func (h *Handler) PresignUpload(ctx context.Context, req apigen.PresignUploadRequestObject) (apigen.PresignUploadResponseObject, error) {
	uid, err := requireCaller(ctx)
	if err != nil {
		return nil, err
	}
	if req.Body == nil {
		return nil, apperr.BadRequest("missing body")
	}
	id, put, err := h.svc.Presign(ctx, uid, Upload{
		Kind:        Kind(req.Body.Kind),
		ContentType: req.Body.ContentType,
		SizeBytes:   req.Body.SizeBytes,
	})
	if err != nil {
		return nil, translate(err)
	}
	return apigen.PresignUpload201JSONResponse(apigen.UploadPresigned{
		UploadId:  id,
		Url:       put.URL,
		Method:    put.Method,
		Headers:   put.Headers,
		ExpiresAt: put.ExpiresAt,
	}), nil
}

// CompleteUpload implements the port.
func (h *Handler) CompleteUpload(ctx context.Context, req apigen.CompleteUploadRequestObject) (apigen.CompleteUploadResponseObject, error) {
	uid, err := requireCaller(ctx)
	if err != nil {
		return nil, err
	}
	obj, err := h.svc.Complete(ctx, uid, req.Id)
	if err != nil {
		return nil, translate(err)
	}
	return apigen.CompleteUpload200JSONResponse(apigen.UploadObject{
		Id:           obj.ID,
		Kind:         string(obj.Kind),
		ContentType:  obj.ContentType,
		SizeBytes:    obj.SizeBytes,
		State:        string(obj.State),
		ScanState:    string(obj.ScanState),
		ThumbnailKey: obj.ThumbnailKey,
		CreatedAt:    obj.CreatedAt,
	}), nil
}
