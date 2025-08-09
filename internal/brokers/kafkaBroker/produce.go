package kafkaBroker

import (
	"context"
	"fmt"
	"github.com/segmentio/kafka-go"
	"time"
)

func (p *ProducerKafka) Produce(ctx context.Context, message string, topic string) error {
	var err error
	for i := 0; i < p.maxRetries; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err = p.writer.WriteMessages(ctx, kafka.Message{
			Value: []byte(message),
			Topic: topic,
		})
		if err == nil {
			return nil
		}
		if i < p.maxRetries-1 {
			time.Sleep(p.retryDelay)
		}
	}
	return fmt.Errorf("failed to send message after %d retries: %w", p.maxRetries, err)
}
