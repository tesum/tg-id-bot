package config

import (
	"errors"
	"os"
	"strconv"
)

type Config struct {
	BotToken string
	AdminID  int64
}

// Load reads configuration from environment variables.
func Load() (*Config, error) {
	token := os.Getenv("BOT_TOKEN")
	if token == "" {
		return nil, errors.New("BOT_TOKEN environment variable is required but not set")
	}

	cfg := &Config{BotToken: token}

	if raw := os.Getenv("ADMIN_ID"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, errors.New("ADMIN_ID must be a valid integer")
		}
		cfg.AdminID = id
	}

	return cfg, nil
}
