package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	RedisAddr      string
	KafkaBroker    string
	JWTSecret      string
	APIPort        string
	MaxRetries     int
	StuckThreshold int // minutes before a task is considered stuck
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	maxRetries, _ := strconv.Atoi(getenv("MAX_RETRIES", "3"))
	stuckThreshold, _ := strconv.Atoi(getenv("STUCK_THRESHOLD_MINUTES", "5"))

	return &Config{
		DatabaseURL:    getenv("DATABASE_URL", "postgres://taskuser:taskpass@localhost:5432/taskqueue?sslmode=disable"),
		RedisAddr:      getenv("REDIS_ADDR", "localhost:6379"),
		KafkaBroker:    getenv("KAFKA_BROKER", "localhost:9092"),
		JWTSecret:      getenv("JWT_SECRET", "changeme-secret"),
		APIPort:        getenv("API_PORT", "8080"),
		MaxRetries:     maxRetries,
		StuckThreshold: stuckThreshold,
	}, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
