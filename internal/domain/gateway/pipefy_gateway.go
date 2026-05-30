// Package gateway declares the ports use cases depend on for external systems.
// Defining the Pipefy port here (instead of in infrastructure) keeps the
// dependency rule intact: use cases import only domain abstractions.
package gateway

import (
	"context"

	"mundoinvest/internal/domain/entity"
)

// PipefyGateway is the port for the Pipefy integration. The concrete adapter
// (simulated: logs the GraphQL payload and returns a fake card id) lives in
// internal/infrastructure/pipefy.
type PipefyGateway interface {
	// CreateCard builds and sends the createCard mutation for the given client
	// and returns the created card id.
	CreateCard(ctx context.Context, client *entity.Client) (string, error)
	// UpdateCardField builds and sends the updateCardField mutation for a single field.
	UpdateCardField(ctx context.Context, cardID, fieldID, value string) error
	// SyncCardProfile reflects the client's editable profile (title + fields) on
	// its Pipefy card. It is a no-op when the client has no card id yet.
	SyncCardProfile(ctx context.Context, client *entity.Client) error
	// DeleteCard removes the client's card via the deleteCard mutation.
	DeleteCard(ctx context.Context, cardID string) error
}
