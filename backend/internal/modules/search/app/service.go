// Package app is the search module application layer.
package app

import (
	"context"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/search/domain"
)

// Repository is the search persistence port.
type Repository interface {
	UpsertMentorDoc(ctx context.Context, d domain.MentorDoc) error
	UpsertRoadmapDoc(ctx context.Context, d domain.RoadmapDoc) error
	UpsertRoomDoc(ctx context.Context, d domain.RoomDoc) error
	UpsertMissionDoc(ctx context.Context, d domain.MissionDoc) error
	SearchMentors(ctx context.Context, q string, trackID *uuid.UUID, kind, status string, limit int) ([]domain.MentorDoc, error)
	SearchRoadmaps(ctx context.Context, q string, trackID *uuid.UUID, status string, limit int) ([]domain.RoadmapDoc, error)
	SearchRooms(ctx context.Context, q string, status string, limit int) ([]domain.RoomDoc, error)
}

// Service implements search use cases.
type Service struct {
	repo Repository
}

// New creates a Service.
func New(repo Repository) *Service { return &Service{repo: repo} }

// UpsertMentorDoc stores a mentor document with doc_version guard (older events never overwrite newer).
func (s *Service) UpsertMentorDoc(ctx context.Context, d domain.MentorDoc) error {
	d.NameNorm = domain.Normalize(d.NameNorm)
	d.HeadlineNorm = domain.Normalize(d.HeadlineNorm)
	d.TopicsNorm = domain.Normalize(d.TopicsNorm)
	return s.repo.UpsertMentorDoc(ctx, d)
}

// UpsertRoadmapDoc stores a roadmap document.
func (s *Service) UpsertRoadmapDoc(ctx context.Context, d domain.RoadmapDoc) error {
	d.TitleNorm = domain.Normalize(d.TitleNorm)
	d.SummaryNorm = domain.Normalize(d.SummaryNorm)
	return s.repo.UpsertRoadmapDoc(ctx, d)
}

// UpsertRoomDoc stores a room document.
func (s *Service) UpsertRoomDoc(ctx context.Context, d domain.RoomDoc) error {
	d.TitleNorm = domain.Normalize(d.TitleNorm)
	d.SubjectNorm = domain.Normalize(d.SubjectNorm)
	return s.repo.UpsertRoomDoc(ctx, d)
}

// UpsertMissionDoc stores a mission document.
func (s *Service) UpsertMissionDoc(ctx context.Context, d domain.MissionDoc) error {
	d.TitleNorm = domain.Normalize(d.TitleNorm)
	d.BriefNorm = domain.Normalize(d.BriefNorm)
	return s.repo.UpsertMissionDoc(ctx, d)
}

// SearchMentors runs a ranked mentor search.
func (s *Service) SearchMentors(ctx context.Context, q string, trackID *uuid.UUID, kind, status string, limit int) ([]domain.MentorDoc, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	nq := domain.Normalize(q)
	return s.repo.SearchMentors(ctx, nq, trackID, kind, status, limit)
}

// SearchRoadmaps runs a roadmap search.
func (s *Service) SearchRoadmaps(ctx context.Context, q string, trackID *uuid.UUID, status string, limit int) ([]domain.RoadmapDoc, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	nq := domain.Normalize(q)
	return s.repo.SearchRoadmaps(ctx, nq, trackID, status, limit)
}

// SearchRooms runs a room search.
func (s *Service) SearchRooms(ctx context.Context, q string, status string, limit int) ([]domain.RoomDoc, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	nq := domain.Normalize(q)
	return s.repo.SearchRooms(ctx, nq, status, limit)
}
