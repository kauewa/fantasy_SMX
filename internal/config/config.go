package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                    string
	PostgresDSN             string
	FirebaseProjectID       string
	FirebaseCredentialsFile string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		Port:                    getenv("PORT", "8080"),
		PostgresDSN:             os.Getenv("POSTGRES_DSN"),
		FirebaseProjectID:       os.Getenv("FIREBASE_PROJECT_ID"),
		FirebaseCredentialsFile: os.Getenv("FIREBASE_CREDENTIALS_FILE"),
	}

	if cfg.PostgresDSN == "" {
		return Config{}, errors.New("POSTGRES_DSN is required")
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
