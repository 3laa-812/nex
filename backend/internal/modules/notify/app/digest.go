package app

import (
	"fmt"
	"strings"
	"time"
)

// TypeWeeklyDigest is the notification/preference key for Weekly Digest (D-09).
const TypeWeeklyDigest = "digest.weekly"

// DigestSummary holds recipient-safe activity metrics for one reporting week.
// Only data the recipient already owns or may access belongs here (D-09).
type DigestSummary struct {
	CompletedTopics   int
	VerifiedEvidence  int
	CompletedSessions int
	OpenActionItems   int
}

// DigestDedupeKey returns the stable ISO year-week key used to prevent
// duplicate weekly digest delivery for the same user and week (D-09).
func DigestDedupeKey(userID string, now time.Time) string {
	year, week := now.UTC().ISOWeek()
	return fmt.Sprintf("weekly_digest:%s:%04d-W%02d", userID, year, week)
}

// FormatWeeklyDigestEmail builds bilingual (Arabic default, English) email
// content for the Weekly Digest delivered through Brevo HTTPS (D-09, D-15).
func FormatWeeklyDigestEmail(locale string, s DigestSummary, appURL string) (subject, body string) {
	base := strings.TrimRight(appURL, "/")
	prefsURL := base + "/settings/notifications?unsubscribe=digest.weekly"
	if locale == "en" {
		subject = "Your weekly NEX progress summary"
		body = fmt.Sprintf(
			"Here is your activity summary for this week:\n\n"+
				"- Completed roadmap topics: %d\n"+
				"- Verified evidence items: %d\n"+
				"- Completed mentoring sessions: %d\n"+
				"- Open action items: %d\n\n"+
				"Open NEX: %s\n"+
				"Manage preferences or unsubscribe: %s\n",
			s.CompletedTopics, s.VerifiedEvidence, s.CompletedSessions, s.OpenActionItems,
			base, prefsURL,
		)
		return subject, body
	}
	subject = "ملخص تقدمك الأسبوعي على نيكس"
	body = fmt.Sprintf(
		"إليك ملخص نشاطك هذا الأسبوع:\n\n"+
			"- موضوعات خارطة الطريق المكتملة: %d\n"+
			"- الأدلة الموثقة: %d\n"+
			"- جلسات الإرشاد المكتملة: %d\n"+
			"- المهام المفتوحة: %d\n\n"+
			"افتح نيكس: %s\n"+
			"إدارة التفضيلات أو إلغاء الاشتراك: %s\n",
		s.CompletedTopics, s.VerifiedEvidence, s.CompletedSessions, s.OpenActionItems,
		base, prefsURL,
	)
	return subject, body
}
