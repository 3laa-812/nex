// Package api media delegation.
package api

import (
	"context"

	apigen "github.com/3laa-812/nex/backend/internal/platform/api/gen"
)

func mediaNotMounted() (int, apigen.Problem) {
	detail := "media module is not mounted yet"
	status := 501
	return status, apigen.Problem{
		Type:   "about:blank",
		Title:  "Not Implemented",
		Status: status,
		Detail: &detail,
	}
}

func (s *Server) delegMedia() bool { return s.uploads != nil }

// PresignUpload delegates to the media module.
func (s *Server) PresignUpload(ctx context.Context, r apigen.PresignUploadRequestObject) (apigen.PresignUploadResponseObject, error) {
	if !s.delegMedia() {
		code, body := mediaNotMounted()
		return apigen.PresignUploaddefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.uploads.PresignUpload(ctx, r)
}

// CompleteUpload delegates to the media module.
func (s *Server) CompleteUpload(ctx context.Context, r apigen.CompleteUploadRequestObject) (apigen.CompleteUploadResponseObject, error) {
	if !s.delegMedia() {
		code, body := mediaNotMounted()
		return apigen.CompleteUploaddefaultApplicationProblemPlusJSONResponse{StatusCode: code, Body: body}, nil
	}
	return s.uploads.CompleteUpload(ctx, r)
}
