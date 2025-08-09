package kafkaBroker

import (
	"time"

	"github.com/segmentio/kafka-go"
)

type ProducerKafka struct {
	writer     *kafka.Writer
	maxRetries int
	retryDelay time.Duration
}

func NewProducer(brokers []string, maxRetries int, retryDelay time.Duration) *ProducerKafka {
	writer := &kafka.Writer{
		Addr:     kafka.TCP(brokers...),
		Balancer: &kafka.LeastBytes{},
		// Топик будет указываться при отправке каждого сообщения
	}
	return &ProducerKafka{
		writer:     writer,
		maxRetries: maxRetries,
		retryDelay: retryDelay,
	}
}

func (p *ProducerKafka) Close() error {
	return p.writer.Close()
}

type KafkaConsumer struct {
	reader *kafka.Reader
}

func NewConsumer(brokers []string, groupID, topic string) *KafkaConsumer {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		GroupID: groupID,
		Topic:   topic,
		MaxWait: 10 * time.Second, // Максимальное время ожидания для получения сообщений
	})
	return &KafkaConsumer{
		reader: reader,
	}
}
func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}
