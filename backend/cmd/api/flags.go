package main

import (
	"os"
)

type flags struct {
	httpAddr       string
	pgConnStr      string
	redisAddr      string
	clickhouseAddr string
}

func getFlags() *flags {
	return &flags{
		httpAddr:       envOrDefault("HTTP_ADDR", ":8080"),
		pgConnStr:      envOrDefault("PG_CONN_STR", "postgres://booking:booking123@localhost:5432/event_booking?sslmode=disable"),
		redisAddr:      envOrDefault("REDIS_ADDR", "localhost:6379"),
		clickhouseAddr: envOrDefault("CLICKHOUSE_ADDR", "localhost:9000"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
