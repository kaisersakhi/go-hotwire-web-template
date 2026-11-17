// Command app runs the web application.
//
// Usage:
//
//	app serve    start the web server and job workers (default)
//	app migrate  apply database migrations and exit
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
	"time"

	"github.com/riverqueue/river"
	"github.com/uptrace/bun"

	"example.com/app/internal/auth"
	"example.com/app/internal/config"
	"example.com/app/internal/database"
	"example.com/app/internal/jobs"
	"example.com/app/internal/posts"
	"example.com/app/internal/web"
	"example.com/app/internal/web/session"
)

const shutdownTimeout = 15 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	cfg, err := config.Load()

	if err != nil {
		return err
	}

	logger := newLogger(cfg)

	db, err := database.Open(ctx, cfg.DatabaseURL)

	if err != nil {
		return err
	}

	defer db.Close()

	command := "serve"

	if len(args) > 0 {
		command = args[0]
	}

	switch command {
	case "serve":
		return serve(ctx, cfg, logger, db)
	case "migrate":
		if err := database.Migrate(ctx, db); err != nil {
			return err
		}
		logger.Info("migrations applied")
		return nil
	default:
		return fmt.Errorf("unknown command %q (want serve or migrate)", command)
	}
}

// serve wires the application together and runs it until ctx is canceled.
func serve(ctx context.Context, cfg config.Config, logger *slog.Logger, db *bun.DB) error {
	workers := river.NewWorkers()

	jobs.Register(workers, logger)
	queue, err := river.NewClient(database.RiverDriver(db), &river.Config{
		Logger:  logger,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers: workers,
	})

	if err != nil {
		return fmt.Errorf("create job queue: %w", err)
	}

	users := auth.NewService(db)

	handler := web.NewRouter(web.Deps{
		Logger:   logger,
		Sessions: session.New(database.SessionStore(db), cfg.SessionLifetime, cfg.IsProduction()),
		Users:    users,
		Posts:    posts.NewService(db, queue),
	})

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := queue.Start(ctx); err != nil {
		return fmt.Errorf("start job queue: %w", err)
	}

	serverErr := make(chan error, 1)

	go func() {
		logger.Info("listening", "addr", cfg.Addr, "env", cfg.Env)

		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
	case <-ctx.Done():
		logger.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	return errors.Join(srv.Shutdown(shutdownCtx), queue.Stop(shutdownCtx))
}

func newLogger(cfg config.Config) *slog.Logger {
	if cfg.IsProduction() {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}
