package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"workstation-agent/internal/app"
	"workstation-agent/internal/config"
	"workstation-agent/internal/logging"
)

func main() {
	configPath := flag.String("config", "/etc/workstation-agent/config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	logger := logging.New(cfg.Agent.LogLevel)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := app.Run(ctx, cfg, logger); err != nil {
		logger.Error("agent terminated with error", "error", err)
		os.Exit(1)
	}
}
