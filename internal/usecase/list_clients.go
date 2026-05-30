package usecase

import (
	"context"

	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/repository"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// ListClientsInput holds the optional filters and pagination for listing.
type ListClientsInput struct {
	Status     string
	Prioridade string
	Limit      int
	Offset     int
}

// ListClientsOutput is the paginated list response.
type ListClientsOutput struct {
	Clientes []ClientView `json:"clientes"`
	Limit    int          `json:"limit"`
	Offset   int          `json:"offset"`
	Count    int          `json:"count"`
}

// ListClientsUseCase lists clients with optional status/priority filters.
type ListClientsUseCase struct {
	clients repository.ClientRepository
}

// NewListClientsUseCase wires the use case dependencies.
func NewListClientsUseCase(clients repository.ClientRepository) *ListClientsUseCase {
	return &ListClientsUseCase{clients: clients}
}

// Execute clamps pagination to safe bounds and returns the matching clients.
func (uc *ListClientsUseCase) Execute(ctx context.Context, in ListClientsInput) (*ListClientsOutput, error) {
	limit := in.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	offset := in.Offset
	if offset < 0 {
		offset = 0
	}

	clients, err := uc.clients.List(ctx, repository.ClientFilter{
		Status:     entity.ClientStatus(in.Status),
		Prioridade: entity.ClientPriority(in.Prioridade),
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		return nil, err
	}

	views := make([]ClientView, 0, len(clients))
	for _, c := range clients {
		views = append(views, newClientView(c))
	}

	return &ListClientsOutput{
		Clientes: views,
		Limit:    limit,
		Offset:   offset,
		Count:    len(views),
	}, nil
}
