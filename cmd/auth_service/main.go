package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	core_config "solo/internal/core/config"
	core_logger "solo/internal/core/logger"
	core_kafka "solo/internal/core/messages/kafka"
	core_postgres_pool "solo/internal/core/repository/postgres"
	core_redis "solo/internal/core/repository/redis"
	core_http_server "solo/internal/core/transport/http"

	user_message_kafka "solo/internal/features/register/messages/kafka"
	user_postgres_repository "solo/internal/features/register/repository/postgres"
	user_redis_repository "solo/internal/features/register/repository/redis"
	user_service "solo/internal/features/register/service"
	user_http_transport "solo/internal/features/register/transport/http"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	_ = godotenv.Load()
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer cancel()

	cfg := core_config.NewConfigMust()

	//logger
	logger, err := core_logger.NewLogger(cfg)
	if err != nil {
		logger.Fatal(
			"failed to init logger connection pool",
			zap.Error(err),
		)
		panic(err)
	}

	//DB
	pool, err := core_postgres_pool.NewPostgresPool(cfg, ctx)
	if err != nil {
		logger.Fatal(
			"failed to init  postgres connection pool",
			zap.Error(err),
		)
		panic(err)
	}
	defer pool.Close()

	//kafka
	kafkaProducer, err := core_kafka.NewProducerKafka(cfg)
	if err != nil {
		logger.Fatal(
			"failed to init kafka event broker",
			zap.Error(err),
		)
		panic(err)
	}
	defer func() {
		if err := kafkaProducer.Close(); err != nil {
			log.Println(err)
		}
	}()

	//message_Kafka
	userMessage, err := user_message_kafka.NewEventPublisher(cfg, logger)
	if err != nil {
		logger.Fatal(
			"failed to event kafka broker",
			zap.Error(err),
		)
		panic(err)
	}
	defer func() {
		if err := userMessage.Close(); err != nil {
			log.Println(err)
		}
	}()

	//redis_client
	client, err := core_redis.NewRedisClient(cfg)
	if err != nil {
		logger.Fatal(
			"failed to client redis",
			zap.Error(err),
		)
		panic(err)
	}

	//repo_Redis
	userCache := user_redis_repository.NewUserRedisRepository(client, logger)

	//repo_Postgres
	userRepo := user_postgres_repository.NewUserPostgresRepository(pool)

	//service
	userService := user_service.NewUserService(userRepo, userMessage, userCache)

	//transport_HTTP_[]routes
	userRoutes := user_http_transport.NewUserHTTPTransport(userService, logger)

	// Если несколько фич, добавляем все сюда
	var allRoutes []core_http_server.Route
	allRoutes = append(allRoutes, userRoutes...)

	//server
	serverHTTP := core_http_server.NewHTTPServer(ctx, cfg, allRoutes)

	go func() {
		logger.Info("start HTTP server...")
		if err := serverHTTP.Start(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				logger.Error(
					"HTTP server run error",
					zap.Error(err),
				)
			}
		}
	}()
	<-ctx.Done()
	logger.Info("Shutting down server...")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer shutdownCancel()

	if err := serverHTTP.Shutdown(shutdownCtx); err != nil {
		logger.Error(
			"error shutdowning application",
			zap.Error(err),
		)
	}

	log.Println("Server stopped")
}
