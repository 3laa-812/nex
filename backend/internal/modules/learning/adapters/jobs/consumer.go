// Package jobs holds the learning event consumers (M7-T5).
package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

// The consumer names of 06-events-and-jobs §5.
const (
	ConsumerSkillState = "learning.skillstate"
	ConsumerGap        = "learning.gap"
	ConsumerActivity   = "learning.activity"
)

const (
	eventSkillConfidence  = "skill_confidence.updated"
	eventEvidenceAdded    = "evidence.added"
	eventRoadmapPublished = "roadmap.published"
	eventRoomSessionEnded = "room.session.ended"
)

// Service is the subset of the learning app API the consumers use.
type Service interface {
	ApplySkillConfidence(ctx context.Context, tx db.Tx, userID, skillID uuid.UUID, level int, band string, at time.Time) error
	RebuildGapReports(ctx context.Context, tx db.Tx, userID uuid.UUID) error
	RecomputeSkillState(ctx context.Context, tx db.Tx, userID uuid.UUID) error
	RoadmapUsers(ctx context.Context, tx db.Tx, roadmapID uuid.UUID) ([]uuid.UUID, error)
	RecordRoomAttendance(ctx context.Context, tx db.Tx, userID uuid.UUID, at time.Time) error
}

// Subscribe registers learning.skillstate for skill_confidence.updated and
// learning.gap for evidence.added, skill_confidence.updated and
// roadmap.published. Both consumers are natural idempotent (upserts guarded
// by timestamps), so a replay changes nothing.
func Subscribe(reg *events.Registry, svc Service) error {
	if err := reg.Subscribe(eventSkillConfidence, ConsumerSkillState, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			StudentID  uuid.UUID `json:"studentId"`
			SkillID    uuid.UUID `json:"skillId"`
			Level      int       `json:"level"`
			Confidence string    `json:"confidence"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("learning: decode %s: %w", eventSkillConfidence, err)
		}
		if data.StudentID == uuid.Nil || data.SkillID == uuid.Nil {
			return errors.New("learning: " + eventSkillConfidence + " needs a student id and a skill id")
		}
		at := e.OccurredAt
		if at.IsZero() {
			at = time.Now().UTC()
		}
		return svc.ApplySkillConfidence(ctx, tx, data.StudentID, data.SkillID, data.Level, data.Confidence, at)
	}); err != nil {
		return err
	}

	rebuild := func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			StudentID uuid.UUID `json:"studentId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("learning: decode %s: %w", e.Type, err)
		}
		if data.StudentID == uuid.Nil {
			return errors.New("learning: " + e.Type + " has no student id")
		}
		return svc.RebuildGapReports(ctx, tx, data.StudentID)
	}
	if err := reg.Subscribe(eventEvidenceAdded, ConsumerGap, rebuild); err != nil {
		return err
	}
	if err := reg.Subscribe(eventSkillConfidence, ConsumerGap, rebuild); err != nil {
		return err
	}
	if err := reg.Subscribe(eventRoadmapPublished, ConsumerGap, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			RoadmapID uuid.UUID `json:"roadmapId"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("learning: decode %s: %w", eventRoadmapPublished, err)
		}
		if data.RoadmapID == uuid.Nil {
			return errors.New("learning: " + eventRoadmapPublished + " has no roadmap id")
		}
		users, err := svc.RoadmapUsers(ctx, tx, data.RoadmapID)
		if err != nil {
			return err
		}
		for _, userID := range users {
			if err := svc.RecomputeSkillState(ctx, tx, userID); err != nil {
				return err
			}
			if err := svc.RebuildGapReports(ctx, tx, userID); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err := reg.Subscribe(eventRoomSessionEnded, ConsumerActivity, func(ctx context.Context, tx db.Tx, e events.Event) error {
		var data struct {
			Attendees []struct {
				UserID  uuid.UUID `json:"userId"`
				Minutes int       `json:"minutes"`
			} `json:"attendees"`
		}
		if err := json.Unmarshal(e.Data, &data); err != nil {
			return fmt.Errorf("learning: decode %s: %w", eventRoomSessionEnded, err)
		}
		at := e.OccurredAt
		if at.IsZero() {
			at = time.Now().UTC()
		}
		for _, a := range data.Attendees {
			if a.UserID == uuid.Nil || a.Minutes < 10 {
				continue
			}
			if err := svc.RecordRoomAttendance(ctx, tx, a.UserID, at); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	return nil
}
