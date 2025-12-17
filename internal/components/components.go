package components

import (
	"context"
	"effective-test/internal/api"
	"effective-test/internal/config"
	"effective-test/internal/service"
	"effective-test/internal/storage"
	"effective-test/pkg/logger"
	"fmt"
	"log/slog"
	"os"
	"time"
)

type Components struct {
	logger     *slog.Logger
	HttpServer *api.Server
	Postgres   *storage.Postgres
}

func InitComponents(ctx context.Context, cfg *config.Config, logger *slog.Logger) (*Components, error) {
	logger.Info("Initializing Postgres")

	postgres, err := storage.NewPostgres(ctx, cfg, logger)
	if err != nil {
		logger.Error("Failed to init postgres",
			slog.Any("error", err),
		)
		return nil, fmt.Errorf("failed to init postgres: %w", err)
	}

	logger.Info("Initialized Postgres")
	srv := service.NewService(postgres.Repository, logger)

	httpServer := api.NewServer(cfg, logger, srv)
	logger.Info("Initialized server")

	return &Components{
		logger:     logger,
		HttpServer: httpServer,
		Postgres:   postgres,
	}, nil
}

func SetupLogger(env string) *slog.Logger {
	switch env {
	case "local":
		return logger.SetupPrettySlog()
	case "dev":
		return slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelDebug,
			}),
		)
	case "prod":
		return slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelInfo,
			}),
		)
	default:
		return slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
				Level: slog.LevelInfo,
			}),
		)
	}
}

func (c *Components) ShutdownAll() {
	start := time.Now()
	c.logger.Info("Завершение работы компонентов началось")

	c.Postgres.Pool.Close()

	c.logger.Info("Все компоненты успешно завершили работу", "latency", time.Since(start))
}
