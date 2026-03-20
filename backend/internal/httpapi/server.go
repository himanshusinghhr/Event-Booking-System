package httpapi

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"event-booking-backend/internal/redisops"
	"event-booking-backend/internal/storage"
)

type ServerConfig struct {
	DatabasePool      *storage.DB
	Redis             *redisops.Redis
	HoldTTLSeconds   int
	AuditOperationTTL time.Duration
}

type Server struct {
	pool          *storage.DB
	redis         *redisops.Redis
	holdTTL       time.Duration
	http          *http.Server
}

func NewServer(cfg ServerConfig) *Server {
	return &Server{
		pool:    cfg.DatabasePool,
		redis:   cfg.Redis,
		holdTTL: time.Duration(cfg.HoldTTLSeconds) * time.Second,
	}
}

func (s *Server) Router() http.Handler {
	r := newRouter(s)
	return r
}

// Helpers
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	if v == nil {
		return
	}
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}

