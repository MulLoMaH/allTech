package user_redis_repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	core_domain_user "solo/internal/core/domain"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

func (r *UserRedisRepository) GetUser(
	ctx context.Context,
	fullName string,
) (core_domain_user.UserResponse, error) {
	key := fmt.Sprintf(
		"user:%s",
		fullName,
	)

	data, err := r.client.Client().Get(
		ctx,
		key,
	).Result()

	if err != nil {
		if errors.Is(err, redis.Nil) {
			return core_domain_user.UserResponse{}, nil
		}

		r.log.Error(
			"redis get error",
			zap.Error(err),
		)
		return core_domain_user.UserResponse{},
			fmt.Errorf(
				"redis get error: %w",
				err,
			)
	}

	var user core_domain_user.UserResponse

	if err := json.Unmarshal(
		[]byte(data),
		&user,
	); err != nil {
		r.log.Error(
			"redis json unmarshal error",
			zap.Error(err),
		)

		return core_domain_user.UserResponse{},
			fmt.Errorf(
				"json unmarshal error redis repository: %w",
				err,
			)
	}

	return user, nil
}
