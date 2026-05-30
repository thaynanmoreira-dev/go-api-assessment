package entity

import "time"

// WebhookEvent records a processed Pipefy webhook delivery. EventID is the
// idempotency key: a duplicate EventID must not be processed twice.
type WebhookEvent struct {
	ID          int64
	EventID     string
	CardID      string
	ClientEmail string
	Timestamp   time.Time
	ProcessedAt time.Time
}
