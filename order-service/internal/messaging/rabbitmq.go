package messaging

import (
	"context"
	"fmt"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const EventExchange = "shop.events"

type RabbitMQClient struct {
	conn *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQClient(url string) (*RabbitMQClient, error){
	conn, err := amqp.Dial(url)
	if err != nil{
		return nil, fmt.Errorf("error to connection rabbitMq: %w", err)
		
	}

	channel, err := conn.Channel()
	if err != nil{
		_ = conn.Close()
		return nil, fmt.Errorf("error rabbitMQ channel: %w", err)
	}
	if err = channel.ExchangeDeclare(EventExchange, "topic", true, false, false, false, nil); err != nil{
		_ = conn.Close()
		_ = channel.Close()
		return nil, fmt.Errorf("declare rabbitmq exchange error: %w", err)
	}
	return &RabbitMQClient{
		conn: conn,
		channel: channel,
	}, nil
}


func (r *RabbitMQClient) Close() error{
	if err := r.channel.Close(); err != nil{
		_ = r.conn.Close()
		return fmt.Errorf("error chanel close: %w", err)
	}

	if err := r.conn.Close(); err != nil{
		return fmt.Errorf("error conn close: %w", err)
	}
	return nil
}


func (r *RabbitMQClient) Publish(ctx context.Context, routingKey string, body []byte) error {
	err := r.channel.PublishWithContext(ctx, EventExchange, routingKey, false, false, amqp.Publishing{
		ContentType: "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp: time.Now(),
		Body: body,
	},
    )
	if err != nil{
		return fmt.Errorf("publish rabbitmq error %w", err)
	}
	return nil

}