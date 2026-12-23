package domain

import (
	"sort"
	"time"

	"github.com/google/uuid"
)

// StudentRoadmap is a roadmap the student started.
type StudentRoadmap struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"userId"`
	RoadmapID      uuid.UUID  `json:"roadmapId"`
	RoadmapVersion int        `json:"roadmapVersion"`
	Status         string     `json:"status"`
	TargetDate     *time.Time `json:"targetDate,omitempty"`
	CreatedAt      time.Time  `json:"createdAt"`
}

// TopicNote is one append-only note on a topic. ClientID makes offline
// replays idempotent.
type TopicNote struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"userId"`
	TopicID   uuid.UUID `json:"topicId"`
	Body      string    `json:"body"`
	ClientID  uuid.UUID `json:"clientId"`
	CreatedAt time.Time `json:"createdAt"`
}

// Streak is the derived streak projection: consecutive active local days with
// automatic freezes for single missed days.
type Streak struct {
	Current     int        `json:"currentStreak"`
	Longest     int        `json:"longestStreak"`
	FreezesLeft int        `json:"freezesLeft"`
	LastDay     *time.Time `json:"lastDay,omitempty"`
	ResetAt     *time.Time `json:"-"`
}

// MaxStreakFreezes is the number of automatic freezes a student holds.
const MaxStreakFreezes = 2

// ComputeStreak derives the streak from active days (one per active day, any
// time of day). It is pure: timezone conversion is the caller's job, so local
// days can be supplied directly.
func ComputeStreak(activeDays []time.Time, now time.Time, storedFreezes int, resetAt *time.Time) Streak {
	today := dayStart(now)
	freezes := storedFreezes
	if resetAt == nil || !sameMonth(*resetAt, today) || freezes < 0 || freezes > MaxStreakFreezes {
		freezes = MaxStreakFreezes
	}
	active := map[int64]bool{}
	for _, d := range activeDays {
		if d.IsZero() {
			continue
		}
		day := dayStart(d)
		if day.After(today) {
			continue
		}
		active[day.Unix()] = true
	}
	if len(active) == 0 {
		return Streak{FreezesLeft: freezes}
	}
	days := make([]time.Time, 0, len(active))
	for unix := range active {
		days = append(days, time.Unix(unix, 0).UTC())
	}
	sort.Slice(days, func(i, j int) bool { return days[i].Before(days[j]) })
	longest, run := 0, 0
	var prev time.Time
	for _, d := range days {
		if !prev.IsZero() && d.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > longest {
			longest = run
		}
		prev = d
	}
	yesterday := today.AddDate(0, 0, -1)
	anchor := today
	if !active[today.Unix()] {
		if !active[yesterday.Unix()] {
			return Streak{Longest: longest, FreezesLeft: freezes, LastDay: &days[len(days)-1]}
		}
		anchor = yesterday
	}
	cur := 0
	used := 0
	for d := anchor; ; d = d.AddDate(0, 0, -1) {
		if active[d.Unix()] {
			cur++
			continue
		}
		// A single missed day between two active days consumes one freeze;
		// two consecutive missed days always break the streak.
		older := d.AddDate(0, 0, -1)
		if active[older.Unix()] && used < freezes {
			used++
			continue
		}
		break
	}
	last := days[len(days)-1]
	return Streak{
		Current:     cur,
		Longest:     longest,
		FreezesLeft: freezes - used,
		LastDay:     &last,
	}
}

// ResetDay returns the freezes reset day for now (first day of its month).
func ResetDay(now time.Time) time.Time {
	d := dayStart(now)
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func dayStart(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func sameMonth(a, b time.Time) bool {
	au, bu := a.UTC(), b.UTC()
	return au.Year() == bu.Year() && au.Month() == bu.Month()
}
