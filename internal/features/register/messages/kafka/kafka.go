package user_message_kafka

import (
	"context"
	"encoding/json"
	"fmt"
	core_config "solo/internal/core/config"
	core_logger "solo/internal/core/logger"
	core_kafka "solo/internal/core/messages/kafka"

	"go.uber.org/zap"
)

type EventPublisher struct {
	producer *core_kafka.ProducerKafka
}

func NewEventPublisher(
	cfg core_config.Config,
	log *core_logger.Logger,
) (*EventPublisher, error) {
	producer, err := core_kafka.NewProducerKafka(cfg)
	if err != nil {
		log.Error(
			"error for event Publisher",
			zap.Error(err),
		)
		return nil, fmt.Errorf(
			"error for event Publisher: %w",
			err,
		)
	}

	log.Info(
		"event Publisher created successfully",
	)

	return &EventPublisher{
		producer: producer,
	}, err

}

func (p *EventPublisher) PublishJSON(
	ctx context.Context,
	log *core_logger.Logger,
	key string,
	data interface{},
) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Error(
			"error for event Publisher",
			zap.Error(err),
		)
	}

	return p.producer.SendMessage(
		ctx,
		[]byte(key),
		jsonData,
	)
}

func (p *EventPublisher) Close() error {
	return p.producer.Close()
}
