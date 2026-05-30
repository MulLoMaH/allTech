package core_config

import (
	"fmt"
	"log"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	App      App
	Postgres Postgres
	Redis    Redis
	Kafka    Kafka
	Logger   Logger
}

type App struct {
	Port         int           `envconfig:"PORT"          default:"5050"`
	Host         string        `envconfig:"HOST"          default:"localhost"`
	ReadTimeout  time.Duration `envconfig:"READ_TIMEOUT"  default:"30s"`
	WriteTimeout time.Duration `envconfig:"WRITE_TIMEOUT" default:"30s"`
	IdleTimeout  time.Duration `envconfig:"IDLE_TIMEOUT"  default:"30m"`
}

type Postgres struct {
	Host     string        `envconfig:"HOST"  required:"true"`
	Port     int           `envconfig:"PORT"  default:"5432"`
	User     string        `envconfig:"USER"  required:"true"`
	Password string        `envconfig:"PASSWORD"  required:"true"`
	DataBase string        `envconfig:"DB"  required:"true"`
	Timeout  time.Duration `envconfig:"TIMEOUT"  required:"true"`
}

type Redis struct {
	Host string `envconfig:"HOST"  required:"true"`
	Port int    `envconfig:"PORT"  default:"6479"`
}

type Kafka struct {
	Host    string `envconfig:"HOST"  required:"true"`
	Port    int    `envconfig:"PORT"  default:"23245"`
	Topic   string `envconfig:"TOPIC"  required:"true"`
	GroupID string `envconfig:"GROUP_ID"  required:"true"`
}

type Logger struct {
	Level  string `envconfig:"LEVEL"  default:"DEBUG"`
	Folder string `envconfig:"FOLDER"  required:"true"`
}

func NewConfig() (Config, error) {
	var app App
	if err := envconfig.Process("APP", &app); err != nil {
		return Config{},
			fmt.Errorf(
				"application process envconfig: %w",
				err,
			)
	}

	var postgres Postgres
	if err := envconfig.Process("POSTGRES", &postgres); err != nil {
		return Config{},
			fmt.Errorf(
				"Postgres process envconfig: %w",
				err,
			)
	}

	var redis Redis
	if err := envconfig.Process("REDIS", &redis); err != nil {
		return Config{},
			fmt.Errorf(
				"redis process envconfig: %w",
				err,
			)
	}

	var kafka Kafka
	if err := envconfig.Process("KAFKA", &kafka); err != nil {
		return Config{},
			fmt.Errorf(
				"kafka process envconfig: %w",
				err,
			)
	}

	var logger Logger
	if err := envconfig.Process("LOGGER", &logger); err != nil {
		return Config{},
			fmt.Errorf(
				"Logger process envconfig: %w",
				err,
			)
	}

	return Config{
		App:      app,
		Postgres: postgres,
		Redis:    redis,
		Kafka:    kafka,
		Logger:   logger,
	}, nil
}

func NewConfigMust() Config {
	config, err := NewConfig()
	if err != nil {
		log.Printf("envconfig error: %v", err)
		panic(err)
	}

	return config
}

func (k *Kafka) GetBrokerAddress() string {
	return fmt.Sprintf("%s:%d", k.Host, k.Port)
}
