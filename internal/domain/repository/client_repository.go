package repository

import (
	"context"

	"mundoinvest/internal/domain/entity"
)

// ClientFilter holds optional filters and pagination for listing clients.
// A zero-valued Status or Prioridade means "no filter on that field".
type ClientFilter struct {
	Status     entity.ClientStatus
	Prioridade entity.ClientPriority
	Limit      int
	Offset     int
}

// ClientRepository abstracts persistence for clients. Implementations live in
// internal/infrastructure and must map storage-specific errors to the sentinels
// in the apperr package (e.g. unique violation -> apperr.ErrConflict, missing
// row -> apperr.ErrNotFound).
type ClientRepository interface {
	Create(ctx context.Context, client *entity.Client) error
	FindByEmail(ctx context.Context, email string) (*entity.Client, error)
	FindByID(ctx context.Context, id int64) (*entity.Client, error)
	List(ctx context.Context, filter ClientFilter) ([]*entity.Client, error)
	UpdateStatusAndPriority(ctx context.Context, email string, status entity.ClientStatus, priority entity.ClientPriority) error
	// UpdatePipefyCardID stores the card id returned by Pipefy after creation.
	UpdatePipefyCardID(ctx context.Context, id int64, cardID string) error
	// UpdateProfile updates the editable profile fields (nome, tipo_solicitacao,
	// valor_patrimonio) of the client identified by client.ID and refreshes the
	// remaining fields on the passed struct.
	UpdateProfile(ctx context.Context, client *entity.Client) error
	Delete(ctx context.Context, id int64) error
}
