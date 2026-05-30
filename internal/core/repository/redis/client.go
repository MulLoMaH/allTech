package core_redis

import (
	"context"
	"fmt"
	core_config "solo/internal/core/config"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	client *redis.Client
}

func NewRedisClient(cfg core_config.Config) (RedisClient, error) {
	redisCfg := cfg.Redis

	client := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf(
			"%s:%d",
			redisCfg.Host,
			redisCfg.Port,
		),
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return RedisClient{}, err
	}

	return RedisClient{
		client: client,
	}, nil
}

func (r *RedisClient) Client() *redis.Client {
	return r.client
}

func (r *RedisClient) Close() error {
	return r.client.Close()
}
