package repository

import (
	"context"

	"mundoinvest/internal/domain/entity"
)

// EventRepository abstracts persistence for processed webhook events. The
// idempotency guarantee relies on ExistsByEventID being checked before any
// side effect and on a UNIQUE(event_id) constraint at the storage layer.
type EventRepository interface {
	ExistsByEventID(ctx context.Context, eventID string) (bool, error)
	Create(ctx context.Context, event *entity.WebhookEvent) error
}
