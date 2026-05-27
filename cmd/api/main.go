package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"skyblock-daily/backend/internal/config"
	"skyblock-daily/backend/internal/hypixel"
	"skyblock-daily/backend/internal/mayor"
	"skyblock-daily/backend/internal/server"
)

func main() {
	cfg := config.Load()
	setupLogger(cfg.Env)

	hypixelClient := hypixel.NewClient(hypixel.ClientOptions{
		BaseURL: cfg.HypixelBaseURL,
		APIKey:  cfg.HypixelAPIKey,
		Timeout: cfg.HypixelTimeout,
	})

	mayorService := mayor.NewService(hypixelClient)

	router := server.NewRouter(server.Dependencies{
		Config:       cfg,
		MayorService: mayorService,
	})

	httpServer := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("starting api server", "port", cfg.Port, "env", cfg.Env)
		serverErrors <- httpServer.ListenAndServe()
	}()

	shutdownSignals := make(chan os.Signal, 1)
	signal.Notify(shutdownSignals, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	case sig := <-shutdownSignals:
		slog.Info("shutdown signal received", "signal", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped")
}

func setupLogger(env string) {
	level := slog.LevelInfo
	if env == "dev" || env == "development" || env == "local" {
		level = slog.LevelDebug
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})
	slog.SetDefault(slog.New(handler))
}
