//go:build integration

// Integration tests for the pgx repositories against a real PostgreSQL spun up
// with testcontainers. They are guarded by the `integration` build tag so the
// default `go test ./...` (mandatory unit tests) stays Docker-free.
//
// Run with: make test-integration   (requires Docker)
package postgres

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"mundoinvest/internal/domain/apperr"
	"mundoinvest/internal/domain/entity"
	"mundoinvest/internal/domain/repository"
)

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	migrationPath, err := filepath.Abs(filepath.Join("..", "migrations", "001_init.sql"))
	if err != nil {
		panic("resolve migration path: " + err.Error())
	}

	container, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithInitScripts(migrationPath),
		tcpostgres.WithDatabase("mundoinvest"),
		tcpostgres.WithUsername("user"),
		tcpostgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(60*time.Second),
		),
	)
	if err != nil {
		panic("start postgres container: " + err.Error())
	}

	connStr, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		panic("connection string: " + err.Error())
	}

	testPool, err = pgxpool.New(ctx, connStr)
	if err != nil {
		panic("create pool: " + err.Error())
	}

	code := m.Run()

	testPool.Close()
	_ = container.Terminate(ctx)
	os.Exit(code)
}

// resetTables clears state so each test starts from a clean slate.
func resetTables(t *testing.T) {
	t.Helper()
	_, err := testPool.Exec(context.Background(), "TRUNCATE clients, webhook_events RESTART IDENTITY CASCADE")
	require.NoError(t, err)
}

func TestClientRepo_Integration(t *testing.T) {
	resetTables(t)
	ctx := context.Background()
	repo := NewClientRepo(testPool)

	c := &entity.Client{
		Nome:            "João Silva",
		Email:           "joao@example.com",
		TipoSolicitacao: "Cadastro",
		ValorPatrimonio: 250000,
		Status:          entity.StatusAguardando,
	}

	// Create populates id and timestamps from the database.
	require.NoError(t, repo.Create(ctx, c))
	assert.NotZero(t, c.ID)
	assert.False(t, c.CreatedAt.IsZero())

	// Duplicate email maps to apperr.ErrConflict (SQLSTATE 23505).
	dup := &entity.Client{Nome: "X", Email: "joao@example.com", TipoSolicitacao: "Y", ValorPatrimonio: 1, Status: entity.StatusAguardando}
	assert.ErrorIs(t, repo.Create(ctx, dup), apperr.ErrConflict)

	// FindByEmail round-trips all fields, including NUMERIC -> float64.
	found, err := repo.FindByEmail(ctx, "joao@example.com")
	require.NoError(t, err)
	assert.Equal(t, c.ID, found.ID)
	assert.Equal(t, 250000.0, found.ValorPatrimonio)
	assert.Equal(t, entity.StatusAguardando, found.Status)

	// Missing email maps to apperr.ErrNotFound (pgx.ErrNoRows).
	_, err = repo.FindByEmail(ctx, "missing@example.com")
	assert.ErrorIs(t, err, apperr.ErrNotFound)

	// UpdatePipefyCardID persists the card id.
	require.NoError(t, repo.UpdatePipefyCardID(ctx, c.ID, "sim_card_abc"))
	found, err = repo.FindByEmail(ctx, "joao@example.com")
	require.NoError(t, err)
	assert.Equal(t, "sim_card_abc", found.PipefyCardID)

	// UpdateStatusAndPriority persists status + priority.
	require.NoError(t, repo.UpdateStatusAndPriority(ctx, "joao@example.com", entity.StatusProcessado, entity.PrioridadeAlta))
	found, err = repo.FindByEmail(ctx, "joao@example.com")
	require.NoError(t, err)
	assert.Equal(t, entity.StatusProcessado, found.Status)
	assert.Equal(t, entity.PrioridadeAlta, found.Prioridade)

	// Updating a non-existent client maps to apperr.ErrNotFound.
	err = repo.UpdateStatusAndPriority(ctx, "missing@example.com", entity.StatusProcessado, entity.PrioridadeNormal)
	assert.ErrorIs(t, err, apperr.ErrNotFound)
}

