package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/domain/entity"
)

// Test 2 (SPEC §11): the priority rule must cover both branches
// (>= 200000 -> high, < 200000 -> normal).
func TestProcessWebhookUseCase_Execute_PriorityRule(t *testing.T) {
	tests := []struct {
		name            string
		valorPatrimonio float64
		wantPriority    entity.ClientPriority
	}{
		{name: "at/above threshold yields high priority", valorPatrimonio: 250000, wantPriority: entity.PrioridadeAlta},
		{name: "below threshold yields normal priority", valorPatrimonio: 150000, wantPriority: entity.PrioridadeNormal},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clientRepo := new(mockClientRepo)
			eventRepo := new(mockEventRepo)
			pipefyGW := new(mockPipefyGateway)
			uc := NewProcessWebhookUseCase(clientRepo, eventRepo, pipefyGW, validator.New())

			const email = "joao.silva@example.com"
			const cardID = "card_456"

			eventRepo.On("ExistsByEventID", mock.Anything, "evt_1").Return(false, nil).Once()
			clientRepo.On("FindByEmail", mock.Anything, email).
				Return(&entity.Client{ID: 1, Email: email, ValorPatrimonio: tt.valorPatrimonio}, nil).Once()
			pipefyGW.On("UpdateCardField", mock.Anything, cardID, "status", string(entity.StatusProcessado)).Return(nil).Once()
			pipefyGW.On("UpdateCardField", mock.Anything, cardID, "prioridade", string(tt.wantPriority)).Return(nil).Once()
			clientRepo.On("UpdateStatusAndPriority", mock.Anything, email, entity.StatusProcessado, tt.wantPriority).Return(nil).Once()
			eventRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.WebhookEvent")).Return(nil).Once()

			in := ProcessWebhookInput{
				EventID:     "evt_1",
				CardID:      cardID,
				ClientEmail: email,
				Timestamp:   time.Now(),
			}

			out, err := uc.Execute(context.Background(), in)

			require.NoError(t, err)
			require.NotNil(t, out)
			assert.Equal(t, string(tt.wantPriority), out.Prioridade)
			assert.Equal(t, string(entity.StatusProcessado), out.Status)

			clientRepo.AssertExpectations(t)
			eventRepo.AssertExpectations(t)
			pipefyGW.AssertExpectations(t)
		})
	}
}

// Test 3 (SPEC §11): a duplicate event_id is rejected with a conflict and no
// side effect (no priority update, no card field update) happens.
func TestProcessWebhookUseCase_Execute_DuplicateEventID(t *testing.T) {
	clientRepo := new(mockClientRepo)
	eventRepo := new(mockEventRepo)
	pipefyGW := new(mockPipefyGateway)
	uc := NewProcessWebhookUseCase(clientRepo, eventRepo, pipefyGW, validator.New())

	eventRepo.On("ExistsByEventID", mock.Anything, "evt_dup").Return(true, nil).Once()

	in := ProcessWebhookInput{
		EventID:     "evt_dup",
		CardID:      "card_456",
		ClientEmail: "joao.silva@example.com",
		Timestamp:   time.Now(),
	}

	out, err := uc.Execute(context.Background(), in)

	require.Error(t, err)
	assert.Nil(t, out)
	assert.ErrorIs(t, err, apperr.ErrConflict) // maps to HTTP 409

	// No side effects on a duplicate event.
	clientRepo.AssertNotCalled(t, "FindByEmail", mock.Anything, mock.Anything)
	clientRepo.AssertNotCalled(t, "UpdateStatusAndPriority", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	pipefyGW.AssertNotCalled(t, "UpdateCardField", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	eventRepo.AssertExpectations(t)
}
