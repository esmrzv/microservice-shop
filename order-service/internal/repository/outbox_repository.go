package repository

import (
	"context"
	"fmt"

	"github.com/esmrzv/microservice-shop/order-service/internal/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OutboxRepository interface {
	GetUnpublished(ctx context.Context, eventLimit int) ([]models.OutboxEvent, error)
	MarkPublished(ctx context.Context, eventID uuid.UUID) error
}

type outboxRepository struct {
	pool *pgxpool.Pool
}

func NewOutboxRepository(pool *pgxpool.Pool) OutboxRepository {
	return &outboxRepository{pool: pool}
}

func (r *outboxRepository) GetUnpublished(ctx context.Context, eventLimit int) ([]models.OutboxEvent, error) {

	query := `SELECT id,event_type, aggregate_id, payload, created_at
				FROM outbox
			where published_at IS NULL
			ORDER BY created_at
			LIMIT $1`
	rows, err := r.pool.Query(ctx, query, eventLimit)
	if err != nil {
		return nil, fmt.Errorf("query unpublished events: %w", err)
	}
	defer rows.Close()
	var events []models.OutboxEvent
	for rows.Next() {
		var event models.OutboxEvent
		if err := rows.Scan(&event.ID, &event.EventType, &event.AggregateID, &event.Payload, &event.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate rows: %w", err)
	}
	return events, nil
}

func (r *outboxRepository) MarkPublished(ctx context.Context, eventID uuid.UUID) error {
	query := `UPDATE outbox
	SET published_at = NOW()
	WHERE id = $1 AND published_at IS NULL
	`
	result, err := r.pool.Exec(ctx, query, eventID)
	if err != nil {
		return fmt.Errorf("mark outbox event as published: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("outbox event %s not found or already published", eventID)
	}
	return nil

}
