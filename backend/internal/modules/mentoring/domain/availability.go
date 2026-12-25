// Package domain holds the mentoring entities and rules (05-domain-rules §9).
package domain

import (
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

// AvailabilityRule is one weekly window in a mentor's timezone.
type AvailabilityRule struct {
	ID          uuid.UUID
	MentorID    uuid.UUID
	Weekday     int    // 0 = Sunday ... 6 = Saturday
	StartTime   string // "HH:MM" or "HH:MM:SS" in the mentor's tz
	EndTime     string
	TZ          string
	SlotMinutes int
	Active      bool
}

// TimeOff is a blocked UTC range.
type TimeOff struct {
	ID       uuid.UUID
	MentorID uuid.UUID
	Start    time.Time
	End      time.Time
}

// BookingRange is a held/confirmed booking's UTC range.
type BookingRange struct {
	Start time.Time
	End   time.Time
}

// Slot is a bookable UTC time range.
type Slot struct {
	Start time.Time
	End   time.Time
}

// ErrInvalidAvailability is returned when a rule or input is malformed.
var ErrInvalidAvailability = errors.New("mentoring: invalid availability input")

// ValidateAvailability checks rules and time off before they are saved.
func ValidateAvailability(rules []AvailabilityRule, offs []TimeOff) error {
	for _, r := range rules {
		if r.Weekday < 0 || r.Weekday > 6 {
			return ErrInvalidAvailability
		}
		switch r.SlotMinutes {
		case 30, 45, 60:
		default:
			return ErrInvalidAvailability
		}
		if strings.TrimSpace(r.TZ) == "" {
			return ErrInvalidAvailability
		}
		if _, err := time.LoadLocation(r.TZ); err != nil {
			return ErrInvalidAvailability
		}
		sh, sm, ss, errStart := parseClock(r.StartTime)
		eh, em, es, errEnd := parseClock(r.EndTime)
		if errStart != nil || errEnd != nil {
			return ErrInvalidAvailability
		}
		if eh*3600+em*60+es <= sh*3600+sm*60+ss {
			return ErrInvalidAvailability
		}
	}
	for _, o := range offs {
		if !o.Start.Before(o.End) {
			return ErrInvalidAvailability
		}
	}
	return nil
}

// parseClock parses "HH:MM" or "HH:MM:SS" into hour, minute, second.
func parseClock(s string) (int, int, int, error) {
	for _, layout := range []string{"15:04:05", "15:04"} {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t.Hour(), t.Minute(), t.Second(), nil
		}
	}
	return 0, 0, 0, errors.New("bad clock " + s)
}

// Availability expands the mentor's weekly rules into free slots inside
// [from, to], subtracting time off and held/confirmed bookings, and dropping
// slots that start before now + MinNotice. All inputs/outputs are UTC.
//
// Rules carry their own timezone (rule.TZ); each day is expanded in that
// timezone so DST transitions are handled per day.
func Availability(rules []AvailabilityRule, offs []TimeOff, bookings []BookingRange, now, from, to time.Time) []Slot {
	now = now.UTC()
	from = from.UTC()
	to = to.UTC()

	seen := make(map[time.Time]struct{})
	var out []Slot

	for _, r := range rules {
		if !r.Active {
			continue
		}
		if r.SlotMinutes <= 0 {
			continue
		}
		loc, err := time.LoadLocation(r.TZ)
		if err != nil {
			loc = time.UTC
		}
		sh, sm, ss, err := parseClock(r.StartTime)
		if err != nil {
			continue
		}
		eh, em, es, err := parseClock(r.EndTime)
		if err != nil {
			continue
		}

		firstLocal := from.In(loc)
		curDate := time.Date(firstLocal.Year(), firstLocal.Month(), firstLocal.Day(), 0, 0, 0, 0, loc)
		lastLocal := to.In(loc)
		lastDate := time.Date(lastLocal.Year(), lastLocal.Month(), lastLocal.Day(), 0, 0, 0, 0, loc)
		for !curDate.After(lastDate) {
			if int(curDate.Weekday()) != r.Weekday%7 {
				curDate = curDate.AddDate(0, 0, 1)
				continue
			}
			startLocal := time.Date(curDate.Year(), curDate.Month(), curDate.Day(), sh, sm, ss, 0, loc)
			endLocal := time.Date(curDate.Year(), curDate.Month(), curDate.Day(), eh, em, es, 0, loc)
			if !endLocal.After(startLocal) {
				curDate = curDate.AddDate(0, 0, 1)
				continue
			}
			slotDur := time.Duration(r.SlotMinutes) * time.Minute
			cur := startLocal
			for !cur.Add(slotDur).After(endLocal) {
				slotStart := cur.UTC()
				slotEnd := cur.Add(slotDur).UTC()
				cur = cur.Add(slotDur)
				if slotStart.Before(from) {
					continue
				}
				if slotEnd.After(to) {
					continue
				}
				if slotStart.Before(now.Add(MinNotice)) {
					continue
				}
				if overlapsAny(slotStart, slotEnd, offsRanges(offs)) {
					continue
				}
				if overlapsAny(slotStart, slotEnd, bookingRanges(bookings)) {
					continue
				}
				if _, ok := seen[slotStart]; ok {
					continue
				}
				seen[slotStart] = struct{}{}
				out = append(out, Slot{Start: slotStart, End: slotEnd})
			}
			curDate = curDate.AddDate(0, 0, 1)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}

func offsRanges(offs []TimeOff) [][2]time.Time {
	out := make([][2]time.Time, 0, len(offs))
	for _, o := range offs {
		out = append(out, [2]time.Time{o.Start.UTC(), o.End.UTC()})
	}
	return out
}

func bookingRanges(bs []BookingRange) [][2]time.Time {
	out := make([][2]time.Time, 0, len(bs))
	for _, b := range bs {
		out = append(out, [2]time.Time{b.Start.UTC(), b.End.UTC()})
	}
	return out
}

func overlapsAny(s, e time.Time, ranges [][2]time.Time) bool {
	for _, r := range ranges {
		if s.Before(r[1]) && e.After(r[0]) {
			return true
		}
	}
	return false
}
