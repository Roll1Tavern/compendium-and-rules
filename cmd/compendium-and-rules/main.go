package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"github.com/Roll1Tavern/compendium-and-rules/internal/config"
	"github.com/Roll1Tavern/compendium-and-rules/internal/router"
	"github.com/Roll1Tavern/compendium-and-rules/internal/server"
)

func main() {
	level, levelErr := config.ParseLogLevel(os.Getenv("LOG_LEVEL"))
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
	if levelErr != nil {
		slog.Warn("falling back to info log level", "error", levelErr)
	}

	cfg, err := config.LoadFromEnv()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	if os.Getenv(gin.EnvGinMode) == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.Info("compendium-and-rules listening", "address", cfg.Address())
	if err := server.Run(ctx, server.New(cfg.Address(), router.New())); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
	slog.Info("compendium-and-rules stopped")
}
