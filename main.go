package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pt/core/auth"
	"pt/core/config"
	"pt/core/httpx"
	"pt/core/logger"
	"pt/db"
)

func main() {
	if err := run(); err != nil {
		logger.Error("exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// "server migrate [goose command]" runs migrations and exits; no
	// arguments starts the API server.
	migrate := len(os.Args) > 1
	if migrate && os.Args[1] != "migrate" {
		return fmt.Errorf("unknown command %q (want: migrate)", os.Args[1])
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger.Init(logger.Options{
		Level: logger.ParseLevel(cfg.LogLevel),
		JSON:  cfg.IsProduction(),
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := db.Connect(ctx, cfg.DatabaseURL); err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer db.Main.Close()
	logger.Success("connected to database")

	if migrate {
		if err := db.Migrate(ctx, os.Args[2:]); err != nil {
			return err
		}
		logger.Success("migrations done")
		return nil
	}

	if err := auth.InitAuth0(ctx, cfg.Auth0Domain, cfg.Auth0Audience); err != nil {
		return err
	}
	logger.Success("auth: Auth0 tokens", "domain", cfg.Auth0Domain, "audience", cfg.Auth0Audience)
	var router = GetMainRoutes()
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.RequestLogger(httpx.Recover(router)),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Success("server listening", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	logger.Success("server stopped cleanly")
	return nil
}
