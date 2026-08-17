package config

import (
	"os"
	"time"
)

type Config struct {
	DatabaseURL   string
	HTTPAddr      string
	HTTPPort      string
	AdminUsername string
	AdminPassword string
	JWTSecret     string
	JWTExpire     time.Duration
}

func Load() Config {
	return Config{
		DatabaseURL:   getenv("DATABASE_URL", "postgres://postgres:postgres@127.0.0.1:55432/survey?sslmode=disable"),
		HTTPAddr:      os.Getenv("HTTP_ADDR"),
		HTTPPort:      getenv("HTTP_PORT", "18107"),
		AdminUsername: getenv("ADMIN_USERNAME", "admin"),
		AdminPassword: getenv("ADMIN_PASSWORD", "admin123"),
		JWTSecret:     getenv("JWT_SECRET", "dev-secret-change-me"),
		JWTExpire:     24 * time.Hour,
	}
}

func (c Config) Addr() string {
	if c.HTTPAddr != "" {
		return c.HTTPAddr
	}
	return ":" + c.HTTPPort
}

func getenv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
