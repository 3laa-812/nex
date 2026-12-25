package app

import (
	"context"
	"time"
)

// Analytics is the admin analytics snapshot (§12.4).
type Analytics struct {
	GeneratedAt               time.Time
	ActiveStudents            int
	ActiveMentors             int
	PendingMentorApplications int
	MissionEnrollments        int
	MissionCompletions        int
	SubmissionsTotal          int
	SubmissionsVerified       int
	BookingsTotal             int
	BookingsCompleted         int
	BookingsCancelled         int
	VerificationPending       int
	ReviewsCompleted          int
	AvgReviewHours            float64
	OpenRooms                 int
	MessagesLast24H           int
	OpenReports               int
}

// AnalyticsPort is part of the admin module. The platform adapter composes the
// per-module metrics without admin importing another module's schema.
type AnalyticsPort interface {
	Analytics(ctx context.Context) (Analytics, error)
}

// Analytics returns the current admin metrics snapshot.
func (s *Service) Analytics(ctx context.Context) (Analytics, error) {
	if s.analytics == nil {
		return Analytics{GeneratedAt: s.clock.Now().UTC()}, nil
	}
	return s.analytics.Analytics(ctx)
}
