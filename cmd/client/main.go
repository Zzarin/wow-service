package main

import (
	"fmt"
	"log/slog"
	"os"

	"wow-service/internal/config"
	"wow-service/internal/infrastructure/tcp"
)

func main() {
	cfg := config.MustLoad()

	client := tcp.NewClient(cfg.Client.Host, cfg.Client.HostPort, cfg.Client.Timeout)

	quote, err := client.Connect()
	if err != nil {
		slog.Error("Error", "error", err)
		os.Exit(1)
	}

	fmt.Printf("\n=== Word of Wisdom ===\n%s\n=====================\n", quote)
}

