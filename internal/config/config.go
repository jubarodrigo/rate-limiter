package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultPort              = "8080"
	defaultIPLimit           = 10
	defaultBlockSeconds      = 300
	defaultRedisAddr         = "localhost:6379"
	defaultRedisDB           = 0
	defaultRateWindowSeconds = 1
)

// Config holds all application settings loaded from environment variables.
type Config struct {
	Port              string
	IPLimitPerSecond  int
	BlockDurationSecs int
	RateWindowSeconds int
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	TokenLimits       map[string]int
}

// Load reads configuration from environment variables and optional .env file.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		Port:              getEnv("PORT", defaultPort),
		IPLimitPerSecond:  getEnvInt("IP_LIMIT_PER_SECOND", defaultIPLimit),
		BlockDurationSecs: getEnvInt("BLOCK_DURATION_SECONDS", defaultBlockSeconds),
		RateWindowSeconds: getEnvInt("RATE_WINDOW_SECONDS", defaultRateWindowSeconds),
		RedisAddr:         getEnv("REDIS_ADDR", defaultRedisAddr),
		RedisPassword:     os.Getenv("REDIS_PASSWORD"),
		RedisDB:           getEnvInt("REDIS_DB", defaultRedisDB),
	}

	tokenLimits, err := parseTokenLimits(os.Getenv("TOKEN_LIMITS"))
	if err != nil {
		return nil, err
	}
	cfg.TokenLimits = tokenLimits

	if cfg.IPLimitPerSecond <= 0 {
		return nil, fmt.Errorf("IP_LIMIT_PER_SECOND must be greater than zero")
	}
	if cfg.BlockDurationSecs <= 0 {
		return nil, fmt.Errorf("BLOCK_DURATION_SECONDS must be greater than zero")
	}
	if cfg.RateWindowSeconds <= 0 {
		return nil, fmt.Errorf("RATE_WINDOW_SECONDS must be greater than zero")
	}

	return cfg, nil
}

func parseTokenLimits(raw string) (map[string]int, error) {
	limits := make(map[string]int)
	if strings.TrimSpace(raw) == "" {
		return limits, nil
	}

	for _, entry := range strings.Split(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}

		parts := strings.SplitN(entry, ":", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid TOKEN_LIMITS entry %q, expected token:limit", entry)
		}

		token := strings.TrimSpace(parts[0])
		if token == "" {
			return nil, fmt.Errorf("token name cannot be empty in entry %q", entry)
		}

		limit, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || limit <= 0 {
			return nil, fmt.Errorf("invalid limit for token %q", token)
		}

		limits[token] = limit
	}

	return limits, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
