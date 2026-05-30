package user_redis_repository

import (
	core_logger "solo/internal/core/logger"
	core_redis "solo/internal/core/repository/redis"
)

type UserRedisRepository struct {
	client core_redis.RedisClient
	log    *core_logger.Logger
}

func NewUserRedisRepository(
	client core_redis.RedisClient,
	log *core_logger.Logger,
) *UserRedisRepository {
	return &UserRedisRepository{
		client: client,
	}
}
