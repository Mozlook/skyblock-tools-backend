package config

import (
	"log/slog"
	"os"
	"time"
)

type Config struct {
	Env               string
	Port              string
	CORSAllowedOrigin string

	HypixelAPIKey  string
	HypixelBaseURL string
	HypixelTimeout time.Duration
}

func Load() Config {
	cfg := Config{
		Env:               getString("APP_ENV", "dev"),
		Port:              getString("PORT", "8080"),
		CORSAllowedOrigin: getString("CORS_ALLOWED_ORIGIN", "http://localhost:5173"),

		HypixelAPIKey:  os.Getenv("HYPIXEL_API_KEY"),
		HypixelBaseURL: getString("HYPIXEL_BASE_URL", "https://api.hypixel.net"),
		HypixelTimeout: getDuration("HYPIXEL_TIMEOUT", 8*time.Second),
	}

	if cfg.HypixelAPIKey == "" {
		slog.Warn("HYPIXEL_API_KEY is not set; endpoints that require an API key may fail")
	}

	return cfg
}

func getString(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getDuration(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		slog.Warn("invalid duration env value, using fallback", "key", key, "value", value, "fallback", fallback.String(), "error", err)
		return fallback
	}

	return duration
}
