package usecase

import (
	"context"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"mundoinvest/internal/domain/entity"
)

// Test 1 (SPEC §11): creating a client with a valid payload persists it,
// creates the Pipefy card and assigns the returned card id.
func TestCreateClientUseCase_Execute_ValidPayload(t *testing.T) {
	clientRepo := new(mockClientRepo)
	pipefyGW := new(mockPipefyGateway)
	uc := NewCreateClientUseCase(clientRepo, pipefyGW, validator.New())

	const wantCardID = "sim_card_000000001"

	// Create persists the client and assigns the DB id (simulating RETURNING id).
	clientRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.Client")).
		Run(func(args mock.Arguments) {
			args.Get(1).(*entity.Client).ID = 1
		}).Return(nil).Once()

	pipefyGW.On("CreateCard", mock.Anything, mock.AnythingOfType("*entity.Client")).
		Return(wantCardID, nil).Once()

	clientRepo.On("UpdatePipefyCardID", mock.Anything, int64(1), wantCardID).
		Return(nil).Once()

	in := CreateClientInput{
		Nome:            "João Silva",
		Email:           "joao.silva@example.com",
		TipoSolicitacao: "Atualização cadastral",
		ValorPatrimonio: 250000,
	}

	out, err := uc.Execute(context.Background(), in)

	require.NoError(t, err)
	require.NotNil(t, out)
	assert.Equal(t, int64(1), out.ID)
	assert.Equal(t, in.Email, out.Email)
	assert.Equal(t, string(entity.StatusAguardando), out.Status) // "Aguardando Análise"
	assert.Equal(t, wantCardID, out.PipefyCardID)

	// ClientRepository.Create called once, PipefyClient.CreateCard called once.
	clientRepo.AssertNumberOfCalls(t, "Create", 1)
	pipefyGW.AssertNumberOfCalls(t, "CreateCard", 1)
	clientRepo.AssertExpectations(t)
	pipefyGW.AssertExpectations(t)
}
