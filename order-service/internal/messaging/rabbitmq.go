package messaging

import (
	"context"
	"fmt"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const EventExchange = "shop.events"

type RabbitMQClient struct {
	conn     *amqp.Connection
	channel  *amqp.Channel
	confirms <-chan amqp.Confirmation
	mu       sync.Mutex
	returns  <-chan amqp.Return
	closed   <-chan *amqp.Error
}

func NewRabbitMQClient(url string) (*RabbitMQClient, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("error to connection rabbitMq: %w", err)

	}

	channel, err := conn.Channel()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("error rabbitMQ channel: %w", err)
	}
	if err = channel.ExchangeDeclare(EventExchange, "topic", true, false, false, false, nil); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("declare rabbitmq exchange error: %w", err)
	}
	if err := channel.Confirm(false); err != nil {
		_ = channel.Close()
		_ = conn.Close()
		return nil, fmt.Errorf("confirm rabbitmq channel error: %w", err)
	}
	confirms := channel.NotifyPublish(make(chan amqp.Confirmation, 1))
	returns := channel.NotifyReturn(make(chan amqp.Return, 1))
	closed := channel.NotifyClose(make(chan *amqp.Error, 1))

	return &RabbitMQClient{
		conn:     conn,
		channel:  channel,
		confirms: confirms,
		returns:  returns,
		closed:   closed,
	}, nil
}

func (r *RabbitMQClient) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.channel.Close(); err != nil {
		_ = r.conn.Close()
		return fmt.Errorf("error channel close: %w", err)
	}

	if err := r.conn.Close(); err != nil {
		return fmt.Errorf("error conn close: %w", err)
	}
	return nil
}

func (r *RabbitMQClient) Publish(ctx context.Context, routingKey string, body []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	err := r.channel.PublishWithContext(ctx, EventExchange, routingKey, true, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Timestamp:    time.Now(),
		Body:         body,
	},
	)
	if err != nil {
		return fmt.Errorf("publish rabbitmq error %w", err)
	}

	var confirmation amqp.Confirmation
	var ok bool

	select {
	case confirmation, ok = <-r.confirms:
		if !ok {
			return fmt.Errorf("rabbitmq confirmation channel closed")
		}

	case closeErr, ok := <-r.closed:
		if !ok || closeErr == nil {
			return fmt.Errorf("rabbitmq channel closed before confirmation")
		}

		return fmt.Errorf("rabbitmq channel closed before confirmation: %w", closeErr)
	}
	if !confirmation.Ack {
		return fmt.Errorf("rabbitmq confirmation failed: nack received")
	}

	select {
	case returned, ok := <-r.returns:
		if !ok {
			return fmt.Errorf("rabbitmq returns channel closed")
		}
		return fmt.Errorf(
			"rabbitmq returned message: code=%d, reason-%s, routing-key=%s",
			returned.ReplyCode, returned.ReplyText, returned.RoutingKey)

	default:
	}
	return nil

}
