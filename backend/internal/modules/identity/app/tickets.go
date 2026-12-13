package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/3laa-812/nex/backend/internal/platform/apperr"
)

// WSTicket is one POST /v1/ws/ticket response.
type WSTicket struct {
	Ticket    string
	ExpiresAt time.Time
}

// IssueWSTicket mints a single-use realtime ticket for the caller. The socket
// handshake carries this ticket instead of the access token.
func (s *Service) IssueWSTicket(ctx context.Context, userID uuid.UUID) (WSTicket, error) {
	if s.wsTickets == nil {
		return WSTicket{}, errRealtimeUnavailable
	}
	ticket, expiresAt, err := s.wsTickets.Issue(ctx, userID)
	if err != nil {
		s.log.WarnContext(ctx, "identity: ws ticket issue failed", "user_id", userID, "err", err)
		return WSTicket{}, apperr.Wrap(apperr.KindUnavailable, "unavailable", "Realtime is not available.", err)
	}
	return WSTicket{Ticket: ticket, ExpiresAt: expiresAt}, nil
}

var errRealtimeUnavailable = apperr.Wrap(apperr.KindUnavailable, "unavailable", "Realtime is not available.", nil)
