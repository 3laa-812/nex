//go:build integration

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"

	learningapp "github.com/3laa-812/nex/backend/internal/modules/learning/app"
	"github.com/3laa-812/nex/backend/internal/modules/learning/domain"
	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestLearningRoadmapsNotesAndStreak(t *testing.T) {
	pool := testkit.NewPostgres(t)
	runner := db.NewRunner(pool)
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	store := New().Progress
	svc := learningapp.New(learningapp.Deps{
		Tx: runner, Store: store, Clock: clock.Fixed{T: now},
	})
	ctx := context.Background()
	userID := uuid.New()
	roadmapID := uuid.New()
	topicID := uuid.New()

	rm1, err := svc.StartRoadmap(ctx, userID, roadmapID, nil)
	if err != nil {
		t.Fatalf("StartRoadmap: %v", err)
	}
	rm2, err := svc.StartRoadmap(ctx, userID, roadmapID, nil)
	if err != nil {
		t.Fatalf("StartRoadmap idempotent: %v", err)
	}
	if rm1.ID != rm2.ID || rm2.Status != "active" || rm2.RoadmapVersion != 1 {
		t.Fatalf("started roadmaps differ: %+v vs %+v", rm1, rm2)
	}
	list, err := svc.ListStudentRoadmaps(ctx, userID)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListStudentRoadmaps len=%d err=%v", len(list), err)
	}

	// Topic progress uses the documented statuses and optimistic concurrency.
	tp, err := svc.UpdateTopicProgress(ctx, userID, roadmapID, topicID, domain.TopicInProgress, "", 0)
	if err != nil || tp.Status != "doing" || tp.Version != 1 {
		t.Fatalf("update doing = %+v err=%v", tp, err)
	}
	tp, err = svc.UpdateTopicProgress(ctx, userID, roadmapID, topicID, domain.TopicDone, "", 1)
	if err != nil || tp.Status != "done" || tp.Version != 2 {
		t.Fatalf("update done = %+v err=%v", tp, err)
	}
	if _, err := svc.UpdateTopicProgress(ctx, userID, roadmapID, topicID, domain.TopicDone, "", 1); err == nil {
		t.Fatal("stale version must conflict")
	}
	detail, progress, err := svc.GetStudentRoadmap(ctx, userID, roadmapID)
	if err != nil || detail.RoadmapID != roadmapID || len(progress) != 1 || progress[0].Status != "done" {
		t.Fatalf("detail = %+v progress=%+v err=%v", detail, progress, err)
	}

	// Append-only notes are idempotent by clientId.
	clientID := uuid.New()
	note1, err := svc.AppendTopicNote(ctx, userID, topicID, clientID, "first")
	if err != nil {
		t.Fatalf("AppendTopicNote: %v", err)
	}
	note2, err := svc.AppendTopicNote(ctx, userID, topicID, clientID, "changed")
	if err != nil || note2.ID != note1.ID || note2.Body != "first" {
		t.Fatalf("note replay = %+v err=%v", note2, err)
	}

	// Three consecutive active days ending today produce a 3-day streak.
	for _, d := range []time.Time{now.AddDate(0, 0, -2), now.AddDate(0, 0, -1), now} {
		if _, err := pool.Exec(ctx, `INSERT INTO learning.activity_days (user_id, day, count) VALUES ($1, $2, 1) ON CONFLICT (user_id, day) DO NOTHING`, userID, d); err != nil {
			t.Fatalf("insert activity: %v", err)
		}
	}
	streak, err := svc.GetStreak(ctx, userID)
	if err != nil || streak.Current != 3 || streak.Longest != 3 || streak.FreezesLeft != 2 {
		t.Fatalf("streak = %+v err=%v", streak, err)
	}
	n, err := svc.RecomputeStreaks(ctx)
	if err != nil || n < 1 {
		t.Fatalf("RecomputeStreaks n=%d err=%v", n, err)
	}
}
