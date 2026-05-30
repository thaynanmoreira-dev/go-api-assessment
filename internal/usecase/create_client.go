// Package usecase holds application orchestration. Use cases depend only on
// domain abstractions (repository/gateway interfaces, entities, apperr) plus the
// validator; they never import infrastructure packages.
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

// CreateClientInput is the request payload for CreateClientUseCase.
type CreateClientInput struct {
	Nome            string  `json:"cliente_nome" validate:"required"`
	Email           string  `json:"cliente_email" validate:"required,email"`
	TipoSolicitacao string  `json:"tipo_solicitacao" validate:"required"`
	ValorPatrimonio float64 `json:"valor_patrimonio" validate:"required,gt=0"`
}

// CreateClientOutput is the response payload for CreateClientUseCase.
type CreateClientOutput struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	Status       string `json:"status"`
	PipefyCardID string `json:"pipefy_card_id"`
}

// CreateClientUseCase validates the input, persists the client with the initial
// status, creates the Pipefy card (simulated) and stores the returned card id.
type CreateClientUseCase struct {
	clients   repository.ClientRepository
	pipefy    gateway.PipefyGateway
	validator *validator.Validate
}

// NewCreateClientUseCase wires the use case dependencies.
func NewCreateClientUseCase(clients repository.ClientRepository, pipefy gateway.PipefyGateway, v *validator.Validate) *CreateClientUseCase {
	return &CreateClientUseCase{clients: clients, pipefy: pipefy, validator: v}
}

// Execute runs the client creation flow.
func (uc *CreateClientUseCase) Execute(ctx context.Context, in CreateClientInput) (*CreateClientOutput, error) {
	if err := uc.validator.Struct(in); err != nil {
		return nil, fmt.Errorf("%w: %v", apperr.ErrValidation, err)
	}

	client := &entity.Client{
		Nome:            in.Nome,
		Email:           in.Email,
		TipoSolicitacao: in.TipoSolicitacao,
		ValorPatrimonio: in.ValorPatrimonio,
		Status:          entity.StatusAguardando,
	}

	// Persist first; a duplicate email surfaces as apperr.ErrConflict (-> 409).
	if err := uc.clients.Create(ctx, client); err != nil {
		return nil, err
	}

	// Create the Pipefy card (simulated) and store the returned id.
	cardID, err := uc.pipefy.CreateCard(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("create pipefy card: %w", err)
	}
	client.PipefyCardID = cardID

	if err := uc.clients.UpdatePipefyCardID(ctx, client.ID, cardID); err != nil {
		return nil, err
	}

	return &CreateClientOutput{
		ID:           client.ID,
		Email:        client.Email,
		Status:       string(client.Status),
		PipefyCardID: client.PipefyCardID,
	}, nil
}
