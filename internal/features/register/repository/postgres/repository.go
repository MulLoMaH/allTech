package user_postgres_repository

import core_postgres_pool "solo/internal/core/repository/postgres"

type UserPostgresRepository struct {
	postgresPool *core_postgres_pool.PostgresPool
}

func NewUserPostgresRepository(postgresPool *core_postgres_pool.PostgresPool) *UserPostgresRepository {
	return &UserPostgresRepository{
		postgresPool: postgresPool,
	}
}

type UserModelResponse struct {
	Id       int
	FullName string
	Login    string
}
