package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ibra172/information-exchange-service/internal/config"
	"github.com/ibra172/information-exchange-service/internal/middleware"
	"github.com/ibra172/information-exchange-service/internal/threat"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

// run загружает настройки, проверяет соединение с БД и связывает слои приложения.
// При SIGINT или SIGTERM HTTP-сервер получает время на завершение активных запросов,
// после чего закрывается пул подключений PostgreSQL.
func run(logger *slog.Logger) error {
	cfg, err := config.New()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	startupCtx, cancel := context.WithTimeout(ctx, cfg.PostgresConnectTimeout)
	defer cancel()
	pool, err := pgxpool.New(startupCtx, cfg.DatabaseURL())
	if err != nil {
		return fmt.Errorf("configure database: %w", err)
	}
	defer pool.Close()
	if err := pool.Ping(startupCtx); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	repository := threat.NewPostgresRepository(pool, cfg.PostgresQueryTimeout)
	handler := threat.NewHandler(threat.NewService(repository)).Routes()
	addr := cfg.Port
	server := &http.Server{
		Addr:              addr,
		Handler:           middleware.RequestID(logger)(middleware.Logging(middleware.Panic(handler))),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("server listening", "address", addr)
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}
		return nil
	}
}
