//go:build integration

package wsticket

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/3laa-812/nex/backend/internal/platform/clock"
	"github.com/3laa-812/nex/backend/internal/platform/testkit"
)

func TestIssuerAgainstRedis(t *testing.T) {
	client := testkit.NewRedis(t)
	issuer := NewIssuer(NewRedisStore(client), clock.System{})
	ctx := context.Background()

	userID := uuid.New()
	roomID := uuid.New()
	ticket, err := issuer.Issue(ctx, Claim{UserID: userID, RoomID: &roomID})
	require.NoError(t, err)
	require.NotEmpty(t, ticket.Value)

	ttl := client.TTL(ctx, "ws:tk:"+ticket.Value).Val()
	require.Greater(t, ttl, 50*time.Second)
	require.LessOrEqual(t, ttl, TTL)

	claim, err := issuer.Redeem(ctx, ticket.Value)
	require.NoError(t, err)
	require.Equal(t, userID, claim.UserID)
	require.Equal(t, roomID, *claim.RoomID)

	_, err = issuer.Redeem(ctx, ticket.Value)
	require.ErrorIs(t, err, ErrNotFound, "the ticket is deleted on first use")

	exists := client.Exists(ctx, "ws:tk:"+ticket.Value).Val()
	require.Zero(t, exists)
}
