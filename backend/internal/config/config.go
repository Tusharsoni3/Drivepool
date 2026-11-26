package config

import (
	"errors"
	"os"
)

type Config struct {
	Port string
	DatabaseURL string
}

func Load() (Config,error) {
	cfg := Config{
		Port: getEnv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("Database URL is required")
	}

	return cfg,nil
}

func (c Config) Addr() string{
	return ":" + c.Port
}

func getEnv(key,fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}