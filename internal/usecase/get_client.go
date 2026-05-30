package usecase

import (
	"context"

	"mundoinvest/internal/domain/repository"
)

// GetClientUseCase retrieves a single client by id.
type GetClientUseCase struct {
	clients repository.ClientRepository
}

// NewGetClientUseCase wires the use case dependencies.
func NewGetClientUseCase(clients repository.ClientRepository) *GetClientUseCase {
	return &GetClientUseCase{clients: clients}
}

// Execute returns the client with the given id (apperr.ErrNotFound if absent).
func (uc *GetClientUseCase) Execute(ctx context.Context, id int64) (*ClientView, error) {
	client, err := uc.clients.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	v := newClientView(client)
	return &v, nil
}
