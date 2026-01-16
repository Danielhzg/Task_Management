package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPPort    string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	GoogleAPIKey string
	GoogleModel  string
}

func Load() (*Config, error) {
	cfg := &Config{
		HTTPPort:   getEnv("HTTP_PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "moonlay_test"),
		JWTSecret:  getEnv("JWT_SECRET", "supersecretjwtkey"),
		GoogleAPIKey: getEnv("GOOGLE_API_KEY", "AIzaSyBq03vqKqu7J4U2P3lvqtTncIWm7Lv7YiE"),
		GoogleModel:  getEnv("GOOGLE_MODEL", "gemini-1.5-flash-latest"),
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

