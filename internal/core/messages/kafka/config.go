package core_kafka

import (
	"context"
	"fmt"
	"log"
	core_config "solo/internal/core/config"

	"github.com/segmentio/kafka-go"
)

type ProducerKafka struct {
	writer *kafka.Writer
	topic  string
}

func NewProducerKafka(cfg core_config.Config) (*ProducerKafka, error) {
	kafkaCfg := cfg.Kafka

	brokerAddr := fmt.Sprintf(
		"%s:%d",
		kafkaCfg.Host,
		kafkaCfg.Port,
	)

	log.Printf("[Kafka] Подключаемся к брокеру: %s", brokerAddr)
	log.Printf("[Kafka] Будем использовать топик: %s", kafkaCfg.Topic)

	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokerAddr),
		Topic:        kafkaCfg.Topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		MaxAttempts:  3,
		Async:        false,

		Logger: kafka.LoggerFunc(func(format string, args ...interface{}) {
			log.Printf("[Kafka DEBUG] "+format, args...)
		}),
	}

	ctx := context.Background()
	testMsg := kafka.Message{
		Key:   []byte("ping"),
		Value: []byte("test connection"),
	}

	err := writer.WriteMessages(ctx, testMsg)
	if err != nil {
		// Если не получилось - не страшно, возможно топик еще не создан
		// Просто предупреждаем, но продюсер все равно создаем
		log.Printf("[Kafka] Предупреждение: тестовая отправка не удалась: %v", err)
		log.Printf("[Kafka] Возможно топик '%s' еще не создан", kafkaCfg.Topic)
	} else {
		log.Printf("[Kafka] Успешное подключение к Kafka!")
	}

	return &ProducerKafka{
		writer: writer,
		topic:  kafkaCfg.Topic,
	}, nil
}

func (p *ProducerKafka) SendMessage(ctx context.Context, key, value []byte) error {
	message := kafka.Message{
		Key:   key,
		Value: value,
	}

	if err := p.writer.WriteMessages(ctx, message); err != nil {
		log.Printf("[Kafka] Ошибка отправки: %v", err)
		return fmt.Errorf("не удалось отправить сообщение: %w", err)
	}

	log.Printf("[Kafka] Сообщение отправлено! key=%s, value=%s", key, value)
	return nil
}

func (p *ProducerKafka) Close() error {
	log.Printf("[Kafka] Закрываем соединение")
	return p.writer.Close()
}
