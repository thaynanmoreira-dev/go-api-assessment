// Package pipefy contains the Pipefy integration adapter. In simulated mode it
// logs the exact GraphQL payload that would be sent to the real API and returns
// a fake card id. The mutation strings and input structs are identical to what
// the real API expects; only the network transport is replaced by a log.
package pipefy

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"

	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/gateway"
)

// CreateCardMutation follows the official Pipefy createCard mutation spec.
// Ref: https://api-docs.pipefy.com/reference/mutations/createCard/
const CreateCardMutation = `
mutation CreateCard($input: CreateCardInput!) {
  createCard(input: $input) {
    card {
      id
      title
      url
      current_phase {
        name
      }
    }
  }
}`

// UpdateCardFieldMutation follows the official Pipefy updateCardField mutation spec.
// Ref: https://api-docs.pipefy.com/reference/mutations/updateCardField/
const UpdateCardFieldMutation = `
mutation UpdateCardField($input: UpdateCardFieldInput!) {
  updateCardField(input: $input) {
    card {
      id
      updated_at
    }
    success
  }
}`

// UpdateCardMutation follows the official Pipefy updateCard mutation spec.
// Ref: https://api-docs.pipefy.com/reference/mutations/updateCard/
const UpdateCardMutation = `
mutation UpdateCard($input: UpdateCardInput!) {
  updateCard(input: $input) {
    card {
      id
      title
    }
  }
}`

// DeleteCardMutation follows the official Pipefy deleteCard mutation spec.
// Ref: https://api-docs.pipefy.com/reference/mutations/deleteCard/
const DeleteCardMutation = `
mutation DeleteCard($input: DeleteCardInput!) {
  deleteCard(input: $input) {
    success
  }
}`

// Field ids used to build the createCard mutation fields_attributes.
const (
	FieldEmail           = "email"
	FieldValorPatrimonio = "valor_patrimonio"
	FieldTipoSolicitacao = "tipo_solicitacao"
)

// CreateCardInput is the variables payload for CreateCardMutation.
type CreateCardInput struct {
	PipeID           string           `json:"pipe_id"`
	Title            string           `json:"title"`
	FieldsAttributes []FieldAttribute `json:"fields_attributes"`
}

// FieldAttribute is a single field entry of CreateCardInput.
type FieldAttribute struct {
	FieldID    string `json:"field_id"`
	FieldValue string `json:"field_value"`
}

// UpdateCardFieldInput is the variables payload for UpdateCardFieldMutation.
type UpdateCardFieldInput struct {
	CardID   string `json:"card_id"`
	FieldID  string `json:"field_id"`
	NewValue string `json:"new_value"`
}

// UpdateCardInput is the variables payload for UpdateCardMutation (card attributes).
type UpdateCardInput struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// DeleteCardInput is the variables payload for DeleteCardMutation.
type DeleteCardInput struct {
	ID string `json:"id"`
}

// graphQLRequest is the request envelope sent to the Pipefy GraphQL endpoint.
type graphQLRequest struct {
	Query     string `json:"query"`
	Variables any    `json:"variables"`
}

// SimulatedClient implements gateway.PipefyGateway without real network calls.
type SimulatedClient struct {
	pipeID   string
	logger   *slog.Logger
	logQuery bool
}

// Ensure SimulatedClient satisfies the domain port at compile time.
var _ gateway.PipefyGateway = (*SimulatedClient)(nil)

// NewSimulatedClient builds a simulated Pipefy client. When logQuery is false
// (e.g. APP_ENV=production) the structured payload logging is suppressed.
func NewSimulatedClient(pipeID string, logger *slog.Logger, logQuery bool) *SimulatedClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &SimulatedClient{pipeID: pipeID, logger: logger, logQuery: logQuery}
}

