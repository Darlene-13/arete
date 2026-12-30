package env

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
)

func Load() {
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Error("the .env file could not be read; check its format")
	}
}

func Get(key string) string { return os.Getenv(key) }

func GetOrDefault(key, fallback string) string {
	if value := Get(key); value != "" {
		return value
	}
	return fallback
}
