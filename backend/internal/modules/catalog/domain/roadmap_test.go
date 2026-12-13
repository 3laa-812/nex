package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func validTopic(id uuid.UUID) Topic {
	minutes := 60
	return Topic{
		ID:          id,
		Position:    1,
		Title:       LocalizedText{AR: "المواضيع", EN: "Topics"},
		Description: LocalizedText{EN: "Learn topics."},
		Outcome:     LocalizedText{EN: "Explain topics."},
		EstMinutes:  &minutes,
		SkillIDs:    []uuid.UUID{uuid.New()},
		Resources: []Resource{{
			Title: LocalizedText{EN: "Docs"},
			URL:   "https://example.com/docs",
		}},
	}
}

func validRoadmap(stageID, topicID uuid.UUID) Roadmap {
	reviewer := uuid.New()
	at := time.Date(2026, time.December, 1, 10, 0, 0, 0, time.UTC)
	return Roadmap{
		ID:         uuid.New(),
		TrackID:    uuid.New(),
		Slug:       "backend-basics",
		Title:      LocalizedText{AR: "أساسيات", EN: "Basics"},
		Summary:    LocalizedText{EN: "Start here."},
		Status:     RoadmapReview,
		Version:    3,
		ReviewedBy: &reviewer,
		ReviewedAt: &at,
		Stages: []Stage{{
			ID:       stageID,
			Position: 1,
			Title:    LocalizedText{EN: "Foundations"},
			Topics:   []Topic{validTopic(topicID)},
		}},
	}
}

func TestSubmitTransition(t *testing.T) {
	reviewer := uuid.New()
	now := time.Date(2026, time.December, 10, 9, 0, 0, 0, time.UTC)
	draft := validRoadmap(uuid.New(), uuid.New())
	draft.Status = RoadmapDraft
	draft.ReviewedBy = nil
	draft.ReviewedAt = nil

	got, err := draft.Submit(reviewer, now)
	if err != nil {
		t.Fatalf("submit draft: %v", err)
	}
	if got.Status != RoadmapReview {
		t.Errorf("status = %q, want review", got.Status)
	}
	if got.ReviewedBy == nil || *got.ReviewedBy != reviewer {
		t.Errorf("reviewer not recorded")
	}
	if got.Version != draft.Version+1 {
		t.Errorf("version = %d, want %d", got.Version, draft.Version+1)
	}

	if _, err := got.Submit(reviewer, now); !errors.Is(err, ErrInvalidState) {
		t.Errorf("second submit err = %v, want ErrInvalidState", err)
	}
	if _, err := draft.Submit(uuid.Nil, now); !errors.Is(err, ErrReviewerRequired) {
		t.Errorf("submit without reviewer err = %v, want ErrReviewerRequired", err)
	}
}

func TestPublishChecks(t *testing.T) {
	stageID, topicID := uuid.New(), uuid.New()

	cases := []struct {
		name   string
		mutate func(*Roadmap)
		want   []string
	}{
		{
			name:   "ready",
			mutate: func(*Roadmap) {},
			want:   nil,
		},
		{
			name:   "no review",
			mutate: func(r *Roadmap) { r.ReviewedBy = nil },
			want:   []string{"review_missing"},
		},
		{
			name:   "no stages",
			mutate: func(r *Roadmap) { r.Stages = nil },
			want:   []string{"stage_without_topics"},
		},
		{
			name: "stage without topics",
			mutate: func(r *Roadmap) {
				r.Stages[0].Topics = nil
			},
			want: []string{"stage_without_topics"},
		},
		{
			name: "topic without title",
			mutate: func(r *Roadmap) {
				r.Stages[0].Topics[0].Title = LocalizedText{}
			},
			want: []string{"topic_title_missing"},
		},
		{
			name: "topic without outcome",
			mutate: func(r *Roadmap) {
				r.Stages[0].Topics[0].Outcome = LocalizedText{}
			},
			want: []string{"topic_outcome_missing"},
		},
		{
			name: "topic without estimate",
			mutate: func(r *Roadmap) {
				r.Stages[0].Topics[0].EstMinutes = nil
			},
			want: []string{"topic_estimate_missing"},
		},
		{
			name: "topic with zero estimate",
			mutate: func(r *Roadmap) {
				zero := 0
				r.Stages[0].Topics[0].EstMinutes = &zero
			},
			want: []string{"topic_estimate_missing"},
		},
		{
			name: "topic without skill",
			mutate: func(r *Roadmap) {
				r.Stages[0].Topics[0].SkillIDs = nil
			},
			want: []string{"topic_skill_missing"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := validRoadmap(stageID, topicID)
			tc.mutate(&r)
			got := r.PublishChecks().Codes()
			if len(got) != len(tc.want) {
				t.Fatalf("codes = %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("codes = %v, want %v", got, tc.want)
				}
			}
		})
	}
}

func TestPublishTransition(t *testing.T) {
	now := time.Date(2026, time.December, 10, 9, 30, 0, 0, time.UTC)
	r := validRoadmap(uuid.New(), uuid.New())

	got, err := r.Publish(now)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if got.Status != RoadmapPublished {
		t.Errorf("status = %q, want published", got.Status)
	}
	if got.CurrentVersion != r.CurrentVersion+1 {
		t.Errorf("current version = %d, want %d", got.CurrentVersion, r.CurrentVersion+1)
	}
	if got.ReviewExpiresAt == nil || !got.ReviewExpiresAt.Equal(ReviewExpiry(now)) {
		t.Errorf("review expiry = %v, want %v", got.ReviewExpiresAt, ReviewExpiry(now))
	}
	if len(got.Snapshot().Stages) != 1 {
		t.Errorf("snapshot lost the stages")
	}

	if _, err := r.Submit(uuid.New(), now); !errors.Is(err, ErrInvalidState) {
		t.Errorf("submit from review err = %v, want ErrInvalidState", err)
	}

	blocked := validRoadmap(uuid.New(), uuid.New())
	blocked.ReviewedBy = nil
	if _, err := blocked.Publish(now); err == nil {
		t.Fatal("publish without review succeeded")
	} else {
		var pe *PublishBlockedError
		if !errors.As(err, &pe) {
			t.Fatalf("err = %v, want PublishBlockedError", err)
		}
		if len(pe.Checks) != 1 || pe.Checks[0].Code != "review_missing" {
			t.Errorf("checks = %v", pe.Checks.Codes())
		}
	}
}

func TestValidSlug(t *testing.T) {
	ok := []string{"a", "backend", "backend-basics", "data-ai-1"}
	bad := []string{"", "-a", "a-", "a--b", "Backend", "a_b", "a b", string(make([]byte, 81))}
	for _, s := range ok {
		if !ValidSlug(s) {
			t.Errorf("ValidSlug(%q) = false, want true", s)
		}
	}
	for _, s := range bad {
		if ValidSlug(s) {
			t.Errorf("ValidSlug(%q) = true, want false", s)
		}
	}
}
