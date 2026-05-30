package usecase

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/gateway"
	"mundoinvest/internal/domain/repository"
)

// UpdateClientInput carries the editable profile fields. Status, priority and
// email are managed by the create/webhook flows and are not editable here.
type UpdateClientInput struct {
	ID              int64   `json:"-"`
	Nome            string  `json:"cliente_nome" validate:"required"`
	TipoSolicitacao string  `json:"tipo_solicitacao" validate:"required"`
	ValorPatrimonio float64 `json:"valor_patrimonio" validate:"required,gt=0"`
}

// UpdateClientUseCase updates a client's editable profile fields and reflects
// the change on its Pipefy card.
type UpdateClientUseCase struct {
	clients   repository.ClientRepository
	pipefy    gateway.PipefyGateway
	validator *validator.Validate
}

// NewUpdateClientUseCase wires the use case dependencies.
func NewUpdateClientUseCase(clients repository.ClientRepository, pipefy gateway.PipefyGateway, v *validator.Validate) *UpdateClientUseCase {
	return &UpdateClientUseCase{clients: clients, pipefy: pipefy, validator: v}
}

// Execute validates and persists the profile update (apperr.ErrNotFound if
// absent), then syncs the Pipefy card.
func (uc *UpdateClientUseCase) Execute(ctx context.Context, in UpdateClientInput) (*ClientView, error) {
	if err := uc.validator.Struct(in); err != nil {
		return nil, fmt.Errorf("%w: %v", apperr.ErrValidation, err)
	}

	client := &entity.Client{
		ID:              in.ID,
		Nome:            in.Nome,
		TipoSolicitacao: in.TipoSolicitacao,
		ValorPatrimonio: in.ValorPatrimonio,
	}
	// UpdateProfile refreshes the remaining fields (incl. PipefyCardID) via RETURNING.
	if err := uc.clients.UpdateProfile(ctx, client); err != nil {
		return nil, err
	}

	// Reflect the profile change on the Pipefy card (simulated mutations).
	if err := uc.pipefy.SyncCardProfile(ctx, client); err != nil {
		return nil, fmt.Errorf("sync pipefy card: %w", err)
	}

	v := newClientView(client)
	return &v, nil
}
