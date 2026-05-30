package user_redis_repository

import (
	"context"
	"encoding/json"
	"fmt"
	core_domain_user "solo/internal/core/domain"
	"time"

	"go.uber.org/zap"
)

func (r *UserRedisRepository) SetUser(
	ctx context.Context,
	user core_domain_user.UserResponse,
) error {
	data, err := json.Marshal(user)
	if err != nil {
		r.log.Debug(
			"error redis for marshal user",
			zap.Error(err),
		)
		return fmt.Errorf(
			"error redis for marshal user: %w",
			err,
		)
	}

	key := fmt.Sprintf(
		"user:%s",
		user.FullName,
	)

	if err := r.client.Client().Set(
		ctx,
		key,
		data,
		time.Hour,
	).Err(); err != nil {
		r.log.Debug(
			"redis set error",
			zap.Error(err),
		)
		return fmt.Errorf(
			"redis set error: %w",
			err,
		)
	}

	return nil
}
