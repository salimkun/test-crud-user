package queue

import (
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQClient struct {
	Conn *amqp.Connection
	Ch   *amqp.Channel
}

func NewRabbitMQClient(amqpURL string) *RabbitMQClient {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	log.Println("Connected to RabbitMQ!")
	return &RabbitMQClient{Conn: conn, Ch: ch}
}

func (c *RabbitMQClient) Close() {
	c.Ch.Close()
	c.Conn.Close()
}
