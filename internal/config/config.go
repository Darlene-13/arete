package config

import (
	"errors"
	"os"
)

type Config struct {
	Development bool
	Port        string
	DatabaseURL string
}

func Load() (Config, error) {
	c := Config{
		Development: os.Getenv("APP_ENV") == "development",
		Port:        os.Getenv("PORT"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if c.Port == "" {
		c.Port = "3000"
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is not set")
	}
	return c, nil
}
