package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
)

const AppName = "MarketDenDem"

type Config struct {
	DatabaseURL string
	JWTSecret   string
	Address     string
}

func Load() (Config, error) {
	required := []string{
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
		"POSTGRES_DB",
		"JWT_SECRET",
	}

	for _, key := range required {
		if os.Getenv(key) == "" {
			return Config{}, fmt.Errorf(
				"Отсутствует параметр: %s", key,
			)
		}
	}

	secret := os.Getenv("JWT_SECRET")

	if len(secret) < 32 {
		return Config{}, fmt.Errorf(
			"Короткий ключ JWT",
		)
	}

	dbURL := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			os.Getenv("POSTGRES_USER"),
			os.Getenv("POSTGRES_PASSWORD"),
		),
		Host: net.JoinHostPort(
			envOr("POSTGRES_HOST", "127.0.0.1"),
			envOr("POSTGRES_PORT", "5433"),
		),
		Path: "/" + os.Getenv("POSTGRES_DB"),
	}

	query := dbURL.Query()
	query.Set("sslmode", envOr("POSTGRES_SSLMODE", "disable"))
	dbURL.RawQuery = query.Encode()

	return Config{
		DatabaseURL: dbURL.String(),
		JWTSecret:   secret,
		Address:     envOr("APP_ADDR", "127.0.0.1:8080"),
	}, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
