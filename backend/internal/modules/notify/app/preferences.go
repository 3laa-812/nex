package app

import (
	"context"
	"net/url"
	"strings"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/apperr"
	"github.com/3laa-812/nex/backend/internal/platform/db"
)

// DefaultPreferences returns the documented defaults for every type/channel.
func DefaultPreferences(userID uuid.UUID) []domain.Preference {
	var out []domain.Preference
	for _, typ := range domain.AllTypes {
		defs := domain.DefaultChannels(typ)
		channels := []string{domain.ChannelInapp, domain.ChannelPush, domain.ChannelEmail}
		for _, ch := range channels {
			enabled := false
			if v, ok := defs[ch]; ok {
				enabled = v
			} else if ch == domain.ChannelInapp {
				enabled = true
			}
			if _, ok := defs[ch]; !ok && ch != domain.ChannelInapp {
				continue
			}
			out = append(out, domain.Preference{UserID: userID, Type: typ, Channel: ch, Enabled: enabled})
		}
	}
	return out
}

// GetPreferences returns the caller's stored preferences, or defaults when
// nothing is stored yet.
func (s *Service) GetPreferences(ctx context.Context, userID uuid.UUID) ([]domain.Preference, error) {
	var out []domain.Preference
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		rows, err := s.store.ListPreferences(ctx, tx, userID)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			rows = DefaultPreferences(userID)
		}
		out = rows
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// PutPreferences replaces the caller's preferences.
func (s *Service) PutPreferences(ctx context.Context, userID uuid.UUID, items []domain.Preference) ([]domain.Preference, error) {
	seen := make(map[string]bool, len(items))
	clean := make([]domain.Preference, 0, len(items))
	for _, p := range items {
		if !domain.KnownType(p.Type) {
			return nil, apperr.BadRequest("unknown notification type: " + p.Type)
		}
		if !domain.ValidChannel(p.Channel) {
			return nil, apperr.BadRequest("unknown notification channel: " + p.Channel)
		}
		if p.QuietStart != "" && p.QuietEnd == "" || p.QuietStart == "" && p.QuietEnd != "" {
			return nil, apperr.BadRequest("quietStart and quietEnd must be set together")
		}
		if p.QuietStart != "" {
			if _, ok := domain.ParseClock(p.QuietStart); !ok {
				return nil, apperr.BadRequest("quietStart must be HH:MM")
			}
			if _, ok := domain.ParseClock(p.QuietEnd); !ok {
				return nil, apperr.BadRequest("quietEnd must be HH:MM")
			}
		}
		key := p.Type + "\x00" + p.Channel
		if seen[key] {
			return nil, apperr.BadRequest("duplicate preference: " + p.Type + "/" + p.Channel)
		}
		seen[key] = true
		p.UserID = userID
		clean = append(clean, p)
	}
	var out []domain.Preference
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		if err := s.store.ReplacePreferences(ctx, tx, userID, clean); err != nil {
			return err
		}
		rows, err := s.store.ListPreferences(ctx, tx, userID)
		if err != nil {
			return err
		}
		out = rows
		return nil
	})
	if err != nil {
		return nil, Translate(err)
	}
	return out, nil
}

// RegisterDevice stores or refreshes a Web Push subscription.
func (s *Service) RegisterDevice(ctx context.Context, userID uuid.UUID, platform, endpoint, p256dh, auth string) (domain.Device, error) {
	if platform == "" {
		platform = "web_push"
	}
	if platform != "web_push" {
		return domain.Device{}, apperr.BadRequest("platform must be web_push")
	}
	endpoint = strings.TrimSpace(endpoint)
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(endpoint) > 2048 {
		return domain.Device{}, apperr.BadRequest("endpoint must be an https URL")
	}
	if p256dh == "" || auth == "" || len(p256dh) > 256 || len(auth) > 256 {
		return domain.Device{}, apperr.BadRequest("p256dh and auth are required")
	}
	now := s.now().UTC()
	var out domain.Device
	err = s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		d, err := s.store.UpsertDevice(ctx, tx, domain.Device{
			ID: s.newID(), UserID: userID, Platform: platform, Endpoint: endpoint,
			P256dh: p256dh, Auth: auth, LastSeen: now, CreatedAt: now,
		})
		if err != nil {
			return err
		}
		out = d
		return nil
	})
	if err != nil {
		return domain.Device{}, Translate(err)
	}
	return out, nil
}

// DeleteDevice removes one of the caller's push subscriptions.
func (s *Service) DeleteDevice(ctx context.Context, userID, id uuid.UUID) error {
	var found bool
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		ok, err := s.store.DeleteDevice(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		found = ok
		return nil
	})
	if err != nil {
		return Translate(err)
	}
	if !found {
		return apperr.NotFound("device not found")
	}
	return nil
}

// ListDevices returns the caller's push subscriptions.
func (s *Service) ListDevices(ctx context.Context, userID uuid.UUID) ([]domain.Device, error) {
	var out []domain.Device
	err := s.tx.Run(ctx, func(ctx context.Context, tx db.Tx) error {
		var err error
		out, err = s.store.ListDevices(ctx, tx, userID)
		return err
	})
	return out, Translate(err)
}
