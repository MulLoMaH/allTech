package user_service

import (
	"context"
	"fmt"
	core_domain_user "solo/internal/core/domain"
	core_logger "solo/internal/core/logger"

	"go.uber.org/zap"
)

func (s *UserService) GetUser(
	ctx context.Context,
	fullName string,
	logger *core_logger.Logger,
) (core_domain_user.UserResponse, error) {
	userRedis, err := s.userCache.GetUser(ctx, fullName)
	if err != nil {
		logger.Warn(
			"error get response user",
			zap.Error(err),
		)
		return core_domain_user.UserResponse{}, fmt.Errorf(
			"error get response user for service: %w",
			err,
		)
	}

	if userRedis.Id != 0 {
		logger.Info(
			"get user from redis",
			zap.String("user", userRedis.FullName),
		)
		return userRedis, nil
	} else {

		user, err := s.userRepository.GetUser(ctx, fullName, logger)
		if err != nil {

			logger.Warn(
				"error get response user",
				zap.Error(err),
			)
			return core_domain_user.UserResponse{}, fmt.Errorf(
				"error get response user for service: %w",
				err,
			)
		}

		return user, nil
	}
}
