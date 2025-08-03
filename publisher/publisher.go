package publisher

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/streadway/amqp"
)

// PublishEvent sends a message to RabbitMQ using given channel, exchange, routing key, and event payload.
func PublishEvent(ch *amqp.Channel, exchange, routingKey string, event interface{}) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("❌ Failed to marshal event: %w", err)
	}

	err = ch.Publish(
		exchange,
		routingKey,
		false, false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return fmt.Errorf("❌ Failed to publish message: %w", err)
	}

	log.Printf("📤 Published event → exchange: %s, key: %s\n", exchange, routingKey)
	return nil
}
