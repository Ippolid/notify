package main

import (
	"context"
	"fmt"
	"notify/internal/brokers/kafkaBroker"
	"time"
)

func main() {
	fmt.Println(12321)
	consumer := kafkaBroker.NewConsumer(
		[]string{"kafka:29092"},
		"my-group",
		"my-topic")

	defer consumer.Close()
	ctx, cancel := context.WithCancel(context.Background())
	consumer.Consume(ctx, func(message string) {
		// Обработка полученного сообщения
		println("Received message:", message)
	})
	time.AfterFunc(10*time.Second, cancel)

}
