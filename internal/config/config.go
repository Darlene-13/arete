package config

import (
	"errors"

	"github.com/Darlene-13/arete/internal/env"
)

var defaultMode = "development"

type Config struct {
	Development bool
	Port        string
	DatabaseURL string
}

func Load() (Config, error) {
	c := Config{
		Development: env.GetOrDefault("APP_ENV", defaultMode) != "production",
		Port:        env.GetOrDefault("PORT", "3000"),
		DatabaseURL: env.Get("DATABASE_URL"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is not set")
	}
	return c, nil
}
