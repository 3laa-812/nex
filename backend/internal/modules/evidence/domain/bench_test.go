package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func BenchmarkComputeConfidence(b *testing.B) {
	sizes := []int{1, 10, 100, 1000}
	mentorA, mentorB := uuid.New(), uuid.New()
	now := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	kinds := []Kind{KindLiveDefense, KindMentorReview, KindCompanyReview, KindPracticalTask, KindPeerReview}

	for _, n := range sizes {
		items := make([]Item, 0, n)
		for i := 0; i < n; i++ {
			reviewer := &mentorA
			if i%2 == 0 {
				reviewer = &mentorB
			}
			items = append(items, Item{
				ID:         uuid.New(),
				StudentID:  uuid.New(),
				SkillID:    uuid.New(),
				Kind:       kinds[i%len(kinds)],
				ReviewerID: reviewer,
				Level:      Level(1 + i%4),
				OccurredAt: now.AddDate(0, -(i % 30), 0),
			})
		}
		b.Run(sizeName(n), func(b *testing.B) {
			for b.Loop() {
				ComputeConfidence(items, now)
			}
		})
	}
}

func sizeName(n int) string {
	if n < 100 {
		return "small"
	}
	if n < 500 {
		return "medium"
	}
	return "large"
}
