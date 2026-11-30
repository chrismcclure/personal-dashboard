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

	"github.com/jackc/pgx/v5/pgxpool"

	"personal-dashboard/internal/config"
	"personal-dashboard/internal/csrf"
	"personal-dashboard/internal/demo"
	"personal-dashboard/internal/migrate"
	"personal-dashboard/internal/store"
	"personal-dashboard/internal/web"
	"personal-dashboard/internal/widget/burndown"
)

// main reads configuration, runs migrations, and shuts down on SIGINT or SIGTERM.
// Implements: CORE-013, DATA-007, DATA-008
// Spec: docs/specs/0001-dashboard-foundation.md
func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	cfg, err := config.FromEnv()
	if err != nil {
		log.Error("configuration invalid", "error", err.Error())
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := connect(ctx, log, cfg.DatabaseURL)
	if err != nil {
		log.Error("database connection failed", "error", config.Redact(err, cfg.DatabaseURL))
		os.Exit(1)
	}
	defer pool.Close()

	if err := migrate.Up(ctx, pool, migrate.Files()); err != nil {
		log.Error("migrations failed", "error", config.Redact(err, cfg.DatabaseURL))
		os.Exit(1)
	}
	log.Info("migrations ready")
	if err := demo.Ensure(ctx, pool, cfg.DemoSeed, seedDate(cfg.Location)); err != nil {
		log.Error("demo initialization failed", "error", config.Redact(err, cfg.DatabaseURL))
		os.Exit(1)
	}
	log.Info("demo initialization ready")

	server := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: (&web.Handler{
			Store:       store.NewPostgres(pool),
			Ping:        pool.Ping,
			CSRF:        csrf.New(cfg.CookieSecure),
			Log:         log,
			DatabaseURL: cfg.DatabaseURL,
			Location:    cfg.Location,
		}).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.HTTPAddr)
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server stopped", "error", err.Error())
			os.Exit(1)
		}
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("shutdown incomplete", "error", err.Error())
			os.Exit(1)
		}
		log.Info("shutdown complete")
	}
}

func seedDate(location *time.Location) burndown.Date {
	if location == nil {
		location = time.UTC
	}
	local := time.Now().In(location)
	return burndown.Date{Year: local.Year(), Month: int(local.Month()), Day: local.Day()}
}

func connect(ctx context.Context, log *slog.Logger, databaseURL string) (*pgxpool.Pool, error) {
	var last error
	for attempt := 1; attempt <= 30; attempt++ {
		cfg, err := pgxpool.ParseConfig(databaseURL)
		if err != nil {
			return nil, err
		}
		cfg.MaxConns = 5
		pool, err := pgxpool.NewWithConfig(ctx, cfg)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err = pool.Ping(pingCtx)
			cancel()
			if err == nil {
				return pool, nil
			}
			pool.Close()
		}
		last = err
		log.Info("waiting for database", "attempt", attempt)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	if last == nil {
		last = errors.New("database did not become ready")
	}
	return nil, last
}
