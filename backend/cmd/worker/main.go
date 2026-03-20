package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"event-booking-backend/internal/app"
)

func main() {
	ctx := context.Background()

	dbURL := mustEnv("DATABASE_URL")
	redisAddr := mustEnv("REDIS_ADDR")

	holdTTLSeconds := getenvInt("HOLD_TTL_SECONDS", 600)
	pollSeconds := getenvInt("WORKER_POLL_SECONDS", 2)

	application, err := app.New(ctx, app.Config{
		DatabaseURL:      dbURL,
		RedisAddr:        redisAddr,
		HoldTTLSeconds:   holdTTLSeconds,
		Mode:             "worker",
	})
	if err != nil {
		log.Fatalf("init failed: %v", err)
	}

	log.Printf("worker started, poll=%ds ttl=%ds", pollSeconds, holdTTLSeconds)

	application.RunExpiryWorker(ctx, time.Duration(pollSeconds)*time.Second)

	select {}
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

