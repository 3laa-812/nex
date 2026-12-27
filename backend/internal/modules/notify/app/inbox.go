package app

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
	"github.com/3laa-812/nex/backend/internal/platform/httpx"
)

type eventData struct {
	BookingID    uuid.UUID   `json:"bookingId"`
	MentorID     uuid.UUID   `json:"mentorId"`
	StudentID    uuid.UUID   `json:"studentId"`
	StudentIDs   []uuid.UUID `json:"studentIds"`
	ActionItemID uuid.UUID   `json:"actionItemId"`
	AssignmentID uuid.UUID   `json:"assignmentId"`
	ReviewID     uuid.UUID   `json:"reviewId"`
	ReviewerID   uuid.UUID   `json:"reviewerId"`
	UserID       uuid.UUID   `json:"userId"`
}

type recipient struct {
	UserID    uuid.UUID
	DedupeKey string
}

// IngestEvent turns one produced outbox event into inbox rows for its
// recipients. It runs inside the consumer transaction: the inbox row, sync log
// entry and delivery jobs commit together with the processed marker.
func (s *Service) IngestEvent(ctx context.Context, tx db.Tx, eventType string, data json.RawMessage, at time.Time) error {
	if !domain.KnownType(eventType) {
		return nil
	}
	var ed eventData
	if len(data) > 0 {
		if err := json.Unmarshal(data, &ed); err != nil {
			return fmt.Errorf("notify: decode %s payload: %w", eventType, err)
		}
	}
	recipients, ok := recipientsFor(eventType, ed)
	if !ok {
		return fmt.Errorf("notify: %s has no recipient", eventType)
	}
	payload := data
	if len(payload) == 0 || !json.Valid(payload) || strings.TrimSpace(string(payload)) == "null" {
		payload = json.RawMessage(`{}`)
	}
	if at.IsZero() {
		at = s.now()
	}
	for _, r := range recipients {
		if r.UserID == uuid.Nil {
			continue
		}
		if err := s.createInTx(ctx, tx, r.UserID, eventType, payload, r.DedupeKey, at); err != nil {
			return err
		}
	}
	return nil
}

func recipientsFor(t string, ed eventData) ([]recipient, bool) {
	switch t {
	case domain.TypeBookingConfirmed, domain.TypeBookingCancelled:
		key := ""
		if ed.BookingID != uuid.Nil {
			key = ed.BookingID.String()
		}
		out := make([]recipient, 0, 2)
		if ed.StudentID != uuid.Nil {
			out = append(out, recipient{UserID: ed.StudentID, DedupeKey: key})
		}
		if ed.MentorID != uuid.Nil {
			out = append(out, recipient{UserID: ed.MentorID, DedupeKey: key})
		}
		return out, len(out) > 0
	case domain.TypeActionItemCreated, domain.TypeActionItemCompleted, domain.TypeActionItemDue:
		key := ""
		if ed.ActionItemID != uuid.Nil {
			key = ed.ActionItemID.String()
		}
		if ed.StudentID == uuid.Nil {
			return nil, false
		}
		return []recipient{{UserID: ed.StudentID, DedupeKey: key}}, true
	case domain.TypeReviewAssigned:
		if ed.ReviewerID == uuid.Nil {
			return nil, false
		}
		key := ""
		if ed.AssignmentID != uuid.Nil {
			key = ed.AssignmentID.String()
		}
		return []recipient{{UserID: ed.ReviewerID, DedupeKey: key}}, true
	case domain.TypeVerificationCompleted:
		key := ""
		if ed.ReviewID != uuid.Nil {
			key = ed.ReviewID.String()
		}
		ids := ed.StudentIDs
		if len(ids) == 0 && ed.StudentID != uuid.Nil {
			ids = []uuid.UUID{ed.StudentID}
		}
		out := make([]recipient, 0, len(ids))
		for _, id := range ids {
			out = append(out, recipient{UserID: id, DedupeKey: key})
		}
		return out, len(out) > 0
	case domain.TypeMentorApproved:
		if ed.UserID == uuid.Nil {
			return nil, false
		}
		return []recipient{{UserID: ed.UserID, DedupeKey: ed.UserID.String()}}, true
	case domain.TypeBookingReminder24h, domain.TypeBookingReminder1h, domain.TypeStreakAtRisk, domain.TypeRoomSessionStarting:
		if ed.StudentID == uuid.Nil {
			return nil, false
		}
		key := ""
		switch {
		case ed.BookingID != uuid.Nil:
			key = ed.BookingID.String() + ":" + t
		case ed.ActionItemID != uuid.Nil:
			key = ed.ActionItemID.String() + ":" + t
		}
		return []recipient{{UserID: ed.StudentID, DedupeKey: key}}, true
	default:
		return nil, false
	}
}

