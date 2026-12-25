package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
)

func TestNotificationEmailIncludesMeetingLink(t *testing.T) {
	payload, _ := json.Marshal(map[string]string{
		"bookingId":  "018f0000-0000-7000-8000-000000000001",
		"meetingUrl": "https://meet.jit.si/nex-room",
	})
	subject, body := notificationEmail(domain.Notification{
		Type:    domain.TypeBookingConfirmed,
		Payload: payload,
	}, "https://app.nex.test")
	if !strings.Contains(subject, "confirmed") {
		t.Fatalf("subject = %q", subject)
	}
	if !strings.Contains(body, "https://meet.jit.si/nex-room") {
		t.Fatalf("body does not include meeting link: %q", body)
	}
	if !strings.Contains(strings.ToLower(body), "unsubscribe") {
		t.Fatalf("body does not include unsubscribe path: %q", body)
	}
}

func TestNotificationEmailFallsBackForOtherTypes(t *testing.T) {
	subject, body := notificationEmail(domain.Notification{
		Type:    domain.TypeActionItemCreated,
		Payload: json.RawMessage(`{"actionItemId":"018f0000-0000-7000-8000-000000000001"}`),
	}, "https://app.nex.test")
	if subject != "Nex notification: action_item.created" {
		t.Fatalf("subject = %q", subject)
	}
	if !strings.Contains(body, "https://app.nex.test/notifications") {
		t.Fatalf("body = %q", body)
	}
}
