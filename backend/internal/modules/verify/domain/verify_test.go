package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestWeekStart(t *testing.T) {
	cases := []struct {
		name string
		in   time.Time
		want string
	}{
		{"monday", time.Date(2026, 12, 14, 9, 30, 0, 0, time.UTC), "2026-12-14"},
		{"sunday", time.Date(2026, 12, 20, 23, 59, 0, 0, time.UTC), "2026-12-14"},
		{"wednesday", time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC), "2026-12-14"},
		{"timezone shifts to utc", time.Date(2026, 12, 15, 1, 0, 0, 0, time.FixedZone("x", 2*3600)), "2026-12-14"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := WeekStart(tc.in)
			if got.Format("2006-01-02") != tc.want {
				t.Fatalf("WeekStart = %s, want %s", got.Format("2006-01-02"), tc.want)
			}
			if got.Weekday() != time.Monday {
				t.Fatalf("weekday = %s, want Monday", got.Weekday())
			}
		})
	}
}

func TestDueAt(t *testing.T) {
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	if got := DueAt(now); !got.Equal(now.Add(5 * 24 * time.Hour)) {
		t.Fatalf("DueAt = %v, want +5 days", got)
	}
}

func TestValidateSettings(t *testing.T) {
	cases := []struct {
		cap     int
		wantErr bool
	}{
		{-1, true},
		{0, false},
		{5, false},
		{50, false},
		{51, true},
	}
	for _, tc := range cases {
		err := ValidateSettings(tc.cap)
		if (err != nil) != tc.wantErr {
			t.Fatalf("ValidateSettings(%d) err = %v, wantErr %v", tc.cap, err, tc.wantErr)
		}
	}
}

func TestDeduplicateIDs(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	got := DeduplicateIDs([]uuid.UUID{a, uuid.Nil, b, a})
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatalf("DeduplicateIDs = %v", got)
	}
}

func TestOrderCandidates(t *testing.T) {
	a, b, c, d, e := uuid.New(), uuid.New(), uuid.New(), uuid.New(), uuid.New()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cands := []Candidate{
		{UserID: a, MaxReviews: 2, Assigned: 2, LastAssignedAt: base},                    // full
		{UserID: b, MaxReviews: 2, Assigned: 1, LastAssignedAt: base.Add(time.Hour)},     // 1/2
		{UserID: c, MaxReviews: 4, Assigned: 2, LastAssignedAt: base.Add(2 * time.Hour)}, // 2/4 tie with b, later
		{UserID: d, MaxReviews: 5, Assigned: 0, LastAssignedAt: base.Add(3 * time.Hour)}, // 0/5 first
		{UserID: e, MaxReviews: 0, Assigned: 0, LastAssignedAt: base},                    // no capacity
	}
	excluded := map[uuid.UUID]struct{}{}
	got := OrderCandidates(cands, excluded)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3: %+v", len(got), got)
	}
	if got[0].UserID != d {
		t.Fatalf("first = %s, want d (0/5)", got[0].UserID)
	}
	if got[1].UserID != b || got[2].UserID != c {
		t.Fatalf("tie order = %s, %s; want b then c (earlier last assignment)", got[1].UserID, got[2].UserID)
	}

	got = OrderCandidates(cands, map[uuid.UUID]struct{}{d: {}})
	if len(got) != 2 || got[0].UserID != b {
		t.Fatalf("exclude d: %+v", got)
	}
}
