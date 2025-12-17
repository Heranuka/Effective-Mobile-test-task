package api

import (
	"context"
	_ "effective-test/cmd/app/docs"
	"effective-test/internal/api/handlers"
	"effective-test/internal/config"
	"effective-test/internal/service"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"log/slog"
	"net/http"
	"time"
)

type Server struct {
	logger *slog.Logger
	server *gin.Engine
	cfg    config.Config
}

func NewServer(cfg *config.Config, logger *slog.Logger, svc service.SubService) *Server {
	h := handlers.NewHandler(svc, logger)
	r := InitRouter(h, logger)

	return &Server{
		logger: logger,
		server: r,
		cfg:    *cfg,
	}
}

func InitRouter(h *handlers.Handler, logger *slog.Logger) *gin.Engine {
	r := gin.New()

	r.Use(LoggerMiddleware(logger))
	r.Use(gin.Recovery())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")
	{
		subs := api.Group("/subscriptions")
		{
			subs.POST("", h.CreateSubscription)
			subs.GET("", h.ListSubscriptions)
			subs.GET("/:id", h.GetSubscription)
			subs.PUT("/:id", h.UpdateSubscription)
			subs.DELETE("/:id", h.DeleteSubscription)
		}
		api.GET("/subscriptions/summary", h.SumByPeriod)
	}

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	return r
}

func LoggerMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Обработка запроса
		c.Next()

		// Логирование после обработки
		duration := time.Since(startTime)
		logger.Info("request processed",
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", c.Writer.Status()),
			slog.Int64("duration_ms", duration.Milliseconds()),
			slog.String("client_ip", c.ClientIP()),
		)
	}
}

func (s *Server) Run(ctx context.Context) error {
	errChan := make(chan error, 1)
	srv := &http.Server{
		Addr:    ":" + s.cfg.Http.Port,
		Handler: s.server,
	}

	go func() {
		s.logger.Info("Starting listening",
			slog.String("port", s.cfg.Http.Port),
		)
		err := srv.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.logger.Error("Server failed to start",
				slog.Any("error", err),
			)
			errChan <- fmt.Errorf("ListenAndServe error: %w", err)
		} else {
			errChan <- nil
		}
	}()

	select {
	case <-ctx.Done():
		s.logger.Info("Shutting down the server",
			slog.String("reason", ctx.Err().Error()),
		)
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			s.logger.Error("Server forced to shutdown",
				slog.Any("error", err),
			)
			return err
		}
		s.logger.Info("Server stopped gracefully")
		return nil

	case err := <-errChan:
		if err != nil {
			s.logger.Error("HttpServer failed",
				slog.Any("error", err),
			)
			return err
		}
		s.logger.Info("HttpServer stopped gracefully (without external signal)")
		return nil
	}
}
