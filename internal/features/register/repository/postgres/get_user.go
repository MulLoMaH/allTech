package user_postgres_repository

import (
	"context"
	"fmt"
	core_domain_user "solo/internal/core/domain"
	core_logger "solo/internal/core/logger"
)

func (r *UserPostgresRepository) GetUser(
	ctx context.Context,
	fullName string,
	logger *core_logger.Logger,
) (core_domain_user.UserResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, r.postgresPool.OpTimeout)
	defer cancel()

	query := `
	SELECT id, full_name, login
	FROM users
	WHERE full_name=$1
	`

	row := r.postgresPool.QueryRow(ctx, query, fullName)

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
