package brokers

import (
	"context"
	"notify/internal/brokers/kafkaBroker"
	"time"
)

type Producer interface {
	NewProducer(brokers []string, maxRetries int, retryDelay time.Duration) *kafkaBroker.ProducerKafka
	Produce(ctx context.Context, message string)
	Close() error
}

type Consumer interface {
	NewConsumer(brokers []string, groupID, topic string) *kafkaBroker.KafkaConsumer
	Consume(ctx context.Context, handler func(message string))
	Close() error
}
