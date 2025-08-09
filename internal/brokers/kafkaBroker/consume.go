package kafkaBroker

import (
	"context"
	"io"
	"log"
)

// Consume запускает цикл для чтения сообщений из Kafka.
// Он принимает контекст для отмены и функцию-обработчик для каждого сообщения.
func (c *KafkaConsumer) Consume(ctx context.Context, handler func(message string)) {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			// Если контекст был отменен или ридер закрыт, выходим из цикла.
			if ctx.Err() != nil || err == io.EOF {
				break
			}
			log.Printf("ошибка при чтении сообщения: %v", err)
			continue
		}
		// Вызываем обработчик со значением сообщения.
		handler(string(msg.Value))
	}
}
