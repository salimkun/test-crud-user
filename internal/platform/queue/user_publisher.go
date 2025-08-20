package queue

import (
	"context"
	"encoding/json"
	"log"
	"test123/pkg/user"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type userRegisteredPublisher struct {
	channel *amqp.Channel
	queue   amqp.Queue
}

func NewUserRegisteredPublisher(ch *amqp.Channel) (user.UserRegisteredPublisher, error) {
	q, err := ch.QueueDeclare(
		"user_registered", // name
		false,             // durable
		false,             // delete when unused
		false,             // exclusive
		false,             // no-wait
		nil,               // arguments
	)
	if err != nil {
		return nil, err
	}
	return &userRegisteredPublisher{channel: ch, queue: q}, nil
}

func (p *userRegisteredPublisher) PublishUserRegistered(userID string) error {
	_, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	body, _ := json.Marshal(map[string]string{"user_id": userID})

	err := p.channel.Publish(
		"",           // exchange
		p.queue.Name, // routing key
		false,        // mandatory
		false,        // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        []byte(body),
		},
	)
	if err != nil {
		log.Printf("Failed to publish message: %v", err)
		return err
	}
	log.Printf(" [x] Sent %s", body)
	return nil
}