func TestEventRepo_Integration(t *testing.T) {
	resetTables(t)
	ctx := context.Background()
	repo := NewEventRepo(testPool)

	exists, err := repo.ExistsByEventID(ctx, "evt_1")
	require.NoError(t, err)
	assert.False(t, exists)

	ev := &entity.WebhookEvent{EventID: "evt_1", CardID: "card_1", ClientEmail: "joao@example.com", Timestamp: time.Now().UTC()}
	require.NoError(t, repo.Create(ctx, ev))
	assert.NotZero(t, ev.ID)
	assert.False(t, ev.ProcessedAt.IsZero())

	exists, err = repo.ExistsByEventID(ctx, "evt_1")
	require.NoError(t, err)
	assert.True(t, exists)

	// Duplicate event_id maps to apperr.ErrConflict, preserving idempotency.
	dup := &entity.WebhookEvent{EventID: "evt_1", CardID: "card_2", ClientEmail: "x@example.com", Timestamp: time.Now().UTC()}
	assert.ErrorIs(t, repo.Create(ctx, dup), apperr.ErrConflict)
}

func TestClientRepo_CRUD_Integration(t *testing.T) {
	resetTables(t)
	ctx := context.Background()
	repo := NewClientRepo(testPool)

	c1 := &entity.Client{Nome: "Alta", Email: "alta@example.com", TipoSolicitacao: "X", ValorPatrimonio: 300000, Status: entity.StatusAguardando}
	c2 := &entity.Client{Nome: "Normal", Email: "normal@example.com", TipoSolicitacao: "X", ValorPatrimonio: 100000, Status: entity.StatusAguardando}
	require.NoError(t, repo.Create(ctx, c1))
	require.NoError(t, repo.Create(ctx, c2))

	// FindByID
	got, err := repo.FindByID(ctx, c1.ID)
	require.NoError(t, err)
	assert.Equal(t, "alta@example.com", got.Email)
	_, err = repo.FindByID(ctx, 999999)
	assert.ErrorIs(t, err, apperr.ErrNotFound)

	// List all
	all, err := repo.List(ctx, repository.ClientFilter{Limit: 10})
	require.NoError(t, err)
	assert.Len(t, all, 2)

	// List filtered by status
	require.NoError(t, repo.UpdateStatusAndPriority(ctx, c1.Email, entity.StatusProcessado, entity.PrioridadeAlta))
	processed, err := repo.List(ctx, repository.ClientFilter{Status: entity.StatusProcessado, Limit: 10})
	require.NoError(t, err)
	require.Len(t, processed, 1)
	assert.Equal(t, c1.ID, processed[0].ID)

	// Pagination
	page, err := repo.List(ctx, repository.ClientFilter{Limit: 1, Offset: 0})
	require.NoError(t, err)
	assert.Len(t, page, 1)

	// UpdateProfile refreshes the struct from the database (RETURNING)
	upd := &entity.Client{ID: c2.ID, Nome: "Normal Updated", TipoSolicitacao: "Y", ValorPatrimonio: 150000}
	require.NoError(t, repo.UpdateProfile(ctx, upd))
	assert.Equal(t, "normal@example.com", upd.Email)
	got2, err := repo.FindByID(ctx, c2.ID)
	require.NoError(t, err)
	assert.Equal(t, "Normal Updated", got2.Nome)
	assert.Equal(t, 150000.0, got2.ValorPatrimonio)
	assert.ErrorIs(t, repo.UpdateProfile(ctx, &entity.Client{ID: 999999, Nome: "X", TipoSolicitacao: "Y", ValorPatrimonio: 1}), apperr.ErrNotFound)

	// Delete
	require.NoError(t, repo.Delete(ctx, c1.ID))
	_, err = repo.FindByID(ctx, c1.ID)
	assert.ErrorIs(t, err, apperr.ErrNotFound)
	assert.ErrorIs(t, repo.Delete(ctx, 999999), apperr.ErrNotFound)
}
