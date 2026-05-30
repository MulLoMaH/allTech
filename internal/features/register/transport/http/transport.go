package user_http_transport

import (
	"context"
	core_domain_user "solo/internal/core/domain"
	core_logger "solo/internal/core/logger"
	core_http_server "solo/internal/core/transport/http"
)

type UserService interface {
	Register(ctx context.Context, user core_domain_user.User, logger *core_logger.Logger) (core_domain_user.UserResponse, error)
	GetUser(ctx context.Context, fullName string, logger *core_logger.Logger) (core_domain_user.UserResponse, error)
}

type UserHTTPTransport struct {
	userService UserService
	logger      *core_logger.Logger
}

func NewUserHTTPTransport(userService UserService, logger *core_logger.Logger) []core_http_server.Route {

	handler := UserHTTPTransport{
		userService: userService,
		logger:      logger,
	}

	return []core_http_server.Route{
		{
			Path:    "/public/register",
			Method:  "POST",
			Handler: handler.Register,
		},
		{
			Path:    "/users",
			Method:  "GET",
			Handler: handler.GetUser,
		},
	}
}
