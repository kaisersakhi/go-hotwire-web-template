// Command app runs the web application.
//
// Usage:
//
//	app serve    run until stopped (default); MODE picks what runs:
//	               all     web server and job workers (default)
//	               web     web server only; jobs are enqueued, not worked
//	               worker  job workers only
//	app migrate  apply database migrations and exit
package main

import (
	"context"
	"database/sql"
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
		if !cfg.RunsWeb() {
			return work(ctx, logger, db)
		}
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

// newQueue returns the River client. With withWorkers false it is
// insert-only: it can enqueue jobs but never works them, and must not be
// started.
func newQueue(logger *slog.Logger, db *bun.DB, withWorkers bool) (*river.Client[*sql.Tx], error) {
	riverCfg := &river.Config{Logger: logger}

	if withWorkers {
		workers := river.NewWorkers()
		jobs.Register(workers, logger)
		riverCfg.Workers = workers
		riverCfg.Queues = map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}}
	}

	queue, err := river.NewClient(database.RiverDriver(db), riverCfg)
	if err != nil {
		return nil, fmt.Errorf("create job queue: %w", err)
	}

	return queue, nil
}

// work runs only the job workers until ctx is canceled.
func work(ctx context.Context, logger *slog.Logger, db *bun.DB) error {
	queue, err := newQueue(logger, db, true)
	if err != nil {
		return err
	}

	if err := queue.Start(ctx); err != nil {
		return fmt.Errorf("start job queue: %w", err)
	}

	logger.Info("working jobs")
	<-ctx.Done()
	logger.Info("shutting down")

	stopCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	return queue.Stop(stopCtx)
}

// serve wires the application together and runs it until ctx is canceled.
// It works jobs too unless MODE is web.
func serve(ctx context.Context, cfg config.Config, logger *slog.Logger, db *bun.DB) error {
	queue, err := newQueue(logger, db, cfg.RunsWorkers())
	if err != nil {
		return err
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

	if cfg.RunsWorkers() {
		if err := queue.Start(ctx); err != nil {
			return fmt.Errorf("start job queue: %w", err)
		}
	}

	serverErr := make(chan error, 1)

	go func() {
		logger.Info("listening", "addr", cfg.Addr, "env", cfg.Env, "mode", cfg.Mode)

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

	err = srv.Shutdown(shutdownCtx)
	if cfg.RunsWorkers() {
		err = errors.Join(err, queue.Stop(shutdownCtx))
	}

	return err
}

func newLogger(cfg config.Config) *slog.Logger {
	if cfg.IsProduction() {
		return slog.New(slog.NewJSONHandler(os.Stdout, nil))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, nil))
}
