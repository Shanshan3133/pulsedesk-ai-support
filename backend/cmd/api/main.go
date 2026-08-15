package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"pulsedesk/backend/internal/ai"
	"pulsedesk/backend/internal/api"
	"pulsedesk/backend/internal/store"
)

func main() {
	databaseURL := env("DATABASE_URL", "postgres://pulsedesk:pulsedesk@localhost:5432/pulsedesk?sslmode=disable")
	port := env("PORT", "8080")

	db, err := store.Open(context.Background(), databaseURL)
	if err != nil {
		log.Fatalf("connect to postgres: %v", err)
	}
	defer db.Close()

	analyzer := ai.NewHybrid(ai.ClaudeConfig{
		APIKey:  os.Getenv("ANTHROPIC_API_KEY"),
		BaseURL: env("ANTHROPIC_BASE_URL", "https://api.anthropic.com"),
		Model:   env("ANTHROPIC_MODEL", "claude-sonnet-4-20250514"),
		Timeout: 20 * time.Second,
	})

	handler := api.New(api.Dependencies{
		Store:          db,
		Analyzer:       analyzer,
		AllowedOrigins: splitCSV(env("API_ALLOWED_ORIGINS", "http://localhost:3000")),
	})

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("PulseDesk API listening on :%s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve API: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown: %v", err)
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