// CreateCard builds the createCard mutation payload for the client, logs it and
// returns a fake card id.
func (c *SimulatedClient) CreateCard(ctx context.Context, client *entity.Client) (string, error) {
	input := CreateCardInput{
		PipeID: c.pipeID,
		Title:  client.Nome,
		FieldsAttributes: []FieldAttribute{
			{FieldID: FieldEmail, FieldValue: client.Email},
			{FieldID: FieldValorPatrimonio, FieldValue: strconv.FormatFloat(client.ValorPatrimonio, 'f', -1, 64)},
			{FieldID: FieldTipoSolicitacao, FieldValue: client.TipoSolicitacao},
		},
	}
	c.logPayload(ctx, "createCard", CreateCardMutation, map[string]any{"input": input})

	cardID := newCardID()
	c.logger.InfoContext(ctx, "pipefy createCard simulated",
		slog.String("card_id", cardID), slog.String("client_email", client.Email))
	return cardID, nil
}

// UpdateCardField builds the updateCardField mutation payload for a single
// field and logs it.
func (c *SimulatedClient) UpdateCardField(ctx context.Context, cardID, fieldID, value string) error {
	input := UpdateCardFieldInput{CardID: cardID, FieldID: fieldID, NewValue: value}
	c.logPayload(ctx, "updateCardField", UpdateCardFieldMutation, map[string]any{"input": input})
	return nil
}

// SyncCardProfile reflects the client's editable profile on its card: the title
// via updateCard and the profile fields via updateCardField (matching the
// fields_attributes used on creation). No-op when there is no card id yet.
func (c *SimulatedClient) SyncCardProfile(ctx context.Context, client *entity.Client) error {
	if client.PipefyCardID == "" {
		return nil
	}

	c.logPayload(ctx, "updateCard", UpdateCardMutation,
		map[string]any{"input": UpdateCardInput{ID: client.PipefyCardID, Title: client.Nome}})
	c.logPayload(ctx, "updateCardField", UpdateCardFieldMutation,
		map[string]any{"input": UpdateCardFieldInput{CardID: client.PipefyCardID, FieldID: FieldTipoSolicitacao, NewValue: client.TipoSolicitacao}})
	c.logPayload(ctx, "updateCardField", UpdateCardFieldMutation,
		map[string]any{"input": UpdateCardFieldInput{CardID: client.PipefyCardID, FieldID: FieldValorPatrimonio, NewValue: strconv.FormatFloat(client.ValorPatrimonio, 'f', -1, 64)}})

	c.logger.InfoContext(ctx, "pipefy card profile synced (simulated)", slog.String("card_id", client.PipefyCardID))
	return nil
}

// DeleteCard builds the deleteCard mutation payload and logs it.
func (c *SimulatedClient) DeleteCard(ctx context.Context, cardID string) error {
	c.logPayload(ctx, "deleteCard", DeleteCardMutation, map[string]any{"input": DeleteCardInput{ID: cardID}})
	c.logger.InfoContext(ctx, "pipefy deleteCard simulated", slog.String("card_id", cardID))
	return nil
}

// logPayload emits the structured GraphQL request that would hit the real API.
func (c *SimulatedClient) logPayload(ctx context.Context, operation, query string, variables any) {
	if !c.logQuery {
		return
	}
	payload := graphQLRequest{Query: strings.TrimSpace(query), Variables: variables}
	body, err := json.Marshal(payload)
	if err != nil {
		c.logger.ErrorContext(ctx, "failed to marshal pipefy payload", slog.Any("error", err))
		return
	}
	c.logger.InfoContext(ctx, "pipefy mutation simulated (no network call)",
		slog.String("operation", operation),
		slog.String("payload", string(body)),
	)
}

// newCardID returns an opaque fake card id (e.g. "sim_card_a1b2c3d4e5f6"),
// mirroring a real API that returns an opaque id. crypto/rand avoids the
// predictability and collision concerns of math/rand for the simulated value.
func newCardID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b) // crypto/rand.Read does not fail in practice
	return "sim_card_" + hex.EncodeToString(b)
}
