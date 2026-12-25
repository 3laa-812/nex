package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// DeferError tells the River worker to snooze the delivery job until Until.
type DeferError struct{ Until time.Time }

func (e *DeferError) Error() string {
	return "notify: deliveries deferred until " + e.Until.Format(time.RFC3339)
}

// DeliverNotification runs the best-effort delivery channels of one
// notification. The inbox row is already committed; failures only mark the
// delivery row and never lose the notification.
func (s *Service) DeliverNotification(ctx context.Context, notificationID uuid.UUID) error {
	var n domain.Notification
	var deliveries []domain.Delivery
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		n, err = s.store.GetNotification(ctx, tx, notificationID)
		if err != nil {
			return err
		}
		deliveries, err = s.store.ListDeliveries(ctx, tx, notificationID)
		return err
	})
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	now := s.now().UTC()
	hasPending, _ := s.online(ctx, n.UserID)
	var earliestDefer time.Time
	var devicePrune []uuid.UUID
	type update struct {
		id     uuid.UUID
		state  string
		errMsg string
		sent   bool
	}
	var updates []update

	for _, d := range deliveries {
		if d.State != "pending" {
			continue
		}
		if d.ScheduledAt.After(now) {
			if earliestDefer.IsZero() || d.ScheduledAt.Before(earliestDefer) {
				earliestDefer = d.ScheduledAt
			}
			continue
		}
		switch d.Channel {
		case domain.DeliveryWS:
			if s.publisher == nil {
				updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "ws unavailable"})
				continue
			}
			if err := s.publisher.PublishNotification(ctx, n); err != nil {
				updates = append(updates, update{id: d.ID, state: "failed", errMsg: safeErr(err)})
			} else {
				updates = append(updates, update{id: d.ID, state: "sent", sent: true})
			}
		case domain.DeliveryPush:
			if hasPending {
				// A socket is active: the inbox frame is enough; skip the buzz.
				updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "socket active"})
				continue
			}
			if s.push == nil {
				updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "push not configured"})
				continue
			}
			var devices []domain.Device
			err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
				var err error
				devices, err = s.store.ListDevices(ctx, tx, n.UserID)
				return err
			})
			if err != nil {
				updates = append(updates, update{id: d.ID, state: "failed", errMsg: safeErr(err)})
				continue
			}
			if len(devices) == 0 {
				updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "no devices"})
				continue
			}
			payload, _ := json.Marshal(map[string]string{"id": n.ID.String()})
			sentAny, failedAny := false, false
			lastErr := ""
			for _, dev := range devices {
				gone, err := s.push.Send(ctx, dev, payload)
				if gone {
					devicePrune = append(devicePrune, dev.ID)
					continue
				}
				if err != nil {
					failedAny = true
					lastErr = safeErr(err)
					continue
				}
				sentAny = true
			}
			switch {
			case sentAny:
				updates = append(updates, update{id: d.ID, state: "sent", sent: true})
			case failedAny:
				updates = append(updates, update{id: d.ID, state: "failed", errMsg: lastErr})
			default:
				updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "all endpoints gone"})
			}
		case domain.DeliveryEmail:
			if s.email == nil || s.directory == nil {
				updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "email not configured"})
				continue
			}
			to, err := s.directory.Email(ctx, n.UserID)
			if err != nil || to == "" {
				updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "no email"})
				continue
			}
			subject, body := notificationEmail(n, s.cfg.AppURL)
			if err := s.email.SendNotification(ctx, to, subject, body); err != nil {
				updates = append(updates, update{id: d.ID, state: "failed", errMsg: safeErr(err)})
			} else {
				updates = append(updates, update{id: d.ID, state: "sent", sent: true})
			}
		default:
			updates = append(updates, update{id: d.ID, state: "skipped", errMsg: "unknown channel"})
		}
	}

	if len(updates) > 0 || len(devicePrune) > 0 {
		if err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
			for _, u := range updates {
				var sentAt *time.Time
				var errMsg *string
				if u.errMsg != "" {
					e := u.errMsg
					errMsg = &e
				}
				if u.sent {
					t := s.now().UTC()
					sentAt = &t
				}
				if err := s.store.UpdateDeliveryState(ctx, tx, u.id, u.state, errMsg, sentAt); err != nil {
					return err
				}
			}
			for _, id := range devicePrune {
				if _, err := s.store.DeleteDevice(ctx, tx, n.UserID, id); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return err
		}
	}
	if !earliestDefer.IsZero() {
		return &DeferError{Until: earliestDefer}
	}
	return nil
}

func notificationEmail(n domain.Notification, appURL string) (string, string) {
	switch n.Type {
	case domain.TypeBookingConfirmed:
		var payload struct {
			MeetingURL string `json:"meetingUrl"`
		}
		_ = json.Unmarshal(n.Payload, &payload)
		if link := strings.TrimSpace(payload.MeetingURL); link != "" {
			body := fmt.Sprintf("Your mentoring booking is confirmed.\n\nJoin: %s\n\nView: %s/bookings\nUnsubscribe: %s/settings/notifications\n",
				link, appURL, appURL)
			return "Nex: booking confirmed", body
		}
	case domain.TypeBookingCancelled:
		body := fmt.Sprintf("Your mentoring booking was cancelled.\n\nView: %s/bookings\nUnsubscribe: %s/settings/notifications\n",
			appURL, appURL)
		return "Nex: booking cancelled", body
	}
	subject := "Nex notification: " + n.Type
	body := fmt.Sprintf("You have a new notification (%s).\n\nView: %s/notifications\nUnsubscribe: %s/settings/notifications\n",
		n.Type, appURL, appURL)
	return subject, body
}

func (s *Service) online(ctx context.Context, userID uuid.UUID) (bool, error) {
	if s.socket == nil {
		return false, nil
	}
	ok, err := s.socket.IsOnline(ctx, userID)
	if err != nil {
		s.log.WarnContext(ctx, "notify: socket presence check failed", "err", err)
		return false, err
	}
	return ok, nil
}

func safeErr(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if len(msg) > 500 {
		msg = msg[:500]
	}
	return msg
}
