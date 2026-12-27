package app

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDigestDedupeKeyIsStablePerWeek(t *testing.T) {
	mon := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	sun := time.Date(2026, 12, 27, 23, 59, 0, 0, time.UTC)
	nextMon := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)

	require.Equal(t, DigestDedupeKey("u1", mon), DigestDedupeKey("u1", sun))
	require.NotEqual(t, DigestDedupeKey("u1", sun), DigestDedupeKey("u1", nextMon))
	require.NotEqual(t, DigestDedupeKey("u1", mon), DigestDedupeKey("u2", mon))
}

func TestFormatWeeklyDigestEmailBilingual(t *testing.T) {
	sum := DigestSummary{CompletedTopics: 3, VerifiedEvidence: 1, CompletedSessions: 2, OpenActionItems: 4}

	arSubj, arBody := FormatWeeklyDigestEmail("ar", sum, "https://nex.app")
	require.Contains(t, arSubj, "الأسبوعي")
	require.Contains(t, arBody, "unsubscribe=digest.weekly")

	enSubj, enBody := FormatWeeklyDigestEmail("en", sum, "https://nex.app")
	require.Contains(t, enSubj, "weekly")
	require.Contains(t, enBody, "Completed roadmap topics: 3")
	require.Contains(t, enBody, "unsubscribe=digest.weekly")
}
