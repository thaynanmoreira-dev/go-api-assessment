package usecase

import (
	"context"

	"github.com/stretchr/testify/mock"

	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/gateway"
	"mundoinvest/internal/domain/repository"
)

// Compile-time checks: the mocks must satisfy the domain ports used by the use cases.
var (
	_ repository.ClientRepository = (*mockClientRepo)(nil)
	_ repository.EventRepository  = (*mockEventRepo)(nil)
	_ gateway.PipefyGateway       = (*mockPipefyGateway)(nil)
)

// mockClientRepo is a testify mock of repository.ClientRepository.
type mockClientRepo struct {
	mock.Mock
}

func (m *mockClientRepo) Create(ctx context.Context, client *entity.Client) error {
	return m.Called(ctx, client).Error(0)
}

func (m *mockClientRepo) FindByEmail(ctx context.Context, email string) (*entity.Client, error) {
	args := m.Called(ctx, email)
	c, _ := args.Get(0).(*entity.Client)
	return c, args.Error(1)
}

func (m *mockClientRepo) UpdateStatusAndPriority(ctx context.Context, email string, status entity.ClientStatus, priority entity.ClientPriority) error {
	return m.Called(ctx, email, status, priority).Error(0)
}

func (m *mockClientRepo) FindByID(ctx context.Context, id int64) (*entity.Client, error) {
	args := m.Called(ctx, id)
	c, _ := args.Get(0).(*entity.Client)
	return c, args.Error(1)
}

func (m *mockClientRepo) List(ctx context.Context, filter repository.ClientFilter) ([]*entity.Client, error) {
	args := m.Called(ctx, filter)
	cs, _ := args.Get(0).([]*entity.Client)
	return cs, args.Error(1)
}

func (m *mockClientRepo) UpdatePipefyCardID(ctx context.Context, id int64, cardID string) error {
	return m.Called(ctx, id, cardID).Error(0)
}

func (m *mockClientRepo) UpdateProfile(ctx context.Context, client *entity.Client) error {
	return m.Called(ctx, client).Error(0)
}

func (m *mockClientRepo) Delete(ctx context.Context, id int64) error {
	return m.Called(ctx, id).Error(0)
}

// mockEventRepo is a testify mock of repository.EventRepository.
type mockEventRepo struct {
	mock.Mock
}

func (m *mockEventRepo) ExistsByEventID(ctx context.Context, eventID string) (bool, error) {
	args := m.Called(ctx, eventID)
	return args.Bool(0), args.Error(1)
}

func (m *mockEventRepo) Create(ctx context.Context, event *entity.WebhookEvent) error {
	return m.Called(ctx, event).Error(0)
}

// mockPipefyGateway is a testify mock of gateway.PipefyGateway.
type mockPipefyGateway struct {
	mock.Mock
}

func (m *mockPipefyGateway) CreateCard(ctx context.Context, client *entity.Client) (string, error) {
	args := m.Called(ctx, client)
	return args.String(0), args.Error(1)
}

func (m *mockPipefyGateway) UpdateCardField(ctx context.Context, cardID, fieldID, value string) error {
	return m.Called(ctx, cardID, fieldID, value).Error(0)
}

func (m *mockPipefyGateway) SyncCardProfile(ctx context.Context, client *entity.Client) error {
	return m.Called(ctx, client).Error(0)
}

func (m *mockPipefyGateway) DeleteCard(ctx context.Context, cardID string) error {
	return m.Called(ctx, cardID).Error(0)
}
