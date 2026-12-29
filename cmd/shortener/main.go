package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	_ "net/http/pprof" //nolint: gosec
	"time"

	"github.com/sinitsynes/ya_url_shortener/internal/shortener/config"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/handler"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/handler/healthcheck"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/handler/resource"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/infra/db"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/infra/httpserver"
	in_memory "github.com/sinitsynes/ya_url_shortener/internal/shortener/repository/in_memory"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/repository/postgres"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/service"
	"github.com/sinitsynes/ya_url_shortener/internal/shortener/service/audit"

	"github.com/go-chi/chi/v5"
)

// configureRepo возвращает репозиторий и пингер для работы с БД.
// Пингер это или пул БД, который можно пингануть, или noop для in-memory хранилки.
func configureRepo(ctx context.Context, settings *config.Config) (service.Repository, db.Pinger, error) {
	switch {
	case settings.Database.DSN != "":
		return postgres.NewPostgresStore(ctx, settings.Database)
	case settings.FileStoragePath != "":
		repo, err := in_memory.NewWithFileStorage(settings.FileStoragePath)
		return repo, db.UnavailablePinger{}, err
	default:
		repo, err := in_memory.NewInMemoryStore()
		return repo, db.UnavailablePinger{}, err
	}
}

func run(logger *slog.Logger) error {
	settings, err := config.Load()
	if err != nil {
		return err
	}
	if settings.Audit.URL == "" && settings.Audit.File == "" {
		logger.Error("no audit destination configured")
	}
	ctx := context.Background()
	repository, pinger, err := configureRepo(ctx, settings)
	if err != nil {
		return err
	}
	defer func() { _ = repository.Close() }()

	// аудит
	auditor := audit.NewAuditor()
	timeout := time.Duration(settings.Audit.Timeout) * time.Second

	if settings.Audit.URL != "" {
		urlObserver := audit.NewURLObserver(ctx, settings.Audit.URL, timeout, logger)
		auditor.Subscribe(urlObserver)
	}
	if settings.Audit.File != "" {
		auditor.Subscribe(audit.NewFileObserver(settings.Audit.File, logger))
	}

	// сокращение и хранение URL
	controller := service.NewResourceController(settings.BaseURL, repository)
	rHandler := resource.NewResourceHandler(controller, logger, auditor)
	// хэлсчек БД
	hHandler := healthcheck.NewHandler(pinger, logger)
	baseRouter := handler.NewRouter(logger, settings.SecretKey,
		func(r chi.Router) { healthcheck.RegisterRoutes(r, hHandler) },
		func(r chi.Router) { resource.RegisterRoutes(r, rHandler) },
	)
	server := httpserver.NewServer(settings.ServerAddress, baseRouter)
	logger.Info("server started", "address", settings.ServerAddress)
	// profiler
	if settings.Profiler.Enabled {
		go func() {
			logger.Info("profiler server is listening", "address", settings.Profiler.Addr())
			if profilerErr := settings.Profiler.Server().ListenAndServe(); profilerErr != nil {
				logger.Error("profiler server error", "error", profilerErr)
			}
		}()
	}
	return server.ListenAndServe()
}

func main() {
	logger := config.NewLogger()
	slog.SetDefault(logger)
	if err := run(logger); err != nil && !errors.Is(err, http.ErrServerClosed) {
		panic(err)
	}
}
