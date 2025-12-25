package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"wow-service/internal/config"
	"wow-service/internal/infrastructure/tcp"
)

func main() {
	// Configure slog to use text handler with readable format
	// Use unbuffered output for Docker logs
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: false,
	})
	logger := slog.New(handler)
	slog.SetDefault(logger)

	cfg := config.MustLoad()

	tcpConfig := tcp.Config{
		Port:              cfg.Server.Port,
		Difficulty:        cfg.Server.Difficulty,
		ChallengeTimeout:  cfg.Server.ChallengeTimeout,
		MaxConnections:    cfg.Server.MaxConnections,
		RateLimitRequests: cfg.Server.RateLimitRequests,
		RateLimitWindow:   cfg.Server.RateLimitWindow,
		ChallengeTTL:      cfg.Server.ChallengeTTL,
		QuotesFile:        cfg.Server.QuotesFile,
	}

	server, err := tcp.NewServer(tcpConfig)
	if err != nil {
		slog.Error("Failed to create server", "error", err)
		os.Exit(1)
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		slog.Info("Received shutdown signal")
		if err := server.Stop(); err != nil {
			slog.Error("Error stopping server", "error", err)
		}
		os.Exit(0)
	}()

	// When listener is closed during shutdown, Start() returns an error which we can safely ignore
	if err := server.Start(); err != nil {
		slog.Info("Server stopped", "error", err)
	}
}

