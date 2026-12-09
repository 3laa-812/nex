package clock

import (
	"testing"
	"time"
)

func TestFixedNow(t *testing.T) {
	want := time.Date(2026, 12, 9, 15, 4, 5, 0, time.UTC)
	got := (Fixed{T: want}).Now()
	if !got.Equal(want) {
		t.Fatalf("Now() = %s, want %s", got, want)
	}
}

func TestSystemNowIsUTC(t *testing.T) {
	got := (System{}).Now()
	if got.Location() != time.UTC {
		t.Fatalf("Now() location = %s, want UTC", got.Location())
	}
}
