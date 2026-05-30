package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/gateway"
	"mundoinvest/internal/domain/repository"
)

// Pipefy field ids updated by the webhook flow and the success message defined
// by the HTTP contract (SPEC section 8).
const (
	pipefyFieldStatus     = "status"
	pipefyFieldPrioridade = "prioridade"
	webhookSuccessMessage = "Evento processado com sucesso"
)

// ProcessWebhookInput is the request payload for ProcessWebhookUseCase.
type ProcessWebhookInput struct {
	EventID     string    `json:"event_id" validate:"required"`
	CardID      string    `json:"card_id" validate:"required"`
	ClientEmail string    `json:"cliente_email" validate:"required,email"`
	Timestamp   time.Time `json:"timestamp" validate:"required"`
}

// ProcessWebhookOutput is the response payload for ProcessWebhookUseCase.
type ProcessWebhookOutput struct {
	Message    string `json:"message"`
	Prioridade string `json:"prioridade"`
	Status     string `json:"status"`
}

// ProcessWebhookUseCase processes a Pipefy card-updated webhook: it enforces
// idempotency, computes the priority (domain rule), reflects status/priority on
// the card (simulated mutations) and persists the result locally.
type ProcessWebhookUseCase struct {
	clients   repository.ClientRepository
	events    repository.EventRepository
	pipefy    gateway.PipefyGateway
	validator *validator.Validate
}

// NewProcessWebhookUseCase wires the use case dependencies.
func NewProcessWebhookUseCase(clients repository.ClientRepository, events repository.EventRepository, pipefy gateway.PipefyGateway, v *validator.Validate) *ProcessWebhookUseCase {
	return &ProcessWebhookUseCase{clients: clients, events: events, pipefy: pipefy, validator: v}
}

// Execute runs the webhook processing flow. The order matters: idempotency and
// client lookup happen before any side effect.
func (uc *ProcessWebhookUseCase) Execute(ctx context.Context, in ProcessWebhookInput) (*ProcessWebhookOutput, error) {
	if err := uc.validator.Struct(in); err != nil {
		return nil, fmt.Errorf("%w: %v", apperr.ErrValidation, err)
	}

	// 1. Idempotency: a previously processed event_id must be rejected (-> 409).
	exists, err := uc.events.ExistsByEventID(ctx, in.EventID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: event %q already processed", apperr.ErrConflict, in.EventID)
	}

	// 2. Resolve the client by email (-> 404 if missing).
	client, err := uc.clients.FindByEmail(ctx, in.ClientEmail)
	if err != nil {
		return nil, err
	}

	// 3. Business rule lives in the domain entity.
	priority := client.CalculatePriority()

	// 4. Reflect status and priority on the Pipefy card (simulated mutations).
	if err := uc.pipefy.UpdateCardField(ctx, in.CardID, pipefyFieldStatus, string(entity.StatusProcessado)); err != nil {
		return nil, fmt.Errorf("update pipefy status: %w", err)
	}
	if err := uc.pipefy.UpdateCardField(ctx, in.CardID, pipefyFieldPrioridade, string(priority)); err != nil {
		return nil, fmt.Errorf("update pipefy priority: %w", err)
	}

	// 5. Persist status + priority locally.
	if err := uc.clients.UpdateStatusAndPriority(ctx, in.ClientEmail, entity.StatusProcessado, priority); err != nil {
		return nil, err
	}

	// 6. Record the processed event (idempotency ledger).
	event := &entity.WebhookEvent{
		EventID:     in.EventID,
		CardID:      in.CardID,
		ClientEmail: in.ClientEmail,
		Timestamp:   in.Timestamp,
	}
	if err := uc.events.Create(ctx, event); err != nil {
		return nil, err
	}

	return &ProcessWebhookOutput{
		Message:    webhookSuccessMessage,
		Prioridade: string(priority),
		Status:     string(entity.StatusProcessado),
	}, nil
}
