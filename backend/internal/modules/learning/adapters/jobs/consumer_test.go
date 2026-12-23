package jobs

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/events"
)

type fakeService struct {
	applied    []appliedCall
	rebuilt    []uuid.UUID
	recomputed []uuid.UUID
	users      map[uuid.UUID][]uuid.UUID
	attended   []uuid.UUID
}

type appliedCall struct {
	userID, skillID uuid.UUID
	level           int
	band            string
	at              time.Time
}

func (f *fakeService) ApplySkillConfidence(_ context.Context, _ db.Tx, userID, skillID uuid.UUID, level int, band string, at time.Time) error {
	f.applied = append(f.applied, appliedCall{userID: userID, skillID: skillID, level: level, band: band, at: at})
	return nil
}

func (f *fakeService) RebuildGapReports(_ context.Context, _ db.Tx, userID uuid.UUID) error {
	f.rebuilt = append(f.rebuilt, userID)
	return nil
}

func (f *fakeService) RecomputeSkillState(_ context.Context, _ db.Tx, userID uuid.UUID) error {
	f.recomputed = append(f.recomputed, userID)
	return nil
}

func (f *fakeService) RoadmapUsers(_ context.Context, _ db.Tx, roadmapID uuid.UUID) ([]uuid.UUID, error) {
	return f.users[roadmapID], nil
}

func (f *fakeService) RecordRoomAttendance(_ context.Context, _ db.Tx, userID uuid.UUID, _ time.Time) error {
	f.attended = append(f.attended, userID)
	return nil
}

func eventData(t *testing.T, v any) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return raw
}

func handlerFor(t *testing.T, reg *events.Registry, eventType, consumer string) events.Handler {
	t.Helper()
	for _, sub := range reg.Consumers(eventType) {
		if sub.Consumer == consumer {
			return sub.Handler
		}
	}
	t.Fatalf("no %s subscription for %s", consumer, eventType)
	return nil
}

func TestSubscribeSkillStateAppliesConfidence(t *testing.T) {
	reg := events.NewRegistry()
	svc := &fakeService{}
	require.NoError(t, Subscribe(reg, svc))

	student, skill := uuid.New(), uuid.New()
	at := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	h := handlerFor(t, reg, "skill_confidence.updated", ConsumerSkillState)
	err := h(context.Background(), nil, events.Event{
		Type:       "skill_confidence.updated",
		OccurredAt: at,
		Data: eventData(t, map[string]any{
			"studentId": student, "skillId": skill, "level": 3, "confidence": "high",
		}),
	})
	require.NoError(t, err)
	require.Len(t, svc.applied, 1)
	got := svc.applied[0]
	require.Equal(t, student, got.userID)
	require.Equal(t, skill, got.skillID)
	require.Equal(t, 3, got.level)
	require.Equal(t, "high", got.band)
	require.Equal(t, at, got.at)
}

func TestSubscribeSkillStateRejectsBadPayload(t *testing.T) {
	reg := events.NewRegistry()
	require.NoError(t, Subscribe(reg, &fakeService{}))
	h := handlerFor(t, reg, "skill_confidence.updated", ConsumerSkillState)
	require.Error(t, h(context.Background(), nil, events.Event{Data: []byte(`{}`)}))
	require.Error(t, h(context.Background(), nil, events.Event{Data: []byte(`not json`)}))
}

func TestSubscribeGapRebuildsOnEvidenceAdded(t *testing.T) {
	reg := events.NewRegistry()
	svc := &fakeService{}
	require.NoError(t, Subscribe(reg, svc))

	student := uuid.New()
	h := handlerFor(t, reg, "evidence.added", ConsumerGap)
	require.NoError(t, h(context.Background(), nil, events.Event{
		Type: "evidence.added",
		Data: eventData(t, map[string]any{"studentId": student, "skillId": uuid.New()}),
	}))
	require.Equal(t, []uuid.UUID{student}, svc.rebuilt)
}

func TestSubscribeGapRebuildsOnConfidenceUpdated(t *testing.T) {
	reg := events.NewRegistry()
	svc := &fakeService{}
	require.NoError(t, Subscribe(reg, svc))

	student := uuid.New()
	h := handlerFor(t, reg, "skill_confidence.updated", ConsumerGap)
	require.NoError(t, h(context.Background(), nil, events.Event{
		Type: "skill_confidence.updated",
		Data: eventData(t, map[string]any{"studentId": student, "skillId": uuid.New(), "level": 2, "confidence": "medium"}),
	}))
	require.Equal(t, []uuid.UUID{student}, svc.rebuilt)
}

func TestSubscribeGapRecomputesRoadmapUsers(t *testing.T) {
	reg := events.NewRegistry()
	roadmap := uuid.New()
	a, b := uuid.New(), uuid.New()
	svc := &fakeService{users: map[uuid.UUID][]uuid.UUID{roadmap: {a, b}}}
	require.NoError(t, Subscribe(reg, svc))

	h := handlerFor(t, reg, "roadmap.published", ConsumerGap)
	require.NoError(t, h(context.Background(), nil, events.Event{
		Type: "roadmap.published",
		Data: eventData(t, map[string]any{"roadmapId": roadmap}),
	}))
	require.Equal(t, []uuid.UUID{a, b}, svc.recomputed)
	require.Equal(t, []uuid.UUID{a, b}, svc.rebuilt)
}

func TestSubscribeRejectsRoadmapEventWithoutId(t *testing.T) {
	reg := events.NewRegistry()
	require.NoError(t, Subscribe(reg, &fakeService{}))
	h := handlerFor(t, reg, "roadmap.published", ConsumerGap)
	require.Error(t, h(context.Background(), nil, events.Event{Data: []byte(`{}`)}))
}

func TestSubscribeActivityRecordsRoomSessionAttendance(t *testing.T) {
	reg := events.NewRegistry()
	svc := &fakeService{}
	require.NoError(t, Subscribe(reg, svc))
	long, short := uuid.New(), uuid.New()
	h := handlerFor(t, reg, "room.session.ended", ConsumerActivity)
	require.NoError(t, h(context.Background(), nil, events.Event{
		Type:       "room.session.ended",
		OccurredAt: time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC),
		Data: eventData(t, map[string]any{
			"sessionId": uuid.New(),
			"roomId":    uuid.New(),
			"attendees": []map[string]any{
				{"userId": long, "minutes": 12},
				{"userId": short, "minutes": 4},
			},
		}),
	}))
	require.Equal(t, []uuid.UUID{long}, svc.attended)
	require.Error(t, h(context.Background(), nil, events.Event{Data: []byte(`not json`)}))
}
