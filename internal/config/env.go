package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type EnvConfig struct {
	AdminUsername string
	AdminPassword string
	Port          string
	DbPath        string
	StoragePath   string
	Prod          bool
	UploadTimeout time.Duration
}

func Load() (*EnvConfig, error) {
	uploadTimeout, err := getEnvDuration("UPLOAD_TIMEOUT", 5*time.Minute)
	if err != nil {
		return nil, err
	}

	cfg := &EnvConfig{
		AdminUsername: os.Getenv("ADMIN_USERNAME"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
		Port:          getEnv("PORT", "8080"),
		DbPath:        getEnv("DB_PATH", "./data/nanoshare.db"),
		StoragePath:   getEnv("STORAGE_PATH", "./data/storage"),
		Prod:          getEnvBool("PROD", false),
		UploadTimeout: uploadTimeout,
	}

	if cfg.AdminUsername == "" || cfg.AdminPassword == "" {
		return nil, fmt.Errorf("ADMIN_USERNAME and ADMIN_PASSWORD must be set")
	}

	return cfg, nil
}

func getEnvBool(key string, fallback bool) bool {
	val, err := strconv.ParseBool(os.Getenv(key))
	if err != nil {
		return fallback
	}
	return val
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}

	return duration, nil
}
