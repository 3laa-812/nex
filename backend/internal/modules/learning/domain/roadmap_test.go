package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 12, 0, 0, 0, time.UTC)
}

func TestComputeStreakWithFreezes(t *testing.T) {
	now := day(2026, 3, 10)
	cases := []struct {
		name     string
		now      time.Time
		days     []time.Time
		freezes  int
		resetAt  *time.Time
		current  int
		longest  int
		freeLeft int
	}{
		{
			name: "three consecutive ending today", now: now,
			days:    []time.Time{day(2026, 3, 8), day(2026, 3, 9), day(2026, 3, 10)},
			freezes: 2, resetAt: ptrDay(day(2026, 3, 1)),
			current: 3, longest: 3, freeLeft: 2,
		},
		{
			name: "single missed day consumes a freeze", now: now,
			days:    []time.Time{day(2026, 3, 6), day(2026, 3, 7), day(2026, 3, 9), day(2026, 3, 10)},
			freezes: 2, resetAt: ptrDay(day(2026, 3, 1)),
			current: 4, longest: 2, freeLeft: 1,
		},
		{
			name: "two missed days break the streak", now: now,
			days:    []time.Time{day(2026, 3, 5), day(2026, 3, 6), day(2026, 3, 9), day(2026, 3, 10)},
			freezes: 2, resetAt: ptrDay(day(2026, 3, 1)),
			current: 2, longest: 2, freeLeft: 2,
		},
		{
			name: "no freeze left breaks at the gap", now: now,
			days:    []time.Time{day(2026, 3, 6), day(2026, 3, 7), day(2026, 3, 9), day(2026, 3, 10)},
			freezes: 0, resetAt: ptrDay(day(2026, 3, 1)),
			current: 2, longest: 2, freeLeft: 0,
		},
		{
			name: "ends yesterday counts", now: now,
			days:    []time.Time{day(2026, 3, 8), day(2026, 3, 9)},
			freezes: 2, resetAt: ptrDay(day(2026, 3, 1)),
			current: 2, longest: 2, freeLeft: 2,
		},
		{
			name: "monthly refill", now: now,
			days:    []time.Time{day(2026, 3, 9), day(2026, 3, 10)},
			freezes: 0, resetAt: ptrDay(day(2026, 2, 1)),
			current: 2, longest: 2, freeLeft: 2,
		},
		{
			name: "both today and yesterday missed is zero", now: now,
			days:    []time.Time{day(2026, 3, 7), day(2026, 3, 8)},
			freezes: 2, resetAt: ptrDay(day(2026, 3, 1)),
			current: 0, longest: 2, freeLeft: 2,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ComputeStreak(tc.days, tc.now, tc.freezes, tc.resetAt)
			if got.Current != tc.current || got.Longest != tc.longest || got.FreezesLeft != tc.freeLeft {
				t.Fatalf("streak = %+v, want current=%d longest=%d freezes=%d", got, tc.current, tc.longest, tc.freeLeft)
			}
		})
	}
}

func ptrDay(t time.Time) *time.Time { return &t }

func TestComputeStreakEmpty(t *testing.T) {
	got := ComputeStreak(nil, day(2026, 3, 10), 1, nil)
	if got.Current != 0 || got.Longest != 0 || got.FreezesLeft != 2 {
		t.Fatalf("empty streak = %+v", got)
	}
	_ = uuid.Nil
}
