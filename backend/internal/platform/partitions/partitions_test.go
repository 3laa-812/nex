package partitions

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMonthOf(t *testing.T) {
	loc := time.FixedZone("UTC+2", 2*60*60)
	// 00:30 on 1 March in UTC+2 is still February in UTC.
	m := MonthOf(time.Date(2027, 3, 1, 0, 30, 0, 0, loc))
	require.Equal(t, Month{Year: 2027, Month: time.February}, m)
}

func TestMonthBounds(t *testing.T) {
	m := Month{Year: 2026, Month: time.December}
	require.Equal(t, time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), m.Start())
	require.Equal(t, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), m.End())
	require.Equal(t, Month{Year: 2027, Month: time.January}, m.Add(1))
	require.Equal(t, "outbox_2026_12", m.PartitionName("outbox"))
}

func TestParsePartition(t *testing.T) {
	month, ok := parsePartition("audit_log", "audit_log_2027_01")
	require.True(t, ok)
	require.Equal(t, Month{Year: 2027, Month: time.January}, month)

	for _, name := range []string{
		"audit_log_default",
		"audit_log_2027_1",
		"audit_log_2027_13",
		"outbox_2027_01",
		"audit_log_2027_01_extra",
		"audit_log_abcd_01",
	} {
		_, ok := parsePartition("audit_log", name)
		require.False(t, ok, name)
	}
}

func TestWeekBounds(t *testing.T) {
	// Sunday 2026-12-27 belongs to the week starting Monday 2026-12-21.
	w := WeekOf(time.Date(2026, 12, 27, 23, 0, 0, 0, time.UTC))
	require.Equal(t, time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC), w.Start)
	require.Equal(t, time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC), w.End())
	require.Equal(t, "messages_2026_12_21", w.PartitionName("messages"))
	require.Equal(t, "messages_2026_12_28", w.Add(1).PartitionName("messages"))
	require.True(t, RoomsMessage.Weekly)
}

func TestParseWeekPartition(t *testing.T) {
	w, ok := parseWeekPartition("messages", "messages_2027_01_04")
	require.True(t, ok)
	require.Equal(t, time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC), w.Start)

	for _, name := range []string{
		"messages_default",
		"messages_2027_01",
		"messages_2027_01_05", // Tuesday, not a week start
		"messages_2027_02_30",
		"messages_2027_13_06",
		"outbox_2027_01_04",
	} {
		_, ok := parseWeekPartition("messages", name)
		require.False(t, ok, name)
	}
}
