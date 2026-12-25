package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// The table below mirrors the example evidence table in 05-domain-rules §8.
// now is fixed so the decay factors are deterministic.

var confNow = time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)

func ptr3() *uuid.UUID { u := uuid.New(); return &u }

func monthsAgo(m int) time.Time {
	return confNow.AddDate(0, -m, 0)
}

func TestComputeConfidenceDocExamples(t *testing.T) {
	recent := monthsAgo(1)
	old18 := monthsAgo(18)
	mentorA, mentorB := uuid.New(), uuid.New()

	item := func(kind Kind, reviewer *uuid.UUID, at time.Time, level Level) Item {
		return Item{
			ID: uuid.New(), StudentID: uuid.New(), SkillID: uuid.New(),
			Kind: kind, ReviewerID: reviewer, Level: level, OccurredAt: at,
		}
	}

	tests := []struct {
		name   string
		items  []Item
		points float64
		revs   int
		band   Confidence
	}{
		{
			"One mentor review, recent",
			[]Item{item(KindMentorReview, &mentorA, recent, 2)},
			3, 1, ConfidenceMedium,
		},
		{
			"Two mentor reviews, different mentors, recent",
			[]Item{item(KindMentorReview, &mentorA, recent, 2), item(KindMentorReview, &mentorB, recent, 3)},
			6, 2, ConfidenceHigh,
		},
		{
			"Two mentor reviews, same mentor",
			[]Item{item(KindMentorReview, &mentorA, recent, 2), item(KindMentorReview, &mentorA, recent, 3)},
			6, 1, ConfidenceMedium,
		},
		{
			// The doc table shows "0 (decayed)": the reviewer counts for the
			// confidence verdict. This item sits exactly on the 0.5 boundary,
			// so it does count toward distinct reviewers, but with only one
			// reviewer the verdict is still low.
			"One mentor review 18 months old",
			[]Item{item(KindMentorReview, &mentorA, old18, 2)},
			1.5, 1, ConfidenceLow,
		},
		{
			"Three peer reviews",
			[]Item{
				item(KindPeerReview, &mentorA, recent, 1),
				item(KindPeerReview, &mentorB, recent, 2),
				item(KindPeerReview, ptr3(), recent, 1),
			},
			3, 3, ConfidenceLow, // peer-only cap
		},
		{
			"Live defense plus mentor review",
			[]Item{item(KindLiveDefense, &mentorA, recent, 3), item(KindMentorReview, &mentorB, recent, 3)},
			7, 2, ConfidenceHigh,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ComputeConfidence(tt.items, confNow)
			require.InDelta(t, tt.points, got.Reasons["points"], 0.01)
			require.Equal(t, tt.revs, got.Reasons["distinctReviewers"])
			require.Equal(t, tt.band, got.Confidence)
		})
	}
}

func TestComputeConfidenceSupersededExcluded(t *testing.T) {
	mentor := uuid.New()
	first := Item{
		ID: uuid.New(), Kind: KindMentorReview, ReviewerID: &mentor,
		Level: 2, OccurredAt: monthsAgo(1),
	}
	second := Item{
		ID: uuid.New(), Kind: KindMentorReview, ReviewerID: &mentor,
		Level: 4, OccurredAt: monthsAgo(1), SupersedesID: &first.ID,
	}
	got := ComputeConfidence([]Item{first, second}, confNow)
	require.Equal(t, 3.0, got.Reasons["points"])
	require.Equal(t, 1, got.Reasons["evidenceCount"])
	require.Equal(t, Level(4), got.Level)
}

func TestComputeConfidenceAllDecayedFallsOneLevel(t *testing.T) {
	mentor := uuid.New()
	// 30 months old: decay 0.25, below the reviewer floor.
	old := Item{
		ID: uuid.New(), Kind: KindLiveDefense, ReviewerID: &mentor,
		Level: 3, OccurredAt: monthsAgo(30),
	}
	got := ComputeConfidence([]Item{old}, confNow)
	require.Equal(t, Level(2), got.Level, "max level minus one, minimum 1")
	require.Equal(t, 0, got.Reasons["distinctReviewers"])
	require.Equal(t, ConfidenceLow, got.Confidence)
}

func TestComputeConfidenceConflictingAndMultipleSources(t *testing.T) {
	mentorA, mentorB := uuid.New(), uuid.New()
	recent := monthsAgo(1)
	items := []Item{
		{ID: uuid.New(), Kind: KindMentorReview, ReviewerID: &mentorA, Level: 2, OccurredAt: recent},
		{ID: uuid.New(), Kind: KindPeerReview, ReviewerID: &mentorB, Level: 4, OccurredAt: recent},
		{ID: uuid.New(), Kind: KindPracticalTask, Level: 3, OccurredAt: recent},
	}
	got := ComputeConfidence(items, confNow)
	require.Equal(t, ConfidenceHigh, got.Confidence)
	require.Equal(t, 6.0, got.Reasons["points"])
	require.Equal(t, 2, got.Reasons["distinctReviewers"])
	require.False(t, got.Reasons["peerOnly"].(bool))

	// A superseding correction replaces the old item entirely.
	old := items[0]
	replacement := Item{
		ID: uuid.New(), Kind: KindMentorReview, ReviewerID: &mentorA,
		Level: 4, OccurredAt: recent, SupersedesID: &old.ID,
	}
	got = ComputeConfidence(append(items, replacement), confNow)
	require.Equal(t, 3, got.Reasons["evidenceCount"])
	require.Equal(t, 6.0, got.Reasons["points"])
	require.Equal(t, Level(4), got.Level)
}

func TestComputeConfidenceExpiredEvidenceFallsOneLevel(t *testing.T) {
	mentor := uuid.New()
	old := Item{
		ID: uuid.New(), Kind: KindLiveDefense, ReviewerID: &mentor,
		Level: 3, OccurredAt: monthsAgo(30),
	}
	got := ComputeConfidence([]Item{old}, confNow)
	require.Equal(t, Level(2), got.Level)
	require.Equal(t, ConfidenceLow, got.Confidence)
	require.Equal(t, 0, got.Reasons["distinctReviewers"])
}

func TestDecayBands(t *testing.T) {
	require.Equal(t, 1.0, Decay(11*30*24*time.Hour))
	require.Equal(t, 0.5, Decay(18*30*24*time.Hour))
	require.Equal(t, 0.25, Decay(30*30*24*time.Hour))
}
