package user_service

import (
	"context"
	"fmt"
	core_domain_user "solo/internal/core/domain"
	core_logger "solo/internal/core/logger"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) Register(
	ctx context.Context,
	user core_domain_user.User,
	logger *core_logger.Logger,
) (core_domain_user.UserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword(
		[]byte(user.PasswordHash),
		bcrypt.DefaultCost,
	)
	if err != nil {
		logger.Warn(
			"error hashing password",
			zap.Error(err),
		)
		return core_domain_user.UserResponse{},
			fmt.Errorf(
				"error hashing password: %w",
				err,
			)
	}

	user.PasswordHash = string(hash)

	userResponse, err := s.userRepository.Register(ctx, user, logger)
	if err != nil {
		logger.Warn(
			"error get response user",
			zap.Error(err),
		)
		return core_domain_user.UserResponse{},
			fmt.Errorf(
				"error get response user for service: %w",
				err,
			)
	}

	if err := s.messagesBroker.PublishJSON(ctx, logger, userResponse.FullName, userResponse); err != nil {
		logger.Warn(
			"error publish user for broker",
			zap.Error(err),
		)
		return core_domain_user.UserResponse{},
			fmt.Errorf(
				"error publish broker user for service: %w",
				err,
			)
	}

	if err := s.userCache.SetUser(ctx, userResponse); err != nil {
		logger.Warn(
			"error set add redis user",
			zap.Error(err),
		)
		return core_domain_user.UserResponse{},
			fmt.Errorf(
				"error set add redis user for service: %w",
				err,
			)
	}

	return userResponse, nil
}
