include .env
export

export PROJECT_ROOT=${shell pwd}

auth_service_run:
	@go run ./cmd/auth_service/main.go

env_auth_up:
	@docker compose up auth_app 

env_auth_down:
	@docker compose down auth_app

# env postgres
env_postgres_up:
	@docker compose up auth_postgres

env_postgres_down:
	@docker compose down auth_postgres

# env redis
env_redis_up:
	@docker compose up auth_redis

env_redis_down:
	@docker compose down auth_redis

# env kafka && zookeeper
env_kafka_up:
	@docker compose up auth_zookeeper && \
	docker compose up auth_kafka

env_kafka_down:
	@docker compose down auth_zookeeper && \
	docker compose down auth_kafka

# all services
env_all_up:
	@docker compose up --build

env_all_down:
	@docker compose down

# docker exec -it kafka_env_auth_service kafka-topics \
#   --create \
#   --topic auth_topic \
#   --bootstrap-server localhost:23245