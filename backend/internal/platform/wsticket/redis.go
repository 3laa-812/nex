package wsticket

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore stores tickets in Redis. Take uses GETDEL (Redis 6.2+), so the
// read and the delete are one command and the ticket is truly single use.
type RedisStore struct {
	client redis.UniversalClient
}

// NewRedisStore returns a store over client.
func NewRedisStore(client redis.UniversalClient) *RedisStore { return &RedisStore{client: client} }

// Put writes the ticket with a TTL.
func (s *RedisStore) Put(ctx context.Context, key, value string, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

// Take removes the key and returns its value, or ErrNotFound.
func (s *RedisStore) Take(ctx context.Context, key string) (string, error) {
	raw, err := s.client.GetDel(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return raw, nil
}
