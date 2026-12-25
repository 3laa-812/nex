// Package meeting creates meeting links on a configured Jitsi-compatible
// HTTPS base URL. Each booking gets one deterministic room name.
package meeting

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/modules/mentoring/domain"
)

// Provider creates meeting links under a validated HTTPS base URL.
type Provider struct {
	base string
}

// New validates and builds a provider. The base URL must be a public HTTPS URL.
func New(baseURL string) (*Provider, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if err := domain.ValidateMeetingURL(base); err != nil {
		return nil, err
	}
	return &Provider{base: base}, nil
}

// CreateMeeting returns the deterministic HTTPS room URL for a booking.
func (p *Provider) CreateMeeting(_ context.Context, bookingID uuid.UUID) (string, error) {
	if p == nil || p.base == "" {
		return "", domain.ErrMeetingUnavailable
	}
	link := p.base + "/nex-" + bookingID.String()
	if err := domain.ValidateMeetingURL(link); err != nil {
		return "", domain.ErrMeetingUnavailable
	}
	return link, nil
}
