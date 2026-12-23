package wsgateway

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// RedisBus is the cross-node pub/sub bus.
type RedisBus struct {
	client redis.UniversalClient
}

// NewRedisBus returns a bus over client.
func NewRedisBus(client redis.UniversalClient) *RedisBus { return &RedisBus{client: client} }

func busChannel(ch string) string { return "ws:bus:" + ch }

// Publish sends payload to the channel.
func (b *RedisBus) Publish(ctx context.Context, ch string, payload []byte) error {
	return b.client.Publish(ctx, busChannel(ch), payload).Err()
}

// Subscribe listens to the channel until the returned cancel is called.
func (b *RedisBus) Subscribe(ctx context.Context, ch string, handler func([]byte)) (func(), error) {
	pubsub := b.client.Subscribe(ctx, busChannel(ch))
	if _, err := pubsub.Receive(ctx); err != nil {
		_ = pubsub.Close()
		return nil, fmt.Errorf("wsgateway: subscribe %s: %w", ch, err)
	}
	go func() {
		msgs := pubsub.Channel()
		for m := range msgs {
			handler([]byte(m.Payload))
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { _ = pubsub.Close() }) }, nil
}

// RedisPresence stores room presence in a sorted set scored by expiry time.
type RedisPresence struct {
	client redis.UniversalClient
	ttl    time.Duration
	now    func() time.Time
}

// NewRedisPresence returns a Redis presence store with the contract TTL.
func NewRedisPresence(client redis.UniversalClient) *RedisPresence {
	return NewRedisPresenceWithTTL(client, PresenceTTL, nil)
}

// NewRedisPresenceWithTTL returns a Redis presence store with a custom TTL and
// clock. Tests use a short TTL to exercise expiry.
func NewRedisPresenceWithTTL(client redis.UniversalClient, ttl time.Duration, now func() time.Time) *RedisPresence {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &RedisPresence{client: client, ttl: ttl, now: now}
}

func presenceKey(roomID uuid.UUID) string { return "ws:presence:" + roomID.String() }

// Join adds the user and reports whether they were previously absent.
func (p *RedisPresence) Join(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	now := p.now().UnixMilli()
	key := presenceKey(roomID)
	if err := p.client.ZRemRangeByScore(ctx, key, "-inf", strconv.FormatInt(now, 10)).Err(); err != nil {
		return false, fmt.Errorf("wsgateway: prune presence: %w", err)
	}
	score, err := p.client.ZScore(ctx, key, userID.String()).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return false, fmt.Errorf("wsgateway: read presence: %w", err)
	}
	joined := errors.Is(err, redis.Nil) || score <= float64(now)
	expiry := float64(now + p.ttl.Milliseconds())
	if err := p.client.ZAdd(ctx, key, redis.Z{Score: expiry, Member: userID.String()}).Err(); err != nil {
		return false, fmt.Errorf("wsgateway: add presence: %w", err)
	}
	_ = p.client.Expire(ctx, key, 2*p.ttl).Err()
	return joined, nil
}

// Leave removes the user and reports whether they were present.
func (p *RedisPresence) Leave(ctx context.Context, roomID, userID uuid.UUID) (bool, error) {
	n, err := p.client.ZRem(ctx, presenceKey(roomID), userID.String()).Result()
	if err != nil {
		return false, fmt.Errorf("wsgateway: remove presence: %w", err)
	}
	return n > 0, nil
}

// Heartbeat refreshes the user's presence TTL.
func (p *RedisPresence) Heartbeat(ctx context.Context, roomID, userID uuid.UUID) error {
	expiry := float64(p.now().Add(p.ttl).UnixMilli())
	key := presenceKey(roomID)
	if err := p.client.ZAdd(ctx, key, redis.Z{Score: expiry, Member: userID.String()}).Err(); err != nil {
		return fmt.Errorf("wsgateway: heartbeat presence: %w", err)
	}
	if err := p.client.Expire(ctx, key, 2*p.ttl).Err(); err != nil {
		return fmt.Errorf("wsgateway: refresh presence key: %w", err)
	}
	return nil
}
