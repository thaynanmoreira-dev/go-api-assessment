package usecase

import (
	"context"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/repository"
)

func TestGetClientUseCase_Execute(t *testing.T) {
	t.Run("returns the client", func(t *testing.T) {
		repo := new(mockClientRepo)
		uc := NewGetClientUseCase(repo)
		repo.On("FindByID", mock.Anything, int64(1)).
			Return(&entity.Client{ID: 1, Nome: "João", Email: "joao@example.com", Status: entity.StatusAguardando}, nil).Once()

		out, err := uc.Execute(context.Background(), 1)
		require.NoError(t, err)
		assert.Equal(t, int64(1), out.ID)
		assert.Equal(t, "joao@example.com", out.Email)
		repo.AssertExpectations(t)
	})

	t.Run("propagates not found", func(t *testing.T) {
		repo := new(mockClientRepo)
		uc := NewGetClientUseCase(repo)
		repo.On("FindByID", mock.Anything, int64(99)).Return(nil, apperr.ErrNotFound).Once()

		out, err := uc.Execute(context.Background(), 99)
		assert.Nil(t, out)
		assert.ErrorIs(t, err, apperr.ErrNotFound)
	})
}

func TestListClientsUseCase_Execute(t *testing.T) {
	t.Run("applies default limit and maps filters", func(t *testing.T) {
		repo := new(mockClientRepo)
		uc := NewListClientsUseCase(repo)
		repo.On("List", mock.Anything, repository.ClientFilter{
			Status:     entity.StatusAguardando,
			Prioridade: entity.PrioridadeAlta,
			Limit:      defaultListLimit,
			Offset:     0,
		}).Return([]*entity.Client{
			{ID: 1, Email: "a@example.com"},
			{ID: 2, Email: "b@example.com"},
		}, nil).Once()

		out, err := uc.Execute(context.Background(), ListClientsInput{
			Status:     string(entity.StatusAguardando),
			Prioridade: string(entity.PrioridadeAlta),
		})
		require.NoError(t, err)
		assert.Equal(t, 2, out.Count)
		assert.Len(t, out.Clientes, 2)
		assert.Equal(t, defaultListLimit, out.Limit)
		repo.AssertExpectations(t)
	})

	t.Run("clamps limit to the maximum", func(t *testing.T) {
		repo := new(mockClientRepo)
		uc := NewListClientsUseCase(repo)
		repo.On("List", mock.Anything, mock.MatchedBy(func(f repository.ClientFilter) bool {
			return f.Limit == maxListLimit
		})).Return([]*entity.Client{}, nil).Once()

		out, err := uc.Execute(context.Background(), ListClientsInput{Limit: 1000})
		require.NoError(t, err)
		assert.Equal(t, maxListLimit, out.Limit)
		assert.Equal(t, 0, out.Count)
		repo.AssertExpectations(t)
	})
}

func TestUpdateClientUseCase_Execute(t *testing.T) {
	v := validator.New()

	t.Run("updates the profile and syncs the card", func(t *testing.T) {
		repo := new(mockClientRepo)
		pipefy := new(mockPipefyGateway)
		uc := NewUpdateClientUseCase(repo, pipefy, v)
		repo.On("UpdateProfile", mock.Anything, mock.MatchedBy(func(c *entity.Client) bool {
			return c.ID == 1 && c.Nome == "Maria"
		})).Run(func(args mock.Arguments) {
			c := args.Get(1).(*entity.Client)
			c.Email = "maria@example.com"
			c.Status = entity.StatusAguardando
			c.PipefyCardID = "sim_card_abc"
		}).Return(nil).Once()
		pipefy.On("SyncCardProfile", mock.Anything, mock.MatchedBy(func(c *entity.Client) bool {
			return c.PipefyCardID == "sim_card_abc"
		})).Return(nil).Once()

		out, err := uc.Execute(context.Background(), UpdateClientInput{
			ID: 1, Nome: "Maria", TipoSolicitacao: "Atualização", ValorPatrimonio: 100000,
		})
		require.NoError(t, err)
		assert.Equal(t, "Maria", out.Nome)
		assert.Equal(t, "maria@example.com", out.Email)
		repo.AssertExpectations(t)
		pipefy.AssertExpectations(t)
	})

	t.Run("rejects invalid payload without touching repo or pipefy", func(t *testing.T) {
		repo := new(mockClientRepo)
		pipefy := new(mockPipefyGateway)
		uc := NewUpdateClientUseCase(repo, pipefy, v)

		out, err := uc.Execute(context.Background(), UpdateClientInput{ID: 1, Nome: "", ValorPatrimonio: 0})
		assert.Nil(t, out)
		assert.ErrorIs(t, err, apperr.ErrValidation)
		repo.AssertNotCalled(t, "UpdateProfile", mock.Anything, mock.Anything)
		pipefy.AssertNotCalled(t, "SyncCardProfile", mock.Anything, mock.Anything)
	})

	t.Run("propagates not found without syncing", func(t *testing.T) {
		repo := new(mockClientRepo)
		pipefy := new(mockPipefyGateway)
		uc := NewUpdateClientUseCase(repo, pipefy, v)
		repo.On("UpdateProfile", mock.Anything, mock.Anything).Return(apperr.ErrNotFound).Once()

		out, err := uc.Execute(context.Background(), UpdateClientInput{ID: 99, Nome: "X", TipoSolicitacao: "Y", ValorPatrimonio: 1})
		assert.Nil(t, out)
		assert.ErrorIs(t, err, apperr.ErrNotFound)
		pipefy.AssertNotCalled(t, "SyncCardProfile", mock.Anything, mock.Anything)
	})
}

func TestDeleteClientUseCase_Execute(t *testing.T) {
	t.Run("deletes the client and its card", func(t *testing.T) {
		repo := new(mockClientRepo)
		pipefy := new(mockPipefyGateway)
		uc := NewDeleteClientUseCase(repo, pipefy)
		repo.On("FindByID", mock.Anything, int64(1)).
			Return(&entity.Client{ID: 1, PipefyCardID: "sim_card_abc"}, nil).Once()
		repo.On("Delete", mock.Anything, int64(1)).Return(nil).Once()
		pipefy.On("DeleteCard", mock.Anything, "sim_card_abc").Return(nil).Once()

		require.NoError(t, uc.Execute(context.Background(), 1))
		repo.AssertExpectations(t)
		pipefy.AssertExpectations(t)
	})

	t.Run("propagates not found without deleting", func(t *testing.T) {
		repo := new(mockClientRepo)
		pipefy := new(mockPipefyGateway)
		uc := NewDeleteClientUseCase(repo, pipefy)
		repo.On("FindByID", mock.Anything, int64(99)).Return(nil, apperr.ErrNotFound).Once()

		assert.ErrorIs(t, uc.Execute(context.Background(), 99), apperr.ErrNotFound)
		repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
		pipefy.AssertNotCalled(t, "DeleteCard", mock.Anything, mock.Anything)
	})
}
