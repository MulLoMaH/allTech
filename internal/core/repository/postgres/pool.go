package core_postgres_pool

import (
	"context"
	"fmt"
	core_config "solo/internal/core/config"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPool struct {
	*pgxpool.Pool
	OpTimeout time.Duration
}

func NewPostgresPool(config core_config.Config, ctx context.Context) (*PostgresPool, error) {
	postgresConfig := config.Postgres
	connectionString := fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		postgresConfig.User,
		postgresConfig.Password,
		postgresConfig.Host,
		postgresConfig.Port,
		postgresConfig.DataBase,
	)

	pgxConfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, fmt.Errorf(
			"error for parse config: %w",
			err,
		)
	}

	pool, err := pgxpool.NewWithConfig(ctx, pgxConfig)
	if err != nil {
		return nil, fmt.Errorf(
			"create pgxpool: %w",
			err,
		)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf(
			"ping pgxpool: %w",
			err,
		)
	}

	return &PostgresPool{
		Pool:      pool,
		OpTimeout: postgresConfig.Timeout,
	}, nil
}

func (p *PostgresPool) Close() {
	p.Pool.Close()
}
