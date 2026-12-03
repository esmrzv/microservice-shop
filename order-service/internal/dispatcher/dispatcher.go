package dispatcher

import (
	"context"
	"errors"
	"fmt"

	"github.com/esmrzv/microservice-shop/order-service/internal/repository"
)

type Publisher interface {
	Publish(ctx context.Context, routingKey string, body []byte) error
}

type Dispatcher struct {
	outboxRepo repository.OutboxRepository
	publisher  Publisher
}

func NewDispatcher(repo repository.OutboxRepository, publisher Publisher) *Dispatcher {
	return &Dispatcher{
		outboxRepo: repo,
		publisher:  publisher,
	}
}

func (d *Dispatcher) ProcessBatch(ctx context.Context) error {
	outboxEvents, err := d.outboxRepo.GetUnpublished(ctx, 10)
	if err != nil {
		return fmt.Errorf("error getting unpublished outbox events: %w", err)
	}
	var errs []error
	for _, event := range outboxEvents {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		if err := d.publisher.Publish(ctx, event.EventType, event.Payload); err != nil {
			errs = append(errs, fmt.Errorf("publish event %s: %w", event.ID, err))
			continue
		}

		if err := d.outboxRepo.MarkPublished(ctx, event.ID); err != nil {
			errs = append(errs, fmt.Errorf("mark published event %s: %w", event.ID, err))
		}

	}

	return errors.Join(errs...)

}
