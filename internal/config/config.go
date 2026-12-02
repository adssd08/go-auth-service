package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	HTTPPort    int
	DatabaseURL string
}

func Load() (Config, error) {
	cfg := Config{
		HTTPPort: 8080,
	}

	if rawPort, exists := os.LookupEnv("HTTP_PORT"); exists {
		port, err := strconv.Atoi(rawPort)
		if err != nil {
			return Config{}, fmt.Errorf("HTTP_PORT must be an integer")
		}

		if port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("HTTP_PORT must be between 1 and 65535")
		}

		cfg.HTTPPort = port
	}

	databaseURL, exists := os.LookupEnv("DATABASE_URL")

	if !exists || strings.TrimSpace(databaseURL) == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}

	cfg.DatabaseURL = databaseURL
	return cfg, nil
}
