package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"event-booking-backend/internal/httpapi"
	"event-booking-backend/internal/storage"
	"event-booking-backend/internal/redisops"
)

type Config struct {
	DatabaseURL    string
	RedisAddr      string
	HoldTTLSeconds int
	Mode           string // "api" or "worker"
}

type Application struct {
	cfg       Config
	db        *storage.DB
	redis     *redisops.Redis
	http      *httpapi.Server
}

func New(ctx context.Context, cfg Config) (*Application, error) {
	db, err := storage.NewDB(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("db init: %w", err)
	}

	redis, err := redisops.NewRedis(ctx, cfg.RedisAddr)
	if err != nil {
		return nil, fmt.Errorf("redis init: %w", err)
	}

	if err := storage.EnsureSchema(ctx, db.Pool); err != nil {
		return nil, fmt.Errorf("ensure schema: %w", err)
	}

	if err := storage.SeedEventsIfEmpty(ctx, db.Pool); err != nil {
		return nil, fmt.Errorf("seed events: %w", err)
	}

	// Initialize Redis “remaining capacity” from DB.
	if err := redisops.SyncRedisCapacityFromDB(ctx, db.Pool, redis, time.Duration(cfg.HoldTTLSeconds)*time.Second); err != nil {
		return nil, fmt.Errorf("sync redis capacity: %w", err)
	}

	application := &Application{
		cfg:   cfg,
		db:    db,
		redis: redis,
	}

	application.http = httpapi.NewServer(httpapi.ServerConfig{
		DatabasePool:      db,
		Redis:             redis,
		HoldTTLSeconds:   cfg.HoldTTLSeconds,
		AuditOperationTTL: time.Duration(cfg.HoldTTLSeconds) * time.Second,
	})

	log.Printf("application initialized mode=%s", cfg.Mode)
	return application, nil
}

func (a *Application) Router() http.Handler {
	if a.cfg.Mode != "api" {
		return http.NewServeMux()
	}
	return a.http.Router()
}

func (a *Application) RunExpiryWorker(ctx context.Context, poll time.Duration) {
	ticker := time.NewTicker(poll)
	defer ticker.Stop()

	for {
		start := time.Now()
		if err := a.http.RunExpiryOnce(ctx); err != nil {
			log.Printf("expiry worker error: %v", err)
		}
		log.Printf("expiry worker tick took=%s", time.Since(start))
		<-ticker.C
	}
}

