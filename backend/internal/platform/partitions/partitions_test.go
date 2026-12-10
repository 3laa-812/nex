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
