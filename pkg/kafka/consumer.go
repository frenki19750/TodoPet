package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/segmentio/kafka-go"
)

func StartTodoConsumer(ctx context.Context, brokers []string) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokers,
		Topic:    "todo.created",
		GroupID:  "todo-service",
		MinBytes: 10e3,
		MaxBytes: 10e6,
	})

	go func() {
		for {
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				fmt.Println("kafka error:", err)
				time.Sleep(time.Second) // пауза при ошибке
				continue
			}

			fmt.Println("KAFKA EVENT:", string(msg.Value))
			fmt.Println("Connecting to Kafka:", brokers)
			fmt.Println("kafka error:", err)
		}
	}()
}
