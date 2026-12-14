package config

import (
	"errors"
	"fmt"
	"os"
)

const devJWTSecret = "dev-insecure-jwt-secret-change-me"

type Config struct {
	Environment            string
	APIPort                string
	DatabaseURL            string
	RedisURL               string
	JWTSecret              string
	SeedSuperadminPassword string
	DefaultTenantSlug      string
	S3Endpoint             string
	S3AccessKey            string
	S3SecretKey            string
	S3Bucket               string
	S3UseSSL               bool
	S3PublicEndpoint       string
	S3PublicSSL            bool
	PhotoRetentionMonths   int
}

func Load() (Config, error) {
	cfg := Config{
		Environment:            getenv("APP_ENV", "development"),
		APIPort:                getenv("API_PORT", "8080"),
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		RedisURL:               os.Getenv("REDIS_URL"),
		JWTSecret:              getenv("JWT_SECRET", devJWTSecret),
		SeedSuperadminPassword: getenv("SUPERADMIN_PASSWORD", "admin123"),
		DefaultTenantSlug:      getenv("DEFAULT_TENANT_SLUG", "sekolah-demo"),
		S3Endpoint:             getenv("S3_ENDPOINT", "minio:9000"),
		S3AccessKey:            os.Getenv("S3_ACCESS_KEY"),
		S3SecretKey:            os.Getenv("S3_SECRET_KEY"),
		S3Bucket:               getenv("S3_BUCKET", "smartschool"),
		S3UseSSL:               os.Getenv("S3_USE_SSL") == "true",
		S3PublicEndpoint:       os.Getenv("S3_PUBLIC_ENDPOINT"),
		S3PublicSSL:            os.Getenv("S3_PUBLIC_SSL") == "true",
		PhotoRetentionMonths:   getenvInt("PHOTO_RETENTION_MONTHS", 6),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.RedisURL == "" {
		return Config{}, fmt.Errorf("REDIS_URL is required")
	}
	if cfg.Environment == "production" && cfg.JWTSecret == devJWTSecret {
		return Config{}, errors.New("JWT_SECRET must be set in production")
	}
	if cfg.S3Endpoint == "" || cfg.S3Bucket == "" {
		return Config{}, errors.New("S3_ENDPOINT and S3_BUCKET are required")
	}

	return cfg, nil
}

func (c Config) HTTPAddress() string {
	return ":" + c.APIPort
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value := 0
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return fallback
		}
		value = value*10 + int(ch-'0')
	}
	if value <= 0 {
		return fallback
	}
	return value
}
