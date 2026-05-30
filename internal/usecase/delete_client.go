package usecase

import (
	"context"
	"fmt"

	"mundoinvest/internal/domain/gateway"
	"mundoinvest/internal/domain/repository"
)

// DeleteClientUseCase removes a client by id and deletes its Pipefy card.
type DeleteClientUseCase struct {
	clients repository.ClientRepository
	pipefy  gateway.PipefyGateway
}

// NewDeleteClientUseCase wires the use case dependencies.
func NewDeleteClientUseCase(clients repository.ClientRepository, pipefy gateway.PipefyGateway) *DeleteClientUseCase {
	return &DeleteClientUseCase{clients: clients, pipefy: pipefy}
}

// Execute removes the client with the given id (apperr.ErrNotFound if absent)
// and then deletes its Pipefy card.
func (uc *DeleteClientUseCase) Execute(ctx context.Context, id int64) error {
	// Resolve the card id first; this also yields ErrNotFound for unknown clients.
	client, err := uc.clients.FindByID(ctx, id)
	if err != nil {
		return err
	}

	if err := uc.clients.Delete(ctx, id); err != nil {
		return err
	}

	// Reflect the deletion on Pipefy (after the local source of truth).
	if client.PipefyCardID != "" {
		if err := uc.pipefy.DeleteCard(ctx, client.PipefyCardID); err != nil {
			return fmt.Errorf("delete pipefy card: %w", err)
		}
	}
	return nil
}