// createInTx writes one notification, its sync entry and delivery rows.
func (s *Service) createInTx(ctx context.Context, tx db.Tx, userID uuid.UUID, typ string, payload json.RawMessage, dedupeKey string, at time.Time) error {
	if err := s.store.LockUser(ctx, tx, userID); err != nil {
		return err
	}
	var dk *string
	if dedupeKey != "" {
		if _, found, err := s.store.FindByDedupe(ctx, tx, userID, typ, dedupeKey); err != nil {
			return err
		} else if found {
			return nil
		}
		dk = &dedupeKey
	}
	seq, err := s.store.NextSeq(ctx, tx, userID)
	if err != nil {
		return err
	}
	n := domain.Notification{
		ID: s.newID(), UserID: userID, Seq: seq, Type: typ,
		Payload: payload, DedupeKey: dk, CreatedAt: at.UTC(),
	}
	if err := s.store.InsertNotification(ctx, tx, n); err != nil {
		return err
	}
	if err := s.store.InsertSyncLog(ctx, tx, domain.SyncChange{
		UserID: userID, Seq: seq, Entity: "notification", EntityID: n.ID,
		Op: "upsert", Version: int32(seq), ChangedAt: at.UTC(), //nolint:gosec
	}); err != nil {
		return err
	}
	prefs, err := s.effectivePrefs(ctx, tx, userID, typ)
	if err != nil {
		return err
	}
	// Inbox truth is always written; ws delivery is always queued.
	channels := []string{domain.DeliveryWS}
	if prefs[domain.ChannelPush] {
		channels = append(channels, domain.DeliveryPush)
	}
	if prefs[domain.ChannelEmail] {
		channels = append(channels, domain.DeliveryEmail)
	}
	if err := s.insertDeliveries(ctx, tx, userID, n, channels, at.UTC()); err != nil {
		return err
	}
	if s.enqueuer != nil {
		if err := s.enqueuer.EnqueueDelivery(ctx, tx, n.ID); err != nil {
			return err
		}
	}
	return nil
}

