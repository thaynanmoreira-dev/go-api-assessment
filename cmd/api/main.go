// Command api is the entrypoint: it loads configuration, wires dependencies
// manually (composition root) and starts the HTTP server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"mundoinvest/internal/infrastructure/database/postgres"
	"mundoinvest/internal/infrastructure/pipefy"
	httpiface "mundoinvest/internal/interfaces/http"
	"mundoinvest/internal/interfaces/http/handler"
	"mundoinvest/internal/usecase"
)

func main() {
	// Best-effort .env loading; real env vars take precedence.
	_ = godotenv.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	databaseURL := getenv("DATABASE_URL", "postgres://user:password@localhost:5432/mundoinvest?sslmode=disable")
	serverPort := getenv("SERVER_PORT", "8080")
	pipeID := getenv("PIPEFY_PIPE_ID", "PIPE_ID_PLACEHOLDER")
	appEnv := getenv("APP_ENV", "development")

	if appEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		logger.Error("failed to create database pool", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		logger.Error("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}

	// Manual dependency injection (composition root).
	clientRepo := postgres.NewClientRepo(pool)
	eventRepo := postgres.NewEventRepo(pool)
	pipefyClient := pipefy.NewSimulatedClient(pipeID, logger, appEnv != "production")
	validate := validator.New()

	createClientUC := usecase.NewCreateClientUseCase(clientRepo, pipefyClient, validate)
	listClientsUC := usecase.NewListClientsUseCase(clientRepo)
	getClientUC := usecase.NewGetClientUseCase(clientRepo)
	updateClientUC := usecase.NewUpdateClientUseCase(clientRepo, pipefyClient, validate)
	deleteClientUC := usecase.NewDeleteClientUseCase(clientRepo, pipefyClient)
	processWebhookUC := usecase.NewProcessWebhookUseCase(clientRepo, eventRepo, pipefyClient, validate)

	clientHandler := handler.NewClientHandler(createClientUC, listClientsUC, getClientUC, updateClientUC, deleteClientUC)
	webhookHandler := handler.NewWebhookHandler(processWebhookUC)

	router := httpiface.NewRouter(clientHandler, webhookHandler)

	addr := ":" + serverPort
	srv := &http.Server{Addr: addr, Handler: router}

	// Run the server in the background so main can wait for shutdown signals.
	go func() {
		logger.Info("starting server", slog.String("addr", addr), slog.String("app_env", appEnv))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	// On SIGINT/SIGTERM (e.g. `docker stop`), drain in-flight requests before exiting.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
	}
	logger.Info("server stopped")
}

// getenv returns the value of the env var or a fallback when unset/empty.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
