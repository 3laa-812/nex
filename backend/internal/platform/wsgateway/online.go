package wsgateway

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// OnlineTracker records whether a user has at least one live socket across
// nodes. The notify delivery worker reads it to skip push when a socket is
// active (05-domain-rules §11).
type OnlineTracker interface {
	Connect(ctx context.Context, userID uuid.UUID) error
	Disconnect(ctx context.Context, userID uuid.UUID) error
	Touch(ctx context.Context, userID uuid.UUID) error
}

// onlineTTL bounds a stale count if a gateway dies without Disconnect.
const onlineTTL = 2 * time.Minute

// RedisOnline tracks active connections with a per-user counter.
type RedisOnline struct {
	client redis.UniversalClient
}

// NewRedisOnline returns the Redis-backed online tracker.
func NewRedisOnline(client redis.UniversalClient) *RedisOnline {
	return &RedisOnline{client: client}
}

// OnlineKey returns the Redis key used by the notify socket checker.
func OnlineKey(userID uuid.UUID) string { return "ws:online:" + userID.String() }

// Connect increments the connection counter and refreshes the TTL.
func (o *RedisOnline) Connect(ctx context.Context, userID uuid.UUID) error {
	key := OnlineKey(userID)
	pipe := o.client.TxPipeline()
	pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, onlineTTL)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("wsgateway: online connect: %w", err)
	}
	return nil
}

// Disconnect decrements the counter and removes the key at zero.
func (o *RedisOnline) Disconnect(ctx context.Context, userID uuid.UUID) error {
	key := OnlineKey(userID)
	n, err := o.client.Decr(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("wsgateway: online disconnect: %w", err)
	}
	if n <= 0 {
		if err := o.client.Del(ctx, key).Err(); err != nil {
			return fmt.Errorf("wsgateway: online cleanup: %w", err)
		}
	}
	return nil
}

// Touch refreshes the TTL on heartbeat.
func (o *RedisOnline) Touch(ctx context.Context, userID uuid.UUID) error {
	if err := o.client.Expire(ctx, OnlineKey(userID), onlineTTL).Err(); err != nil {
		return fmt.Errorf("wsgateway: online touch: %w", err)
	}
	return nil
}