// effectivePrefs merges stored preferences with the documented defaults.
func (s *Service) effectivePrefs(ctx context.Context, tx db.Tx, userID uuid.UUID, typ string) (map[string]bool, error) {
	out := domain.DefaultChannels(typ)
	rows, err := s.store.ListPreferences(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	for _, p := range rows {
		if p.Type == typ {
			out[p.Channel] = p.Enabled
		}
	}
	return out, nil
}

func (s *Service) insertDeliveries(ctx context.Context, tx db.Tx, userID uuid.UUID, n domain.Notification, channels []string, at time.Time) error {
	quietStart, quietEnd, loc := s.quietWindow(ctx, tx, userID, n.Type)
	for _, ch := range channels {
		scheduled := at
		if (ch == domain.DeliveryPush || ch == domain.DeliveryEmail) && domain.InQuietHours(quietStart, quietEnd, at, loc) {
			scheduled = domain.QuietEnd(quietStart, quietEnd, at, loc)
		}
		d := domain.Delivery{
			ID: s.newID(), NotificationID: n.ID, UserID: userID,
			Channel: ch, State: "pending", ScheduledAt: scheduled, CreatedAt: at,
		}
		if err := s.store.InsertDelivery(ctx, tx, d); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) quietWindow(ctx context.Context, tx db.Tx, userID uuid.UUID, typ string) (string, string, *time.Location) {
	rows, err := s.store.ListPreferences(ctx, tx, userID)
	if err != nil {
		return "", "", time.UTC
	}
	var start, end string
	for _, p := range rows {
		if p.Type == typ && (p.Channel == domain.ChannelPush || p.Channel == domain.ChannelEmail) {
			if p.QuietStart != "" && p.QuietEnd != "" {
				start, end = p.QuietStart, p.QuietEnd
			}
		}
	}
	loc := time.UTC
	if s.directory != nil {
		if tz, err := s.directory.Timezone(ctx, userID); err == nil && tz != "" {
			if l, err := time.LoadLocation(tz); err == nil {
				loc = l
			}
		}
	}
	return start, end, loc
}

// NotificationPage is one page of the inbox, newest first.
type NotificationPage struct {
	Items      []domain.Notification
	NextCursor *string
}

type seqCursor struct {
	Seq int64 `json:"s"`
}

// ListNotifications returns the caller's inbox newest first.
func (s *Service) ListNotifications(ctx context.Context, userID uuid.UUID, rawCursor string, limit int) (NotificationPage, error) {
	limit = httpx.NormalizeLimit(limit)
	var before int64
	if rawCursor != "" {
		var c seqCursor
		if err := httpx.DecodeCursor(rawCursor, &c); err != nil {
			return NotificationPage{}, apperr.BadRequest("cursor is invalid")
		}
		if c.Seq <= 0 {
			return NotificationPage{}, apperr.BadRequest("cursor is invalid")
		}
		before = c.Seq
	}
	var page NotificationPage
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		items, err := s.store.ListNotifications(ctx, tx, userID, before, limit+1)
		if err != nil {
			return err
		}
		hasMore := len(items) > limit
		if hasMore {
			items = items[:limit]
		}
		page.Items = items
		if hasMore && len(items) > 0 {
			cur, err := httpx.EncodeCursor(seqCursor{Seq: items[len(items)-1].Seq})
			if err != nil {
				return err
			}
			page.NextCursor = &cur
		}
		return nil
	})
	if err != nil {
		return NotificationPage{}, Translate(err)
	}
	return page, nil
}

// MarkNotificationsRead marks rows up to upToSeq read and records a sync entry
// so badges clear on other devices. Pending push/email deliveries for those
// rows are cancelled.
func (s *Service) MarkNotificationsRead(ctx context.Context, userID uuid.UUID, upToSeq int64) (int64, error) {
	if upToSeq < 0 {
		return 0, apperr.BadRequest("upToSeq must not be negative")
	}
	now := s.now().UTC()
	var updated int64
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.store.LockUser(ctx, tx, userID); err != nil {
			return err
		}
		n, err := s.store.MarkRead(ctx, tx, userID, upToSeq, now)
		if err != nil {
			return err
		}
		updated = n
		if err := s.store.CancelPendingDeliveries(ctx, tx, userID, upToSeq); err != nil {
			return err
		}
		// One sync entry for the read marker; version carries the cursor so
		// clients can update their badge without fetching every row.
		seq, err := s.store.NextSeq(ctx, tx, userID)
		if err != nil {
			return err
		}
		version := upToSeq
		if version > 1<<31-1 {
			version = 1<<31 - 1
		}
		return s.store.InsertSyncLog(ctx, tx, domain.SyncChange{
			UserID: userID, Seq: seq, Entity: "notification", EntityID: userID,
			Op: "upsert", Version: int32(version), ChangedAt: now,
		})
	})
	if err != nil {
		return 0, Translate(err)
	}
	return updated, nil
}

// UnreadCount returns the caller's unread notification count.
func (s *Service) UnreadCount(ctx context.Context, userID uuid.UUID) (int, error) {
	var n int
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		n, err = s.store.CountUnread(ctx, tx, userID)
		return err
	})
	return n, err
}

// SyncCursor returns the user's latest allocated sequence.
func (s *Service) SyncCursor(ctx context.Context, userID uuid.UUID) (int64, error) {
	var seq int64
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		seq, err = s.store.GetCursor(ctx, tx, userID)
		return err
	})
	return seq, err
}

// GetNotification returns one notification by id.
func (s *Service) GetNotification(ctx context.Context, id uuid.UUID) (domain.Notification, error) {
	var out domain.Notification
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.store.GetNotification(ctx, tx, id)
		return err
	})
	return out, Translate(err)
}
