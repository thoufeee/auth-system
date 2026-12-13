package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// config model
type Config struct {
	// app
	AppEnv  string
	AppPort string

	// psql
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// redis
	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int

	// jwt
	JWTSecret string

	// nats
	NATSURL        string
	NATSClientName string
	NATSStream     string
}

// config loader
func LoadConfig(logger *slog.Logger) (*Config, error) {
	if os.Getenv("APP_ENV") != "production" {
		if err := godotenv.Load("config/.env"); err != nil {
			logger.Warn("environment file not found, using system environment variables")
		}
	}

	redisDB := 0
	if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
		parsedDB, err := strconv.Atoi(dbStr)
		if err != nil {
			return nil, fmt.Errorf("invalid REDIS_DB: %w", err)
		}
		redisDB = parsedDB
	}

	cfg := &Config{
		AppEnv:  os.Getenv("APP_ENV"),
		AppPort: os.Getenv("APP_PORT"),

		DBHost:     os.Getenv("DB_HOST"),
		DBPort:     os.Getenv("DB_PORT"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  os.Getenv("DB_SSLMODE"),

		RedisHost:     os.Getenv("REDIS_HOST"),
		RedisPort:     os.Getenv("REDIS_PORT"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       redisDB,

		JWTSecret: os.Getenv("JWT_SECRET"),

		NATSURL:        os.Getenv("NATS_URL"),
		NATSClientName: os.Getenv("NATS_CLIENT_NAME"),
		NATSStream:     os.Getenv("NATS_STREAM"),
	}

	if cfg.AppEnv == "" {
		cfg.AppEnv = "development"
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}

	if cfg.DBPort == "" {
		cfg.DBPort = "5432"
	}

	if cfg.DBSSLMode == "" {
		cfg.DBSSLMode = "disable"
	}

	if cfg.RedisPort == "" {
		cfg.RedisPort = "6379"
	}

	if cfg.DBHost == "" ||
		cfg.DBUser == "" ||
		cfg.DBPassword == "" ||
		cfg.DBName == "" ||
		cfg.RedisHost == "" ||
		cfg.JWTSecret == "" {
		logger.Error("required configuration is missing")
		return nil, fmt.Errorf("missing required configuration")
	}

	logger.Info(
		"configuration loaded successfully",
		"app_env", cfg.AppEnv,
		"app_port", cfg.AppPort,
		"db_host", cfg.DBHost,
		"db_name", cfg.DBName,
		"redis_host", cfg.RedisHost,
	)

	return cfg, nil
}
