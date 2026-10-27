package redisaccessor

import (
	"context"
	"time"

	"github.com/criptycpizza7/habit-tracker/common/cache/redis"
)

type TokenBlacklistRedis struct {
	redis redis.Redis
}

func New(redis redis.Redis) *TokenBlacklistRedis {
	return &TokenBlacklistRedis{redis: redis}
}

func (b *TokenBlacklistRedis) IsRevoked(ctx context.Context, token string) (bool, error) {
	n, err := b.redis.Exists(ctx, token).Result()
	return n == 1, err
}

func (b *TokenBlacklistRedis) Revoke(ctx context.Context, token string, expiresAt time.Time) error {
	return b.redis.Set(ctx, token, 1, time.Until(expiresAt)).Err()
}
