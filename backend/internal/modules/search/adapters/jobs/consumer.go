// Package jobs holds the search document consumers (M12-T2).
//
//nolint:revive
package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	searchdomain "github.com/3laa-812/nex/backend/internal/modules/search/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// ConsumerSearch is the consumer name for search document indexing.
const ConsumerSearch = "search.index"

const (
	eventMentorApproved   = "mentor.approved"
	eventProfileUpdated   = "profile.updated"
	eventRoadmapPublished = "roadmap.published"
	eventRoomCreated      = "room.created"
	eventMissionPublished = "mission.published"
)

// Service is the subset of the search app the consumer uses.
type Service interface {
	UpsertMentorDoc(ctx context.Context, d searchdomain.MentorDoc) error
	UpsertRoadmapDoc(ctx context.Context, d searchdomain.RoadmapDoc) error
	UpsertRoomDoc(ctx context.Context, d searchdomain.RoomDoc) error
	UpsertMissionDoc(ctx context.Context, d searchdomain.MissionDoc) error
}

// MentorSource resolves mentor document facts cross-module.
type MentorSource interface {
	MentorDoc(ctx context.Context, mentorID uuid.UUID) (searchdomain.MentorDoc, error)
}

// RoadmapSource resolves roadmap document facts cross-module.
type RoadmapSource interface {
	RoadmapDoc(ctx context.Context, roadmapID uuid.UUID, version int) (searchdomain.RoadmapDoc, error)
}

// RoomSource resolves room document facts cross-module.
type RoomSource interface {
	RoomDoc(ctx context.Context, roomID uuid.UUID) (searchdomain.RoomDoc, error)
}

// MissionSource resolves mission document facts cross-module.
type MissionSource interface {
	MissionDoc(ctx context.Context, missionID uuid.UUID) (searchdomain.MissionDoc, error)
}

// Subscribe registers search.index consumers for the events that build or
// refresh documents. A failing fetch leaves the previous document in place.
func Subscribe(reg *events.Registry, svc Service, mentorSrc MentorSource, roadmapSrc RoadmapSource, roomSrc RoomSource, missionSrc MissionSource) error {
	if mentorSrc != nil {
		if err := reg.Subscribe(eventMentorApproved, ConsumerSearch, func(ctx context.Context, _ db.Tx, e events.Event) error {
			var data struct {
				UserID uuid.UUID `json:"userId"`
			}
			if err := json.Unmarshal(e.Data, &data); err != nil {
				return fmt.Errorf("search: decode %s: %w", eventMentorApproved, err)
			}
			if data.UserID == uuid.Nil {
				return fmt.Errorf("search: %s has no user id", eventMentorApproved)
			}
			doc, err := mentorSrc.MentorDoc(ctx, data.UserID)
			if err != nil {
				return err
			}
			if doc.DocVersion == 0 {
				doc.DocVersion = 1
			}
			return svc.UpsertMentorDoc(ctx, doc)
		}); err != nil {
			return err
		}
		if err := reg.Subscribe(eventProfileUpdated, ConsumerSearch, func(ctx context.Context, _ db.Tx, e events.Event) error {
			var data struct {
				UserID uuid.UUID `json:"userId"`
				Kind   string    `json:"kind"`
			}
			if err := json.Unmarshal(e.Data, &data); err != nil {
				return fmt.Errorf("search: decode %s: %w", eventProfileUpdated, err)
			}
			if data.Kind != "mentor" || data.UserID == uuid.Nil {
				return nil
			}
			doc, err := mentorSrc.MentorDoc(ctx, data.UserID)
			if err != nil {
				return err
			}
			if doc.DocVersion == 0 {
				doc.DocVersion = 1
			}
			return svc.UpsertMentorDoc(ctx, doc)
		}); err != nil {
			return err
		}
	}

	if roadmapSrc != nil {
		if err := reg.Subscribe(eventRoadmapPublished, ConsumerSearch, func(ctx context.Context, _ db.Tx, e events.Event) error {
			var data struct {
				RoadmapID uuid.UUID `json:"roadmapId"`
				Version   int       `json:"version"`
			}
			if err := json.Unmarshal(e.Data, &data); err != nil {
				return fmt.Errorf("search: decode %s: %w", eventRoadmapPublished, err)
			}
			if data.RoadmapID == uuid.Nil {
				return fmt.Errorf("search: %s has no roadmap id", eventRoadmapPublished)
			}
			doc, err := roadmapSrc.RoadmapDoc(ctx, data.RoadmapID, data.Version)
			if err != nil {
				return err
			}
			if doc.DocVersion == 0 {
				doc.DocVersion = data.Version
			}
			return svc.UpsertRoadmapDoc(ctx, doc)
		}); err != nil {
			return err
		}
	}

	if roomSrc != nil {
		if err := reg.Subscribe(eventRoomCreated, ConsumerSearch, func(ctx context.Context, _ db.Tx, e events.Event) error {
			var data struct {
				RoomID uuid.UUID `json:"roomId"`
			}
			if err := json.Unmarshal(e.Data, &data); err != nil {
				return fmt.Errorf("search: decode %s: %w", eventRoomCreated, err)
			}
			if data.RoomID == uuid.Nil {
				return fmt.Errorf("search: %s has no room id", eventRoomCreated)
			}
			doc, err := roomSrc.RoomDoc(ctx, data.RoomID)
			if err != nil {
				return err
			}
			if doc.DocVersion == 0 {
				doc.DocVersion = 1
			}
			return svc.UpsertRoomDoc(ctx, doc)
		}); err != nil {
			return err
		}
	}

	if missionSrc != nil {
		if err := reg.Subscribe(eventMissionPublished, ConsumerSearch, func(ctx context.Context, _ db.Tx, e events.Event) error {
			var data struct {
				MissionID uuid.UUID `json:"missionId"`
			}
			if err := json.Unmarshal(e.Data, &data); err != nil {
				return fmt.Errorf("search: decode %s: %w", eventMissionPublished, err)
			}
			if data.MissionID == uuid.Nil {
				return fmt.Errorf("search: %s has no mission id", eventMissionPublished)
			}
			doc, err := missionSrc.MissionDoc(ctx, data.MissionID)
			if err != nil {
				return err
			}
			if doc.DocVersion == 0 {
				doc.DocVersion = 1
			}
			return svc.UpsertMissionDoc(ctx, doc)
		}); err != nil {
			return err
		}
	}

	return nil
}
