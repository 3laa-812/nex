package domain

import (
	"testing"
	"time"
)

func TestAvailabilityBasic(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	from := now
	to := now.Add(7 * 24 * time.Hour)
	rules := []AvailabilityRule{{
		Weekday:     int(now.Weekday()),
		StartTime:   "09:00",
		EndTime:     "11:00",
		TZ:          "UTC",
		SlotMinutes: 30,
		Active:      true,
	}}
	slots := Availability(rules, nil, nil, now, from, to)
	// 09:00-09:30, 09:30-10:00, 10:00-10:30, 10:30-11:00 = 4 per day, but min notice 2h means first day slots before 02:00+2h? now+2h = 02:00 next day? Actually now 00:00 +2h = 02:00 same day, so 09:00 ok.
	if len(slots) == 0 {
		t.Fatal("expected slots")
	}
	// check first slot
	if slots[0].Start.Hour() != 9 {
		t.Fatalf("first slot hour = %d", slots[0].Start.Hour())
	}
}

func TestAvailabilityMinNoticeAndBookingOverlap(t *testing.T) {
	now := time.Date(2027, 3, 1, 8, 0, 0, 0, time.UTC)
	from := now
	to := now.Add(24 * time.Hour)
	rules := []AvailabilityRule{{
		Weekday:     int(now.Weekday()),
		StartTime:   "09:00",
		EndTime:     "12:00",
		TZ:          "UTC",
		SlotMinutes: 30,
		Active:      true,
	}}
	// booking 09:30-10:00 should remove that slot
	bookings := []BookingRange{{Start: now.Add(90 * time.Minute), End: now.Add(120 * time.Minute)}}
	// wait compute: now 08:00, slot 09:00 = +60min, 09:30=+90. booking 09:30-10:00.
	slots := Availability(rules, nil, bookings, now, from, to)
	for _, s := range slots {
		if s.Start.Equal(time.Date(2027, 3, 1, 9, 30, 0, 0, time.UTC)) {
			t.Fatal("booked slot should be removed")
		}
	}
	// min notice: now 08:00 +2h = 10:00, so 09:00 and 09:30 slots removed
	for _, s := range slots {
		if s.Start.Before(now.Add(MinNotice)) {
			t.Fatalf("slot before min notice: %v", s.Start)
		}
	}
}

func TestAvailabilityDST(t *testing.T) {
	// US Eastern DST transition March 2027: spring forward on March 8, 2027 at 2:00 AM EST -> EDT.
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	// A mentor rule 09:00-10:00 America/New_York every day.
	rule := AvailabilityRule{
		Weekday:     0, // will filter by actual days below; set per-day via loop not needed
		StartTime:   "09:00",
		EndTime:     "10:00",
		TZ:          "America/New_York",
		SlotMinutes: 60,
		Active:      true,
	}
	// Two Sundays: March 7 (EST) and March 14 (DST transition day, EDT after 2am).
	d1 := time.Date(2027, 3, 7, 0, 0, 0, 0, loc)  // Sunday EST
	d2 := time.Date(2027, 3, 14, 0, 0, 0, 0, loc) // Sunday, spring forward
	now := time.Date(2027, 2, 20, 0, 0, 0, 0, time.UTC)
	for _, d := range []time.Time{d1, d2} {
		r := rule
		r.Weekday = int(d.Weekday())
		from := d.UTC()
		to := d.Add(24 * time.Hour).UTC()
		slots := Availability([]AvailabilityRule{r}, nil, nil, now, from, to)
		if len(slots) != 1 {
			t.Fatalf("day %s: expected 1 slot, got %d", d.Format("2006-01-02"), len(slots))
		}
		// UTC offset should differ: EST -5, EDT -4
		off := slots[0].Start.UTC().Sub(slots[0].Start)
		// slots[0].Start is UTC; reconstruct offset by comparing to local 9am
		localNine := time.Date(d.Year(), d.Month(), d.Day(), 9, 0, 0, 0, loc)
		if !slots[0].Start.Equal(localNine.UTC()) {
			t.Fatalf("day %s: slot %v != 9am local %v", d.Format("2006-01-02"), slots[0].Start, localNine.UTC())
		}
		_ = off
	}
	// Verify the two slots have different UTC hours (DST effect).
	r1 := rule
	r1.Weekday = int(d1.Weekday())
	s1 := Availability([]AvailabilityRule{r1}, nil, nil, now, d1.UTC(), d1.Add(24*time.Hour).UTC())
	r2 := rule
	r2.Weekday = int(d2.Weekday())
	s2 := Availability([]AvailabilityRule{r2}, nil, nil, now, d2.UTC(), d2.Add(24*time.Hour).UTC())
	if s1[0].Start.Hour() == s2[0].Start.Hour() {
		t.Fatalf("DST should change UTC hour: %d vs %d", s1[0].Start.Hour(), s2[0].Start.Hour())
	}
}

func TestValidateAvailability(t *testing.T) {
	valid := []AvailabilityRule{{Weekday: 1, StartTime: "09:00", EndTime: "11:00", TZ: "Africa/Cairo", SlotMinutes: 45, Active: true}}
	if err := ValidateAvailability(valid, nil); err != nil {
		t.Fatalf("valid rules rejected: %v", err)
	}
	bad := []AvailabilityRule{
		{Weekday: 7, StartTime: "09:00", EndTime: "11:00", TZ: "UTC", SlotMinutes: 30},
		{Weekday: 1, StartTime: "09:00", EndTime: "11:00", TZ: "Not/AZone", SlotMinutes: 30},
		{Weekday: 1, StartTime: "11:00", EndTime: "09:00", TZ: "UTC", SlotMinutes: 30},
		{Weekday: 1, StartTime: "09:00", EndTime: "11:00", TZ: "UTC", SlotMinutes: 15},
		{Weekday: 1, StartTime: "bad", EndTime: "11:00", TZ: "UTC", SlotMinutes: 30},
	}
	for i, r := range bad {
		if err := ValidateAvailability([]AvailabilityRule{r}, nil); err == nil {
			t.Errorf("bad rule %d accepted", i)
		}
	}
	start := time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	if err := ValidateAvailability(nil, []TimeOff{{Start: start, End: start}}); err == nil {
		t.Fatal("empty time off accepted")
	}
}

func TestAvailabilityTimeOff(t *testing.T) {
	now := time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)
	from := now
	to := now.Add(24 * time.Hour)
	rules := []AvailabilityRule{{
		Weekday:     int(now.Weekday()),
		StartTime:   "09:00",
		EndTime:     "11:00",
		TZ:          "UTC",
		SlotMinutes: 30,
		Active:      true,
	}}
	offs := []TimeOff{{Start: time.Date(2027, 4, 1, 9, 30, 0, 0, time.UTC), End: time.Date(2027, 4, 1, 10, 0, 0, 0, time.UTC)}}
	slots := Availability(rules, offs, nil, now, from, to)
	for _, s := range slots {
		if !s.Start.Before(time.Date(2027, 4, 1, 9, 30, 0, 0, time.UTC)) && s.Start.Before(time.Date(2027, 4, 1, 10, 0, 0, 0, time.UTC)) {
			t.Fatalf("time-off slot not removed: %v", s.Start)
		}
	}
	// 4 slots total, 1 removed (09:30-10:00) => 3? Actually 09:00-09:30, 09:30-10:00 removed, 10:00-10:30, 10:30-11:00 => 3
	if len(slots) != 3 {
		t.Fatalf("expected 3 slots, got %d", len(slots))
	}
}
