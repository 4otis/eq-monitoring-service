package app

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/4otis/eq-parsing-service/config"

	_ "github.com/4otis/eq-parsing-service/docs"
	"github.com/4otis/eq-parsing-service/internal/adapter/repo/postgres"
	"github.com/4otis/eq-parsing-service/internal/cases"
	httphandler "github.com/4otis/eq-parsing-service/internal/handler/http"
	"github.com/4otis/eq-parsing-service/pkg/logger"
	"github.com/go-chi/chi"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"

	"go.uber.org/zap"
)

type App struct {
	config     *config.Config
	logger     *zap.Logger
	httpServer *http.Server
	dbPool     *pgxpool.Pool
	// storageWorker *storageWorker
}

func New(cfg *config.Config) (*App, error) {
	zapLogger, err := logger.NewDevelopment(cfg.LogLevel)
	if err != nil {
		return nil, err
	}

	app := &App{
		config: cfg,
		logger: zapLogger,
	}

	if err := app.initDB(); err != nil {
		return nil, err
	}

	if err := app.initUseCasesAndHandlers(); err != nil {
		return nil, err
	}

	if err := app.initStorageWorker(); err != nil {
		return nil, err
	}

	return app, nil
}

func (a *App) initDB() error {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, a.config.DBURL)
	if err != nil {
		return err
	}
	a.dbPool = pool

	if err := pool.Ping(ctx); err != nil {
		return err
	}

	a.logger.Info("Database connected successfully")
	return nil
}

func (a *App) initStorageWorker() error {
	// webhookRepo := postgres.NewWebhookRepo(a.dbPool)

	// a.webhookWorker = worker.NewWebhookWorker(
	// 	a.logger,
	// 	webhookRepo,
	// 	a.redisClient,
	// 	a.config.WebhookURL,
	// 	a.config.MaxRetries,
	// 	a.config.RetryDelaySeconds,
	// )

	return nil
}

func (a *App) initUseCasesAndHandlers() error {
	equipmentRepo := postgres.NewEquipmentRepo(a.dbPool)

	equimpentUseCase := cases.NewEquipmentUseCase(
		equipmentRepo,
		a.logger,
	)

	httpEquipmentHandler := httphandler.NewEquipmentHandler(
		a.logger,
		a.dbPool,
		equimpentUseCase,
	)

	r := chi.NewRouter()

	r.Use(logger.Log(a.logger))

	r.Get("/api/v1/equipment", httpEquipmentHandler.GetWithPagination)

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	a.httpServer = &http.Server{
		Addr:    ":" + a.config.HTTPPort,
		Handler: r,
	}

	return nil
}

func (a *App) respondWithError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	errorResponse := map[string]interface{}{
		"error":   http.StatusText(code),
		"message": message,
	}

	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		a.logger.Error("failed to encode error response", zap.Error(err))
	}
}

func (a *App) Run() error {
	// ctx := context.Background()
	// a.webhookWorker.Start(ctx)

	go func() {
		a.logger.Info("Starting HTTP server",
			zap.String("port", a.config.HTTPPort),
			zap.String("env", a.config.LogLevel))

		if err := a.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.logger.Fatal("HTTP server error", zap.Error(err))
		}
	}()

	return nil
}

func (a *App) Stop() {
	a.logger.Info("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.httpServer.Shutdown(ctx); err != nil {
		a.logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	// if a.webhookWorker != nil {
	// 	a.webhookWorker.Stop()
	// }

	if a.dbPool != nil {
		a.dbPool.Close()
		a.logger.Info("Database connection closed")
	}

	a.logger.Sync()
	a.logger.Info("Servers stopped gracefully")
}
