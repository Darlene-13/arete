package config

import (
	"errors"
	"os"
)

type Config struct {
	Development    bool
	Port           string
	DatabaseURL    string
	SetupToken     string
	ClientIPHeader string
}

func Load() (Config, error) {
	c := Config{
		Development:    os.Getenv("APP_ENV") == "development",
		Port:           os.Getenv("PORT"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		SetupToken:     os.Getenv("SETUP_TOKEN"),
		ClientIPHeader: os.Getenv("CLIENT_IP_HEADER"),
	}
	if c.Port == "" {
		c.Port = "3000"
	}
	if c.ClientIPHeader == "" && os.Getenv("VERCEL") == "1" {
		c.ClientIPHeader = "X-Vercel-Forwarded-For"
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL is not set")
	}
	return c, nil
}
