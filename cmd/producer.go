package main

import (
	"context"
	"fmt"
	"notify/internal/brokers/kafkaBroker"
	"time"
)

func main() {
	producer := kafkaBroker.NewProducer(
		[]string{"kafka:29092"},
		3,
		2*time.Second)
	defer producer.Close()
	ticker := time.NewTicker(time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for {
		select {
		case <-ticker.C:
			err := producer.Produce(ctx, "Hello, Kafka!", "my-topic")
			fmt.Println("sending message")
			if err != nil {
				// Обработка ошибки отправки сообщения
				continue
			}
		case <-ctx.Done():
			fmt.Println("done")
			return
		}
	}
}
