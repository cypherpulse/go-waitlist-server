package config

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI         string
	DBName           string
	AllowedOrigins   []string
	Port             string
	MongoMaxPoolSize uint64
	RequestTimeout   time.Duration
	MaxBodyBytes     int64
	RateLimitRPS     float64
	RateLimitBurst   int
}

func Load() (Config, error) {
	loadDotEnv()

	cfg := Config{
		MongoURI:         os.Getenv("MONGO_URI"),
		DBName:           os.Getenv("DB_NAME"),
		AllowedOrigins:   parseOrigins(os.Getenv("ALLOWED_ORIGINS")),
		Port:             envOrDefault("PORT", "8080"),
		MongoMaxPoolSize: envUint64("MONGO_MAX_POOL_SIZE", 100),
		RequestTimeout:   envDuration("REQUEST_TIMEOUT", 5*time.Second),
		MaxBodyBytes:     envInt64("MAX_BODY_BYTES", 64*1024),
		RateLimitRPS:     envFloat64("RATE_LIMIT_RPS", 5),
		RateLimitBurst:   envInt("RATE_LIMIT_BURST", 10),
	}

	if cfg.MongoURI == "" {
		return Config{}, errors.New("MONGO_URI is required")
	}
	if cfg.DBName == "" {
		return Config{}, errors.New("DB_NAME is required")
	}
	if len(cfg.AllowedOrigins) == 0 {
		return Config{}, errors.New("ALLOWED_ORIGINS is required")
	}

	return cfg, nil
}

func loadDotEnv() {
	if envPath := strings.TrimSpace(os.Getenv("ENV_FILE")); envPath != "" {
		_ = godotenv.Load(envPath)
		return
	}

	wd, err := os.Getwd()
	if err != nil {
		_ = godotenv.Load()
		return
	}

	paths := []string{
		filepath.Join(wd, ".env"),
		filepath.Join(filepath.Dir(wd), ".env"),
		filepath.Join(filepath.Dir(filepath.Dir(wd)), ".env"),
	}
	_ = godotenv.Load(paths...)
}

func parseOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			origins = append(origins, p)
		}
	}
	return origins
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	if n, err := strconv.Atoi(v); err == nil {
		return n
	}
	return fallback
}

func envInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	if n, err := strconv.ParseInt(v, 10, 64); err == nil {
		return n
	}
	return fallback
}

func envUint64(key string, fallback uint64) uint64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	if n, err := strconv.ParseUint(v, 10, 64); err == nil {
		return n
	}
	return fallback
}

func envFloat64(key string, fallback float64) float64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	if n, err := strconv.ParseFloat(v, 64); err == nil {
		return n
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	if d, err := time.ParseDuration(v); err == nil {
		return d
	}
	return fallback
}
