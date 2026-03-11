package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"sync"
	"syscall"

	"go.uber.org/zap"

	"pilq/internal/config"
	waitlisthandler "pilq/internal/handler/waitlist"
	"pilq/internal/server"
	waitlistservice "pilq/internal/service/waitlist"
	waitliststorage "pilq/internal/storage/waitlist"
	"pilq/pkg/clients/pgsql"
	resendclient "pilq/pkg/clients/resend"
	"pilq/pkg/logger"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load("PILQ")
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	l, err := logger.New(cfg.Log, cfg.App, cfg.Env)
	if err != nil {
		return fmt.Errorf("creating logger: %w", err)
	}
	defer l.Sync()

	ctx = logger.WithLogger(ctx, l)

	pool, err := pgsql.NewPool(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("connecting to db: %w", err)
	}
	defer pool.Close()

	l.Info("db connected", zap.String("host", cfg.DB.Host))

	var wg sync.WaitGroup

	resend := resendclient.NewClient(cfg.Resend)
	wlStorage := waitliststorage.NewStorage(pool)
	wlService := waitlistservice.NewService(wlStorage, resend, &wg)
	wlHandler := waitlisthandler.NewHandler(wlService)

	app := server.New(cfg, server.Handlers{
		Waitlist: wlHandler,
	})

	go func() {
		if err := app.Listen(cfg.HTTP.Addr()); err != nil {
			l.Error("server error", zap.Error(err))
		}
	}()

	l.Info("server started", zap.String("addr", cfg.HTTP.Addr()))

	<-ctx.Done()

	l.Info("shutting down")

	if err := app.Shutdown(); err != nil {
		return fmt.Errorf("shutting down server: %w", err)
	}

	wg.Wait()

	return nil
}
