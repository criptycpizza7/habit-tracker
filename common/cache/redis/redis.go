package redis

import (
	"context"

	"github.com/criptycpizza7/habit-tracker/common/config"
	"github.com/redis/go-redis/v9"
)

type Redis struct {
	redis.Client
}

func New(cfg *config.RedisConfig) Redis {
	client := Redis{
		Client: *redis.NewClient(&redis.Options{
			Addr:     cfg.Addr(),
			Password: cfg.Password,
			DB:       cfg.DB,
		}),
	}
	result := client.Ping(context.Background())
	if result.Err() != nil {
		panic(result.Err())
	}
	return client
}
