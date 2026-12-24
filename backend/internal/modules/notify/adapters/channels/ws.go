// Package channels holds the notify delivery channel adapters.
package channels

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/3laa-812/nex/backend/internal/modules/notify/domain"
	"github.com/3laa-812/nex/backend/internal/platform/wsgateway"
)

// Bus is the subset of wsgateway.Bus the publisher needs.
type Bus interface {
	Publish(ctx context.Context, ch string, payload []byte) error
}

// WSPublisher publishes notification event frames on the user's channel.
type WSPublisher struct {
	bus Bus
}

// NewWSPublisher returns a WSPublisher over bus.
func NewWSPublisher(bus Bus) *WSPublisher { return &WSPublisher{bus: bus} }

type notificationData struct {
	ID             string          `json:"id"`
	NotificationID string          `json:"notificationId"`
	Seq            int64           `json:"seq"`
	Type           string          `json:"type"`
	Payload        json.RawMessage `json:"payload"`
	CreatedAt      string          `json:"createdAt"`
}

// PublishNotification implements notifyapp.NotificationPublisher.
func (p *WSPublisher) PublishNotification(ctx context.Context, n domain.Notification) error {
	if p == nil || p.bus == nil {
		return nil
	}
	ch := wsgateway.UserChannel(n.UserID)
	d, _ := json.Marshal(notificationData{
		ID: n.ID.String(), NotificationID: n.ID.String(), Seq: n.Seq,
		Type: n.Type, Payload: n.Payload, CreatedAt: n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
	env := wsgateway.Envelope{T: "event", ID: n.ID.String(), Seq: n.Seq, Ch: ch, D: d}
	payload, err := json.Marshal(env)
	if err != nil {
		return err
	}
	return p.bus.Publish(ctx, ch, payload)
}

// OnlineKey is the Redis key that tracks active sockets per user.
func OnlineKey(userID uuid.UUID) string { return "ws:online:" + userID.String() }

// RedisSocketChecker checks the Redis online key written by the WS gateway.
type RedisSocketChecker struct {
	client redis.UniversalClient
}

// NewRedisSocketChecker creates a checker over the go-redis client.
func NewRedisSocketChecker(client redis.UniversalClient) *RedisSocketChecker {
	return &RedisSocketChecker{client: client}
}

// IsOnline implements notifyapp.SocketChecker.
func (c *RedisSocketChecker) IsOnline(ctx context.Context, userID uuid.UUID) (bool, error) {
	if c == nil || c.client == nil {
		return false, nil
	}
	n, err := c.client.Exists(ctx, OnlineKey(userID)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}
