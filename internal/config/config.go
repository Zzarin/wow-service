package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v10"
)

type Config struct {
	Client struct {
		Host    string        `env:"WOW_CLIENT_HOST" envDefault:"localhost"`
		HostPort    string        `env:"WOW_CLIENT_HOST_PORT" envDefault:"8080"`
		Timeout time.Duration `env:"WOW_CLIENT_TIMEOUT" envDefault:"5m"`
	}
	Server struct {
		Port              string        `env:"WOW_SERVER_PORT" envDefault:":8080"`
		Difficulty        uint8         `env:"WOW_SERVER_DIFFICULTY" envDefault:"4"`
		ChallengeTimeout  time.Duration `env:"WOW_SERVER_CHALLENGE_TIMEOUT" envDefault:"2m"`
		MaxConnections    int           `env:"WOW_SERVER_MAX_CONNECTIONS" envDefault:"1000"`
		RateLimitRequests int           `env:"WOW_SERVER_RATE_LIMIT_REQUESTS" envDefault:"5"`
		RateLimitWindow   time.Duration `env:"WOW_SERVER_RATE_LIMIT_WINDOW" envDefault:"1m"`
		ChallengeTTL      time.Duration `env:"WOW_SERVER_CHALLENGE_TTL" envDefault:"5m"`
		QuotesFile        string        `env:"WOW_SERVER_QUOTES_FILE" envDefault:"quotes/wisdom.txt"`
	}
}

func MustLoad() *Config {
	cfg := new(Config)

	err := env.Parse(cfg)
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}

	// // Ensure port starts with : to listen on all interfaces (required for Docker)
	if cfg.Server.Port != "" && cfg.Server.Port[0] != ':' {
		cfg.Server.Port = ":" + cfg.Server.Port
	}

	return cfg
}

