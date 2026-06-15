package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/Darllowin/subscription-service/docs"
	"github.com/Darllowin/subscription-service/internal/config"
	"github.com/Darllowin/subscription-service/internal/handler"
	"github.com/Darllowin/subscription-service/internal/middleware"
	"github.com/Darllowin/subscription-service/internal/repository"
	"github.com/Darllowin/subscription-service/internal/service"
)

// title Subscription Service API
// version 1.0
// description REST API for aggregating user subscription data
// host localhost:8080
// BasePath /
func main() {
	// Логи пишем в JSON — в Docker так удобнее собирать в лоинг-системы.
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		log.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	// Накатываем миграции при старте — чтобы не забыть.
	if err := runMigrations(cfg.DatabaseURL, cfg.MigrationPath); err != nil {
		log.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	subRepo := repository.NewSubscriptionRepository(pool)
	subSvc := service.NewSubscriptionService(subRepo, log)
	subHnd := handler.NewSubscriptionHandler(subSvc, log)

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logging(log))
	r.Use(middleware.Recoverer(log))
	r.Use(chimiddleware.Timeout(30 * time.Second))

	r.Route("/api/v1/subscriptions", func(r chi.Router) {
		r.Post("/", subHnd.Create)
		r.Get("/", subHnd.List)
		r.Get("/total-cost", subHnd.CalculateTotalCost)
		r.Get("/{id}", subHnd.GetByID)
		r.Put("/{id}", subHnd.Update)
		r.Delete("/{id}", subHnd.Delete)
	})

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("http://localhost:8080/swagger/doc.json"),
	))

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	go func() {
		log.Info("starting server", "addr", cfg.Addr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Ждём сигнал на завершение.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("server forced to shutdown", "error", err)
		os.Exit(1)
	}

	log.Info("server stopped")
}

func runMigrations(databaseURL, migrationPath string) error {
	m, err := migrate.New(migrationPath, databaseURL)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("run migrations: %w", err)
	}

	return nil
}
