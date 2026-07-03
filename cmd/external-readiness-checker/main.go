package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/keszi000/external-readiness-checker/internal/config"
	"github.com/keszi000/external-readiness-checker/internal/healthcheck"
	"github.com/keszi000/external-readiness-checker/internal/logging"
	"github.com/keszi000/external-readiness-checker/internal/middleware"
	"github.com/keszi000/external-readiness-checker/internal/server"
)

func main() {
	configPath := flag.String("config", "/config/config.yaml", "path to the YAML configuration file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		logger := logging.New(config.LoggingConfig{Format: "json", Level: "info"})
		logger.Error("config_load_failed", logging.Fields{"error": err.Error()})
		os.Exit(1)
	}

	logger := logging.New(cfg.Logging)
	registry := middleware.NewRegistry()

	checks := make([]healthcheck.HealthCheck, 0, len(cfg.Targets))
	targetNames := make([]string, 0, len(cfg.Targets))
	for _, target := range cfg.Targets {
		chain, err := registry.BuildChain(target.Middleware)
		if err != nil {
			logger.Error("middleware_build_failed", logging.Fields{
				"target": target.Name,
				"error":  err.Error(),
			})
			os.Exit(1)
		}

		checks = append(checks, healthcheck.NewHTTPHealthCheck(target, chain, logger, cfg.Logging))
		targetNames = append(targetNames, target.Name)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	for _, check := range checks {
		go check.Start(ctx)
	}

	logger.Info("application_started", logging.Fields{
		"listen":  cfg.Server.Listen,
		"targets": targetNames,
	})

	httpServer := server.New(cfg.Server, cfg.Logging, checks, logger)
	if err := httpServer.Run(ctx); err != nil {
		logger.Error("server_failed", logging.Fields{"error": err.Error()})
		os.Exit(1)
	}

	logger.Info("application_stopped", nil)
}
