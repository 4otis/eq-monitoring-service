package app

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"sync"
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
	config               *config.Config
	logger               *zap.Logger
	httpServer           *http.Server
	dbPool               *pgxpool.Pool
	scannersWorkerPool   *cases.WorkerPool
	processorsWorkerPool *cases.WorkerPool
	scannersInputCh      chan cases.Task
	cancelScan           context.CancelFunc
	scanWG               sync.WaitGroup

	equipmentUseCase cases.EquipmentUseCase
	storageUseCase   cases.StorageUseCase
	reportUseCase    cases.ReportUseCase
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

	if err := app.initWorkerPools(); err != nil {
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

func (a *App) initWorkerPools() error {
	sWC, err := strconv.Atoi(a.config.ScannersWorkerCnt)
	if err != nil {
		return fmt.Errorf("failed to Atoi scanners worker cnt: %w", err)
	}

	sBuf, err := strconv.Atoi(a.config.ScannersBufferSize)
	if err != nil {
		return fmt.Errorf("failed to Atoi scanners buffer size: %w", err)
	}

	pWC, err := strconv.Atoi(a.config.ProcessorsWorkerCnt)
	if err != nil {
		return fmt.Errorf("failed to Atoi processors worker cnt: %w", err)
	}

	pBuf, err := strconv.Atoi(a.config.ProcessorsBufferSize)
	if err != nil {
		return fmt.Errorf("failed to Atoi processors buffer size: %w", err)
	}

	a.scannersInputCh = make(chan cases.Task, sBuf)
	pInputCh := make(chan cases.Task, pBuf) // equals sOutputCh
	pOutputCh := make(chan cases.Task, pBuf)

	a.scannersWorkerPool = cases.NewWorkerPool("scanners pool", sWC, a.scannersInputCh, pInputCh, a.logger)
	a.processorsWorkerPool = cases.NewWorkerPool("processors pool", pWC, pInputCh, pOutputCh, a.logger)

	return nil
}

func (a *App) initUseCasesAndHandlers() error {
	equipmentRepo := postgres.NewEquipmentRepo(a.dbPool)

	a.equipmentUseCase = cases.NewEquipmentUseCase(
		equipmentRepo,
		a.logger,
	)

	fileRepo := postgres.NewFileRepo(a.dbPool)

	a.storageUseCase = cases.NewStorageUseCase(
		fileRepo,
		a.logger,
	)

	a.reportUseCase = cases.NewReportUseCase(
		equipmentRepo,
		a.logger,
		a.config.OutputDir,
	)

	httpEquipmentHandler := httphandler.NewEquipmentHandler(
		a.logger,
		a.dbPool,
		a.equipmentUseCase,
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

func (a *App) Run() error {
	ctx := context.Background()

	a.scannersWorkerPool.Start(ctx)
	a.processorsWorkerPool.Start(ctx)

	ctx, a.cancelScan = context.WithCancel(context.Background())
	a.scanWG.Add(1)
	go func() {
		defer a.scanWG.Done()
		err := cases.ScanTSVDirWithTicker(ctx,
			a.scannersInputCh,
			a.config.InputDir,
			a.storageUseCase,
			a.equipmentUseCase,
			a.reportUseCase,
		)

		if err != nil {
			a.logger.Fatal("scan TSV directory error", zap.Error(err))
		}
	}()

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

	a.cancelScan()
	a.scanWG.Wait()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := a.httpServer.Shutdown(ctx); err != nil {
		a.logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	if a.scannersWorkerPool != nil {
		a.scannersWorkerPool.Stop()
	}

	if a.processorsWorkerPool != nil {
		a.processorsWorkerPool.Stop()
	}

	if a.dbPool != nil {
		a.dbPool.Close()
		a.logger.Info("Database connection closed")
	}

	a.logger.Sync()
	a.logger.Info("Servers stopped gracefully")
}
