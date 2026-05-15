package main

import (
	"log"
	"net/http"

	"github.com/rodrigocavalhero/rate-limiter/internal/config"
	"github.com/rodrigocavalhero/rate-limiter/internal/limiter"
	"github.com/rodrigocavalhero/rate-limiter/internal/middleware"
	redisstore "github.com/rodrigocavalhero/rate-limiter/internal/storage/redis"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	store, err := redisstore.NewStore(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}
	defer store.Close()

	svc := limiter.NewService(store, limiter.Config{
		IPLimitPerSecond:  cfg.IPLimitPerSecond,
		BlockDurationSecs: cfg.BlockDurationSecs,
		RateWindowSeconds: cfg.RateWindowSeconds,
		TokenLimits:       cfg.TokenLimits,
	})

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("rate limiter is running"))
	})

	handler := middleware.RateLimit(svc)(mux)

	log.Printf("server listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, handler); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
