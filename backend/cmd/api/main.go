package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"event-booking-backend/internal/app"
)

func main() {
	ctx := context.Background()

	dbURL := mustEnv("DATABASE_URL")
	redisAddr := mustEnv("REDIS_ADDR")

	port := getenvInt("API_PORT", 8080)
	holdTTLSeconds := getenvInt("HOLD_TTL_SECONDS", 600)

	application, err := app.New(ctx, app.Config{
		DatabaseURL:      dbURL,
		RedisAddr:        redisAddr,
		HoldTTLSeconds:   holdTTLSeconds,
		Mode:             "api",
	})
	if err != nil {
		log.Fatalf("init failed: %v", err)
	}

	router := application.Router()
	server := &http.Server{
		Addr:              ":" + strconv.Itoa(port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("api listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}

func mustEnv(k string) string {
	v := os.Getenv(k)
	if v == "" {
		log.Fatalf("missing env var: %s", k)
	}
	return v
}

func getenvInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return i
}

