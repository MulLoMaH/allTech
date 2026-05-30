package user_postgres_repository

import (
	"context"
	"fmt"
	core_domain_user "solo/internal/core/domain"
	core_logger "solo/internal/core/logger"
)

func (r *UserPostgresRepository) Register(
	ctx context.Context,
	user core_domain_user.User,
	logger *core_logger.Logger,
) (core_domain_user.UserResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, r.postgresPool.OpTimeout)
	defer cancel()

	query := `
	INSERT 
	INTO users (full_name, login, password_hash)
	VALUES ($1, $2, $3)
	RETURNING id, full_name, login;
	`

	row := r.postgresPool.QueryRow(ctx, query, user.FullName, user.Login, user.PasswordHash)

	var userModelResponse UserModelResponse
	if err := row.Scan(
		&userModelResponse.Id,
		&userModelResponse.FullName,
		&userModelResponse.Login,
	); err != nil {
		return core_domain_user.UserResponse{},
			fmt.Errorf(
				"scan error: %w",
				err,
			)
	}

	userDomain := core_domain_user.NewUserResponse(
		userModelResponse.Id,
		userModelResponse.FullName,
		userModelResponse.Login,
	)

	return userDomain, nil
}
