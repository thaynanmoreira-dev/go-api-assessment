package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/repository"
)

// EventRepo is the pgx-backed implementation of repository.EventRepository.
type EventRepo struct {
	pool *pgxpool.Pool
}

// Ensure EventRepo satisfies the domain interface at compile time.
var _ repository.EventRepository = (*EventRepo)(nil)

// NewEventRepo builds an EventRepo over the given connection pool.
func NewEventRepo(pool *pgxpool.Pool) *EventRepo {
	return &EventRepo{pool: pool}
}

// ExistsByEventID reports whether an event with the given id was already stored.
func (r *EventRepo) ExistsByEventID(ctx context.Context, eventID string) (bool, error) {
	const query = `SELECT EXISTS(SELECT 1 FROM webhook_events WHERE event_id = $1)`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, eventID).Scan(&exists); err != nil {
		return false, fmt.Errorf("check event existence: %w", err)
	}
	return exists, nil
}

// Create persists a processed webhook event. A duplicate event_id (race with a
// concurrent delivery) surfaces as apperr.ErrConflict, preserving idempotency.
func (r *EventRepo) Create(ctx context.Context, event *entity.WebhookEvent) error {
	const query = `
INSERT INTO webhook_events (event_id, card_id, client_email, timestamp)
VALUES ($1, $2, $3, $4)
RETURNING id, processed_at`

	err := r.pool.QueryRow(ctx, query,
		event.EventID, event.CardID, event.ClientEmail, event.Timestamp,
	).Scan(&event.ID, &event.ProcessedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("%w: event %q already processed", apperr.ErrConflict, event.EventID)
		}
		return fmt.Errorf("create webhook event: %w", err)
	}
	return nil
}
