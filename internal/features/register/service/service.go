package user_service

import (
	"context"
	core_domain_user "solo/internal/core/domain"
	core_logger "solo/internal/core/logger"
)

type UserRepository interface {
	Register(
		ctx context.Context,
		user core_domain_user.User,
		logger *core_logger.Logger,
	) (core_domain_user.UserResponse, error)

	GetUser(
		ctx context.Context,
		fullName string,
		logger *core_logger.Logger,
	) (core_domain_user.UserResponse, error)
}

type MessagesBroker interface {
	PublishJSON(
		ctx context.Context,
		log *core_logger.Logger,
		key string,
		data interface{},
	) error

	Close() error
}

type UserCache interface {
	SetUser(
		ctx context.Context,
		user core_domain_user.UserResponse,
	) error

	GetUser(
		ctx context.Context,
		fullName string,
	) (core_domain_user.UserResponse, error)
}

type UserService struct {
	userRepository UserRepository
	messagesBroker MessagesBroker
	userCache      UserCache
}

func NewUserService(
	userRepository UserRepository,
	messagesBroker MessagesBroker,
	userCache UserCache,
) *UserService {
	return &UserService{
		userRepository: userRepository,
		messagesBroker: messagesBroker,
		userCache:      userCache,
	}
}
